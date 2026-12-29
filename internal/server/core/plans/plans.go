// Package plans changes uniflow's configuration by plans: a declarative
// spec of steps, each the state one object is to be in, which is checked
// against what there is, shown as a change, and applied once the person
// takes it (ADR 0020). A company agent proposes them in a room; the
// person, the web UI and the CLI propose and apply them too.
package plans

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/bitbyone/uniflow/internal/server/core"
	"github.com/bitbyone/uniflow/internal/server/core/config"
	"github.com/bitbyone/uniflow/internal/server/core/fleet"
	"github.com/bitbyone/uniflow/internal/server/core/projects"
	"github.com/bitbyone/uniflow/internal/server/core/threads"
)

// The kinds of a plan and of its steps.
const (
	KindPlan    = "uniflow.plan/v1"
	KindChannel = "uniflow.slack-channel/v1"
	KindProject = "uniflow.project/v1"
	KindRoom    = "uniflow.room/v1"
	KindThread  = "uniflow.thread/v1"
)

// Spec is a plan as written: what it does in a line, what does not hold
// in what was asked, and its steps, done in order.
type Spec struct {
	Kind     string            `json:"kind"`
	Summary  string            `json:"summary"`
	Concerns []string          `json:"concerns"`
	Steps    []json.RawMessage `json:"steps"`
}

// ChannelStep is a Slack channel to be there: made unless it is, and the
// people named invited to it.
type ChannelStep struct {
	Kind    string   `json:"kind"`
	Name    string   `json:"name"`
	Private bool     `json:"private,omitempty"`
	Invite  []string `json:"invite,omitempty"`
}

// ProjectStep is a project to be there as it says: made if none has its
// name, else changed in the fields it gives, the others left as they
// are. A room is written the same, without repositories and flows
// (ADR 0029). SlackChannel is a channel's ID, or #name for one by its name.
type ProjectStep struct {
	Kind         string           `json:"kind"`
	Name         string           `json:"name"`
	Env          *string          `json:"env,omitempty"`
	SlackChannel *string          `json:"slack_channel,omitempty"`
	Repos        *[]projects.Repo `json:"repos,omitempty"`
	Lead         *string          `json:"lead,omitempty"`
	Team         *[]string        `json:"team,omitempty"`
	DefaultFlow  *string          `json:"default_flow,omitempty"`
}

// ThreadStep is a thread to start in a project, as a message in it would.
type ThreadStep struct {
	Kind    string `json:"kind"`
	Project string `json:"project"`
	Text    string `json:"text"`
	Lead    string `json:"lead,omitempty"`
	Flow    string `json:"flow,omitempty"`
}

// Check is what a plan would do, step by step, and what does not hold.
type Check struct {
	Changes  []Change `json:"changes"`
	Concerns []string `json:"concerns"`
}

// Change is what one step would do: add, change or leave an object, or
// do something, such as starting a thread.
type Change struct {
	Step   int     `json:"step"`
	Kind   string  `json:"kind"`
	Name   string  `json:"name"`
	Action string  `json:"action"`
	Fields []Field `json:"fields,omitempty"`
}

// Field is a field a step changes, from what to what.
type Field struct {
	Name string `json:"name"`
	From string `json:"from"`
	To   string `json:"to"`
}

// Actions of a change.
const (
	ActionAdd    = "add"
	ActionChange = "change"
	ActionNone   = "none"
	ActionDo     = "do"
)

// Plan is a plan proposed: its spec, where it came from, and what became
// of it.
type Plan struct {
	ID      int64  `json:"id"`
	Spec    Spec   `json:"spec"`
	Summary string `json:"summary"`
	State   State  `json:"state"`
	// By is who proposed it: a persona or a person; ThreadID and RunID the
	// thread and run of an agent's, and QuestionID the question it waits on.
	By         string     `json:"by"`
	ThreadID   int64      `json:"thread_id,omitempty"`
	RunID      int64      `json:"run_id,omitempty"`
	QuestionID int64      `json:"question_id,omitempty"`
	Results    []Result   `json:"results"`
	DecidedBy  string     `json:"decided_by,omitempty"`
	CreatedAt  time.Time  `json:"created_at"`
	DecidedAt  *time.Time `json:"decided_at,omitempty"`
}

type State string

const (
	StateProposed State = "proposed"
	StateApplied  State = "applied"
	StateRejected State = "rejected"
	StateFailed   State = "failed"
)

// Result is what applying a step did.
type Result struct {
	Step   int    `json:"step"`
	Kind   string `json:"kind"`
	Name   string `json:"name"`
	Action string `json:"action"`
	Error  string `json:"error,omitempty"`
	// ID is what it made or changed: a project's or a thread's, a channel's.
	ID string `json:"id,omitempty"`
}

type Store interface {
	CreatePlan(ctx context.Context, p *Plan) error
	GetPlan(ctx context.Context, id int64) (Plan, error)
	// LockPlan reads a plan and holds it until the transaction ends.
	LockPlan(ctx context.Context, id int64) (Plan, error)
	UpdatePlan(ctx context.Context, p Plan) error
	ListPlans(ctx context.Context, limit int) ([]Plan, error)
	PlanByQuestion(ctx context.Context, questionID int64) (Plan, error)
}

// Channels finds and makes Slack channels. Implemented by the Slack
// adapter while Slack is connected.
type Channels interface {
	FindChannel(ctx context.Context, name string) (id string, ok bool, err error)
	CreateChannel(ctx context.Context, name string, private bool) (id string, err error)
	Invite(ctx context.Context, channelID string, people []string) error
	People(ctx context.Context) ([]Someone, error)
	Channel(ctx context.Context, id string) (Channel, error)
}

// Channel is what Slack says of a channel. Without a name it is one the
// app does not see: private and not invited to, or gone.
type Channel struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	About   string `json:"about"`
	Private bool   `json:"private"`
	People  int    `json:"people"`
	// Member is whether the app is in it; from outside it hears nothing.
	Member bool `json:"member"`
	// Team is the workspace's ID, and URL the channel's own page; Slack's
	// apps are opened by them.
	Team string `json:"team"`
	URL  string `json:"url"`
}

// Someone is a person in Slack.
type Someone struct {
	SlackUser string `json:"slack_user"`
	Name      string `json:"name"`
}

type Service struct {
	store    Store
	tx       core.TxRunner
	pub      core.Publisher
	config   *config.Service
	projects *projects.Service
	fleet    *fleet.Service
	threads  *threads.Service
	channels Channels
	now      func() time.Time
}

func NewService(store Store, tx core.TxRunner, pub core.Publisher, c *config.Service, p *projects.Service, f *fleet.Service, t *threads.Service) *Service {
	return &Service{store: store, tx: tx, pub: pub, config: c, projects: p, fleet: f, threads: t, now: time.Now}
}

// SetChannels connects Slack, or disconnects it with nil.
func (s *Service) SetChannels(c Channels) { s.channels = c }

// SlackConnected reports whether a plan can make channels.
func (s *Service) SlackConnected() bool { return s.channels != nil }

// People are those in Slack who may be made approvers; none while it is
// not connected.
func (s *Service) People(ctx context.Context) ([]Someone, error) {
	if s.channels == nil {
		return []Someone{}, nil
	}
	return s.channels.People(ctx)
}

// ProjectChannels are the channels of the projects and rooms as Slack
// knows them; none while it is not connected.
func (s *Service) ProjectChannels(ctx context.Context) ([]Channel, error) {
	out := []Channel{}
	channels := s.channels
	if channels == nil {
		return out, nil
	}
	ps, err := s.projects.List(ctx)
	if err != nil {
		return out, err
	}
	seen := map[string]bool{"": true}
	for _, p := range ps {
		if seen[p.SlackChannel] {
			continue
		}
		seen[p.SlackChannel] = true
		c, err := channels.Channel(ctx, p.SlackChannel)
		if err != nil {
			return out, err
		}
		out = append(out, c)
	}
	return out, nil
}

func (s *Service) Get(ctx context.Context, id int64) (Plan, error) { return s.store.GetPlan(ctx, id) }

func (s *Service) List(ctx context.Context) ([]Plan, error) { return s.store.ListPlans(ctx, 200) }

func (s *Service) ByQuestion(ctx context.Context, questionID int64) (Plan, error) {
	return s.store.PlanByQuestion(ctx, questionID)
}

func (s *Service) commit(ctx context.Context, fn func(ctx context.Context) error) error {
	return core.Commit(ctx, s.tx, s.pub, fn)
}

// Decode reads a plan, refusing what is not one.
func Decode(raw []byte) (Spec, error) {
	var spec Spec
	if err := json.Unmarshal(raw, &spec); err != nil {
		return spec, fmt.Errorf("the plan is not JSON of %s: %w: %w", KindPlan, err, core.ErrInvalid)
	}
	if spec.Kind != KindPlan {
		return spec, fmt.Errorf("the plan's kind is %q, not %s: %w", spec.Kind, KindPlan, core.ErrInvalid)
	}
	return spec, nil
}

// State is uniflow's configuration as a plan: each project as the step
// that would make it as it is.
func (s *Service) State(ctx context.Context) (Spec, error) {
	ps, err := s.projects.List(ctx)
	if err != nil {
		return Spec{}, err
	}
	spec := Spec{Kind: KindPlan, Summary: "uniflow's projects and rooms as they are", Concerns: []string{}, Steps: []json.RawMessage{}}
	for _, p := range ps {
		team := p.Team
		if p.Room {
			raw, _ := json.Marshal(ProjectStep{Kind: KindRoom, Name: p.Name, Env: &p.Env, SlackChannel: &p.SlackChannel, Lead: &p.Persona, Team: &team})
			spec.Steps = append(spec.Steps, raw)
			continue
		}
		repos := p.Repos
		if repos == nil {
			repos = []projects.Repo{}
		}
		if team == nil {
			team = []string{}
		}
		raw, _ := json.Marshal(ProjectStep{Kind: KindProject, Name: p.Name, Env: &p.Env, SlackChannel: &p.SlackChannel,
			Repos: &repos, Lead: &p.Persona, Team: &team, DefaultFlow: &p.DefaultFlow})
		spec.Steps = append(spec.Steps, raw)
	}
	return spec, nil
}
