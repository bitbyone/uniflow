package plans

import (
	"context"
	"encoding/json"
	"fmt"
	"regexp"
	"slices"
	"strings"

	"github.com/bitbyone/uniflow/internal/server/core/projects"
)

// world is what a plan is checked against: what there is, and what its
// earlier steps make.
type world struct {
	projects map[string]projects.Project
	personas []string // of projects
	company  []string // of rooms
	envs     []string
	channels map[string]bool // channels by name the plan makes or finds
	planned  map[string]projects.Project
	slack    bool
}

func (s *Service) world(ctx context.Context) (*world, error) {
	w := &world{projects: map[string]projects.Project{}, channels: map[string]bool{}, planned: map[string]projects.Project{}, slack: s.channels != nil}
	ps, err := s.projects.List(ctx)
	if err != nil {
		return nil, err
	}
	for _, p := range ps {
		w.projects[p.Name] = p
	}
	personas, err := s.config.Personas(ctx)
	if err != nil {
		return nil, err
	}
	for _, p := range personas {
		if p.Company {
			w.company = append(w.company, p.Name)
		} else {
			w.personas = append(w.personas, p.Name)
		}
	}
	workers, err := s.fleet.List(ctx)
	if err != nil {
		return nil, err
	}
	for _, wk := range workers {
		for _, e := range wk.Status.Machine.Envs {
			if wk.Approved && e.Kit != "" && !slices.Contains(w.envs, e.Name) {
				w.envs = append(w.envs, e.Name)
			}
		}
	}
	return w, nil
}

// channelName is what Slack takes as a channel's name.
var channelName = regexp.MustCompile(`^[a-z0-9][a-z0-9_-]{0,79}$`)

// Check says what a plan would do and what does not hold in it, doing
// nothing.
func (s *Service) Check(ctx context.Context, spec Spec) (Check, error) {
	c := Check{Changes: []Change{}, Concerns: append([]string{}, spec.Concerns...)}
	if spec.Kind != KindPlan {
		c.Concerns = append(c.Concerns, fmt.Sprintf("the plan's kind is %q, not %s", spec.Kind, KindPlan))
	}
	if len(spec.Steps) == 0 {
		c.Concerns = append(c.Concerns, "the plan has no steps")
	}
	w, err := s.world(ctx)
	if err != nil {
		return c, err
	}
	for i, raw := range spec.Steps {
		var head struct {
			Kind string `json:"kind"`
		}
		_ = json.Unmarshal(raw, &head)
		ch, concerns := w.step(i+1, head.Kind, raw)
		c.Changes = append(c.Changes, ch)
		c.Concerns = append(c.Concerns, concerns...)
	}
	return c, nil
}

func (w *world) step(n int, kind string, raw json.RawMessage) (Change, []string) {
	bad := func(format string, a ...any) []string {
		return []string{fmt.Sprintf("step %d: ", n) + fmt.Sprintf(format, a...)}
	}
	switch kind {
	case KindChannel:
		var st ChannelStep
		if err := strictly(raw, &st); err != nil {
			return Change{Step: n, Kind: kind}, bad("%v", err)
		}
		return w.channel(n, st, bad)
	case KindProject, KindRoom:
		var st ProjectStep
		if err := strictly(raw, &st); err != nil {
			return Change{Step: n, Kind: kind}, bad("%v", err)
		}
		return w.project(n, st, bad)
	case KindThread:
		var st ThreadStep
		if err := strictly(raw, &st); err != nil {
			return Change{Step: n, Kind: kind}, bad("%v", err)
		}
		return w.thread(n, st, bad)
	}
	return Change{Step: n, Kind: kind}, bad("no step is of kind %q; there are %s, %s, %s and %s", kind, KindChannel, KindProject, KindRoom, KindThread)
}

// strictly reads a step, refusing a field it does not know.
func strictly(raw json.RawMessage, v any) error {
	d := json.NewDecoder(strings.NewReader(string(raw)))
	d.DisallowUnknownFields()
	return d.Decode(v)
}

func (w *world) channel(n int, st ChannelStep, bad func(string, ...any) []string) (Change, []string) {
	ch := Change{Step: n, Kind: KindChannel, Name: "#" + st.Name, Action: ActionAdd}
	var concerns []string
	if !channelName.MatchString(st.Name) {
		concerns = append(concerns, bad("%q is no Slack channel name: lower case letters, digits, - and _", st.Name)...)
	}
	if !w.slack {
		concerns = append(concerns, bad("Slack is not connected, so no channel can be made")...)
	}
	w.channels[st.Name] = true
	if st.Private {
		ch.Fields = append(ch.Fields, Field{Name: "private", To: "yes"})
	}
	if len(st.Invite) > 0 {
		ch.Fields = append(ch.Fields, Field{Name: "invite", To: strings.Join(st.Invite, ", ")})
	}
	return ch, concerns
}

func (w *world) project(n int, st ProjectStep, bad func(string, ...any) []string) (Change, []string) {
	ch := Change{Step: n, Kind: st.Kind, Name: st.Name}
	what := projects.Project{Room: st.Kind == KindRoom}.What()
	var concerns []string
	if strings.TrimSpace(st.Name) == "" {
		return ch, bad("a %s needs a name", what)
	}
	was, exists := w.planned[st.Name]
	if !exists {
		was, exists = w.projects[st.Name]
	}
	if !exists && (st.Env == nil || st.Lead == nil) {
		concerns = append(concerns, bad("%s %s is new: it needs an env and a lead", what, st.Name)...)
	}
	if exists && was.Room != (st.Kind == KindRoom) {
		return ch, bad("%s is a %s, not a %s", st.Name, was.What(), what)
	}
	if st.Kind == KindRoom && (st.Repos != nil || st.DefaultFlow != nil) {
		concerns = append(concerns, bad("a room has no repositories and no flows")...)
	}
	now := was
	now.Name, now.Room = st.Name, st.Kind == KindRoom
	field := func(name, from, to string) {
		if from != to {
			ch.Fields = append(ch.Fields, Field{Name: name, From: from, To: to})
		}
	}
	if st.Env != nil {
		if !slices.Contains(w.envs, *st.Env) {
			concerns = append(concerns, bad("env %s is on no worker with uniflow's kit (%s)", *st.Env, strings.Join(w.envs, ", "))...)
		}
		field("env", was.Env, *st.Env)
		now.Env = *st.Env
	}
	if st.SlackChannel != nil {
		c := *st.SlackChannel
		if name, ok := strings.CutPrefix(c, "#"); ok && !w.channels[name] && !w.slack {
			concerns = append(concerns, bad("channel %s is not one the plan makes, and Slack is not connected to find it", c)...)
		}
		field("slack channel", was.SlackChannel, c)
		now.SlackChannel = c
	}
	if st.Repos != nil {
		field("repositories", repos(was.Repos), repos(*st.Repos))
		now.Repos = *st.Repos
	}
	if st.Lead != nil {
		field("lead", was.Persona, *st.Lead)
		now.Persona = *st.Lead
	}
	if st.Team != nil {
		field("team", strings.Join(was.Team, ", "), strings.Join(*st.Team, ", "))
		now.Team = *st.Team
	}
	if st.DefaultFlow != nil {
		field("default flow", was.DefaultFlow, *st.DefaultFlow)
		now.DefaultFlow = *st.DefaultFlow
	}
	concerns = append(concerns, w.members(now, bad)...)
	if now.DefaultFlow != "" {
		if _, ok := now.Flow(now.DefaultFlow); !ok {
			concerns = append(concerns, bad("project %s has no flow %s to run by default", st.Name, now.DefaultFlow)...)
		}
	}
	switch {
	case !exists:
		ch.Action = ActionAdd
	case len(ch.Fields) == 0:
		ch.Action = ActionNone
	default:
		ch.Action = ActionChange
	}
	w.planned[st.Name] = now
	return ch, concerns
}

// members says who of a project or a room there is not, or is of the
// other kind.
func (w *world) members(p projects.Project, bad func(string, ...any) []string) []string {
	fit, other, where := w.personas, w.company, "is a company agent, and works in rooms only"
	if p.Room {
		fit, other, where = w.company, w.personas, "works in projects; a room takes company agents"
	}
	var concerns []string
	for _, m := range p.Members() {
		switch {
		case m == "" || slices.Contains(fit, m):
		case slices.Contains(other, m):
			concerns = append(concerns, bad("%s %s (%s)", m, where, strings.Join(fit, ", "))...)
		default:
			concerns = append(concerns, bad("there is no persona %s (%s)", m, strings.Join(fit, ", "))...)
		}
	}
	return concerns
}

func (w *world) thread(n int, st ThreadStep, bad func(string, ...any) []string) (Change, []string) {
	ch := Change{Step: n, Kind: KindThread, Name: title(st.Text), Action: ActionDo, Fields: []Field{{Name: "project", To: st.Project}}}
	var concerns []string
	p, ok := w.planned[st.Project]
	if !ok {
		p, ok = w.projects[st.Project]
	}
	if !ok {
		concerns = append(concerns, bad("there is no project %s, nor one the plan makes", st.Project)...)
	}
	if p.Room {
		concerns = append(concerns, bad("%s is a room: work is done in projects", st.Project)...)
	}
	if strings.TrimSpace(st.Text) == "" {
		concerns = append(concerns, bad("a thread needs a text: what is to be done")...)
	}
	if st.Lead != "" {
		ch.Fields = append(ch.Fields, Field{Name: "lead", To: st.Lead})
		if ok && !p.Member(st.Lead) {
			concerns = append(concerns, bad("%s is not on project %s's team", st.Lead, st.Project)...)
		}
	}
	if st.Flow != "" {
		ch.Fields = append(ch.Fields, Field{Name: "flow", To: st.Flow})
		if _, has := p.Flow(st.Flow); ok && !has && st.Flow != "free" {
			concerns = append(concerns, bad("project %s has no flow %s", st.Project, st.Flow)...)
		}
	}
	return ch, concerns
}

func repos(rs []projects.Repo) string {
	var out []string
	for _, r := range rs {
		out = append(out, strings.TrimSpace(r.URL+" "+r.BaseBranch))
	}
	return strings.Join(out, ", ")
}

func title(text string) string {
	line, _, _ := strings.Cut(strings.TrimSpace(text), "\n")
	if r := []rune(line); len(r) > 60 {
		line = string(r[:59]) + "…"
	}
	return line
}
