// Package memstore keeps everything in memory, state and configuration:
// the store of fast tests. A transaction holds one lock and rolls back on
// error.
package memstore

import (
	"cmp"
	"context"
	"fmt"
	"maps"
	"slices"
	"sync"
	"time"

	"github.com/bitbyone/uniflow/internal/protocol"
	"github.com/bitbyone/uniflow/internal/server/core"
	"github.com/bitbyone/uniflow/internal/server/core/blocks"
	"github.com/bitbyone/uniflow/internal/server/core/config"
	"github.com/bitbyone/uniflow/internal/server/core/fleet"
	"github.com/bitbyone/uniflow/internal/server/core/knowledge"
	"github.com/bitbyone/uniflow/internal/server/core/mcps"
	"github.com/bitbyone/uniflow/internal/server/core/plans"
	"github.com/bitbyone/uniflow/internal/server/core/projects"
	"github.com/bitbyone/uniflow/internal/server/core/runs"
	"github.com/bitbyone/uniflow/internal/server/core/threads"
)

type data struct {
	seq         int64
	settings    config.Settings
	personas    map[string]config.Persona
	faces       map[string][]byte
	texts       map[config.TextKey]config.ChangedText
	approvers   []config.Approver
	slackApps   map[string]config.SlackApp
	projects    map[int64]projects.Project
	workers     map[string]fleet.Worker
	tokens      map[string]fleet.Token
	threads     map[int64]threads.Thread
	messages    map[int64]threads.Message
	questions   map[int64]threads.Question
	attachments map[int64]threads.Attachment
	events      map[int64]threads.Event
	flows       map[int64]threads.FlowRun
	plans       map[int64]plans.Plan
	runs        map[int64]runs.Run
	logs        map[int64]runs.LogLine
	sources     map[int64]knowledge.Source
	items       map[int64]knowledge.Item
	versions    map[int64]version
	given       map[int64][]knowledge.Given // by run

	mcpServers map[int64]mcps.Server
	mcpSecrets map[int64]string       // by server
	runMCP     map[int64][]mcps.Given // by run

	blocks    map[int64]blocks.Block
	lists     map[blocks.Level][]int64
	overrides map[overridden]blocks.Override
}

// overridden is a block a level turns off or replaces.
type overridden struct {
	level blocks.Level
	block int64
}

func (d *data) clone() *data {
	c := *d
	c.slackApps = maps.Clone(d.slackApps)
	c.texts, c.faces = maps.Clone(d.texts), maps.Clone(d.faces)
	c.personas, c.projects, c.workers, c.tokens = maps.Clone(d.personas), maps.Clone(d.projects), maps.Clone(d.workers), maps.Clone(d.tokens)
	c.threads, c.messages, c.questions = maps.Clone(d.threads), maps.Clone(d.messages), maps.Clone(d.questions)
	c.attachments, c.runs, c.logs = maps.Clone(d.attachments), maps.Clone(d.runs), maps.Clone(d.logs)
	c.events, c.flows, c.plans = maps.Clone(d.events), maps.Clone(d.flows), maps.Clone(d.plans)
	c.sources, c.items, c.versions = maps.Clone(d.sources), maps.Clone(d.items), maps.Clone(d.versions)
	c.given = maps.Clone(d.given)
	c.mcpServers, c.mcpSecrets = maps.Clone(d.mcpServers), maps.Clone(d.mcpSecrets)
	c.runMCP = maps.Clone(d.runMCP)
	c.blocks, c.lists, c.overrides = maps.Clone(d.blocks), maps.Clone(d.lists), maps.Clone(d.overrides)
	return &c
}

type Store struct {
	mu  sync.Mutex
	d   *data
	now func() time.Time
}

func New() *Store {
	return &Store{now: time.Now, d: &data{
		personas: map[string]config.Persona{}, projects: map[int64]projects.Project{},
		slackApps: map[string]config.SlackApp{},
		faces:     map[string][]byte{}, texts: map[config.TextKey]config.ChangedText{},
		workers: map[string]fleet.Worker{}, tokens: map[string]fleet.Token{}, threads: map[int64]threads.Thread{},
		messages: map[int64]threads.Message{}, questions: map[int64]threads.Question{},
		attachments: map[int64]threads.Attachment{}, runs: map[int64]runs.Run{}, logs: map[int64]runs.LogLine{},
		events: map[int64]threads.Event{}, flows: map[int64]threads.FlowRun{}, plans: map[int64]plans.Plan{},
		sources: map[int64]knowledge.Source{}, items: map[int64]knowledge.Item{}, versions: map[int64]version{},
		given:      map[int64][]knowledge.Given{},
		mcpServers: map[int64]mcps.Server{}, mcpSecrets: map[int64]string{},
		runMCP: map[int64][]mcps.Given{},
		blocks: map[int64]blocks.Block{}, lists: map[blocks.Level][]int64{}, overrides: map[overridden]blocks.Override{},
	}}
}

type txKey struct{}

func (s *Store) InTx(ctx context.Context, fn func(ctx context.Context) error) error {
	if ctx.Value(txKey{}) != nil {
		return fn(ctx)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	saved := s.d.clone()
	if err := fn(context.WithValue(ctx, txKey{}, true)); err != nil {
		s.d = saved
		return err
	}
	return nil
}

// with runs f under the lock, unless ctx is in a transaction, which holds
// it already.
func with[T any](s *Store, ctx context.Context, f func(d *data) (T, error)) (T, error) {
	if ctx.Value(txKey{}) == nil {
		s.mu.Lock()
		defer s.mu.Unlock()
	}
	return f(s.d)
}

func do(s *Store, ctx context.Context, f func(d *data) error) error {
	_, err := with(s, ctx, func(d *data) (struct{}, error) { return struct{}{}, f(d) })
	return err
}

func get[K comparable, V any](m map[K]V, k K, what string) (V, error) {
	v, ok := m[k]
	if !ok {
		return v, fmt.Errorf("%s %v: %w", what, k, core.ErrNotFound)
	}
	return v, nil
}

func put[K comparable, V any](m map[K]V, k K, v V, what string) error {
	if _, ok := m[k]; !ok {
		return fmt.Errorf("%s %v: %w", what, k, core.ErrNotFound)
	}
	m[k] = v
	return nil
}

func sorted[K cmp.Ordered, V any](m map[K]V, keep func(V) bool) []V {
	var out []V
	for _, k := range slices.Sorted(maps.Keys(m)) {
		if keep == nil || keep(m[k]) {
			out = append(out, m[k])
		}
	}
	return out
}

func (d *data) next() int64 { d.seq++; return d.seq }

// config.Store

func (s *Store) ListPersonas(ctx context.Context) ([]config.Persona, error) {
	return with(s, ctx, func(d *data) ([]config.Persona, error) { return sorted(d.personas, nil), nil })
}

func (s *Store) GetPersona(ctx context.Context, name string) (config.Persona, error) {
	return with(s, ctx, func(d *data) (config.Persona, error) { return get(d.personas, name, "persona") })
}

func (s *Store) UpsertPersona(ctx context.Context, p config.Persona) error {
	return do(s, ctx, func(d *data) error { p.UpdatedAt = s.now(); d.personas[p.Name] = p; return nil })
}

func (s *Store) PutFace(ctx context.Context, hash string, png []byte) error {
	return do(s, ctx, func(d *data) error { d.faces[hash] = png; return nil })
}

func (s *Store) GetFace(ctx context.Context, hash string) ([]byte, error) {
	return with(s, ctx, func(d *data) ([]byte, error) { return get(d.faces, hash, "face") })
}

func (s *Store) ListFaces(ctx context.Context) ([]string, error) {
	return with(s, ctx, func(d *data) ([]string, error) { return slices.Sorted(maps.Keys(d.faces)), nil })
}

func (s *Store) DeleteFace(ctx context.Context, hash string) error {
	return do(s, ctx, func(d *data) error {
		delete(d.faces, hash)
		for name, p := range d.personas {
			if p.Face == hash {
				p.Face = ""
				d.personas[name] = p
			}
		}
		return nil
	})
}

func (s *Store) ListSlackApps(ctx context.Context) ([]config.SlackApp, error) {
	return with(s, ctx, func(d *data) ([]config.SlackApp, error) { return sorted(d.slackApps, nil), nil })
}

func (s *Store) PutSlackApp(ctx context.Context, a config.SlackApp) error {
	return do(s, ctx, func(d *data) error { d.slackApps[a.Persona] = a; return nil })
}

func (s *Store) DeleteSlackApp(ctx context.Context, persona string) error {
	return do(s, ctx, func(d *data) error { delete(d.slackApps, persona); return nil })
}

func (s *Store) ListTexts(ctx context.Context) ([]config.ChangedText, error) {
	return with(s, ctx, func(d *data) ([]config.ChangedText, error) { return sorted(d.texts, nil), nil })
}

func (s *Store) PutText(ctx context.Context, key config.TextKey, text string) error {
	return do(s, ctx, func(d *data) error {
		d.texts[key] = config.ChangedText{Key: key, Text: text, UpdatedAt: s.now()}
		return nil
	})
}

func (s *Store) DeleteText(ctx context.Context, key config.TextKey) error {
	return do(s, ctx, func(d *data) error { delete(d.texts, key); return nil })
}

func (s *Store) GetSettings(ctx context.Context) (config.Settings, error) {
	return with(s, ctx, func(d *data) (config.Settings, error) { return d.settings, nil })
}

func (s *Store) SaveSettings(ctx context.Context, v config.Settings) error {
	return do(s, ctx, func(d *data) error { d.settings = v; return nil })
}

func (s *Store) ListApprovers(ctx context.Context) ([]config.Approver, error) {
	return with(s, ctx, func(d *data) ([]config.Approver, error) { return slices.Clone(d.approvers), nil })
}

func (s *Store) SetApprovers(ctx context.Context, as []config.Approver) error {
	return do(s, ctx, func(d *data) error { d.approvers = slices.Clone(as); return nil })
}

// projects.Store

func (s *Store) CreateProject(ctx context.Context, p *projects.Project) error {
	return do(s, ctx, func(d *data) error {
		p.ID, p.CreatedAt = d.next(), s.now()
		d.projects[p.ID] = *p
		return nil
	})
}

func (s *Store) UpdateProject(ctx context.Context, p projects.Project) error {
	return do(s, ctx, func(d *data) error { return put(d.projects, p.ID, p, "project") })
}

func (s *Store) GetProject(ctx context.Context, id int64) (projects.Project, error) {
	return with(s, ctx, func(d *data) (projects.Project, error) { return get(d.projects, id, "project") })
}

func (s *Store) ListProjects(ctx context.Context) ([]projects.Project, error) {
	return with(s, ctx, func(d *data) ([]projects.Project, error) { return sorted(d.projects, nil), nil })
}

func (s *Store) ProjectBySlackChannel(ctx context.Context, channel string) (projects.Project, error) {
	return with(s, ctx, func(d *data) (projects.Project, error) {
		for _, p := range d.projects {
			if p.SlackChannel == channel {
				return p, nil
			}
		}
		return projects.Project{}, fmt.Errorf("project of channel %s: %w", channel, core.ErrNotFound)
	})
}

// fleet.Store

func (s *Store) UpsertWorker(ctx context.Context, w fleet.Worker) error {
	return do(s, ctx, func(d *data) error { d.workers[w.ID] = w; return nil })
}

func (s *Store) GetWorker(ctx context.Context, id string) (fleet.Worker, error) {
	return with(s, ctx, func(d *data) (fleet.Worker, error) { return get(d.workers, id, "worker") })
}

func (s *Store) ListWorkers(ctx context.Context) ([]fleet.Worker, error) {
	return with(s, ctx, func(d *data) ([]fleet.Worker, error) { return sorted(d.workers, nil), nil })
}

func (s *Store) DeleteWorker(ctx context.Context, id string) error {
	return do(s, ctx, func(d *data) error {
		if _, err := get(d.workers, id, "worker"); err != nil {
			return err
		}
		delete(d.workers, id)
		return nil
	})
}

// fleet.TokenStore

func (s *Store) ListTokens(ctx context.Context) ([]fleet.Token, error) {
	return with(s, ctx, func(d *data) ([]fleet.Token, error) { return sorted(d.tokens, nil), nil })
}

func (s *Store) PutToken(ctx context.Context, t fleet.Token) error {
	return do(s, ctx, func(d *data) error { d.tokens[t.Key()] = t; return nil })
}

func (s *Store) DeleteToken(ctx context.Context, t protocol.Token) error {
	return do(s, ctx, func(d *data) error { delete(d.tokens, t.Key()); return nil })
}

// threads.Store

func (s *Store) CreateThread(ctx context.Context, t *threads.Thread) error {
	return do(s, ctx, func(d *data) error {
		t.ID, t.CreatedAt, t.UpdatedAt = d.next(), s.now(), s.now()
		d.threads[t.ID] = *t
		return nil
	})
}

func (s *Store) GetThread(ctx context.Context, id int64) (threads.Thread, error) {
	return with(s, ctx, func(d *data) (threads.Thread, error) { return get(d.threads, id, "thread") })
}

func (s *Store) LockThread(ctx context.Context, id int64) (threads.Thread, error) {
	return s.GetThread(ctx, id)
}

func (s *Store) UpdateThread(ctx context.Context, t threads.Thread) error {
	return do(s, ctx, func(d *data) error { return put(d.threads, t.ID, t, "thread") })
}

func (s *Store) ListThreads(ctx context.Context, f threads.Filter) ([]threads.Thread, error) {
	return with(s, ctx, func(d *data) ([]threads.Thread, error) {
		out := sorted(d.threads, func(t threads.Thread) bool { return f.ProjectID == 0 || t.ProjectID == f.ProjectID })
		slices.Reverse(out)
		if f.Limit > 0 && len(out) > f.Limit {
			out = out[:f.Limit]
		}
		return out, nil
	})
}

func (s *Store) ThreadBySlack(ctx context.Context, channel, threadTS string) (threads.Thread, error) {
	return with(s, ctx, func(d *data) (threads.Thread, error) {
		for _, t := range d.threads {
			if t.SlackChannel == channel && t.SlackThreadTS == threadTS {
				return t, nil
			}
		}
		return threads.Thread{}, fmt.Errorf("thread %s/%s of Slack: %w", channel, threadTS, core.ErrNotFound)
	})
}

func (s *Store) CreateMessage(ctx context.Context, m *threads.Message) error {
	return do(s, ctx, func(d *data) error {
		m.ID, m.CreatedAt = d.next(), s.now()
		kept := *m
		kept.Attachments = nil // each is created on its own
		d.messages[m.ID] = kept
		return nil
	})
}

func (s *Store) MessageBySlack(ctx context.Context, channel, ts string) (threads.Message, error) {
	return with(s, ctx, func(d *data) (threads.Message, error) {
		for _, m := range d.messages {
			if ts != "" && m.SlackTS == ts && d.threads[m.ThreadID].SlackChannel == channel {
				return m, nil
			}
		}
		return threads.Message{}, fmt.Errorf("message %s/%s of Slack: %w", channel, ts, core.ErrNotFound)
	})
}

func (s *Store) GetMessage(ctx context.Context, id int64) (threads.Message, error) {
	return with(s, ctx, func(d *data) (threads.Message, error) { return get(d.messages, id, "message") })
}

func (s *Store) UpdateMessage(ctx context.Context, m threads.Message) error {
	return do(s, ctx, func(d *data) error { return put(d.messages, m.ID, m, "message") })
}

func (s *Store) ListMessages(ctx context.Context, threadID, afterID int64) ([]threads.Message, error) {
	return with(s, ctx, func(d *data) ([]threads.Message, error) {
		return sorted(d.messages, func(m threads.Message) bool { return m.ThreadID == threadID && m.ID > afterID }), nil
	})
}

func (s *Store) CreateQuestion(ctx context.Context, q *threads.Question) error {
	return do(s, ctx, func(d *data) error {
		q.ID, q.CreatedAt = d.next(), s.now()
		d.questions[q.ID] = *q
		return nil
	})
}

func (s *Store) LockQuestion(ctx context.Context, id int64) (threads.Question, error) {
	return with(s, ctx, func(d *data) (threads.Question, error) { return get(d.questions, id, "question") })
}

func (s *Store) UpdateQuestion(ctx context.Context, q threads.Question) error {
	return do(s, ctx, func(d *data) error { return put(d.questions, q.ID, q, "question") })
}

func (s *Store) ListQuestions(ctx context.Context, threadID int64) ([]threads.Question, error) {
	return with(s, ctx, func(d *data) ([]threads.Question, error) {
		return sorted(d.questions, func(q threads.Question) bool { return q.ThreadID == threadID }), nil
	})
}

func (s *Store) OpenQuestions(ctx context.Context) ([]threads.Question, error) {
	return with(s, ctx, func(d *data) ([]threads.Question, error) {
		return sorted(d.questions, func(q threads.Question) bool { return q.Open() && d.threads[q.ThreadID].State.Active() }), nil
	})
}

func (s *Store) CreateAttachment(ctx context.Context, messageID int64, a *threads.Attachment) error {
	return do(s, ctx, func(d *data) error {
		m, err := get(d.messages, messageID, "message")
		if err != nil {
			return err
		}
		a.ID = d.next()
		d.attachments[a.ID] = *a
		m.Attachments = append(slices.Clone(m.Attachments), a.WithoutData())
		d.messages[m.ID] = m
		return nil
	})
}

func (s *Store) GetAttachment(ctx context.Context, id int64) (threads.Attachment, error) {
	return with(s, ctx, func(d *data) (threads.Attachment, error) { return get(d.attachments, id, "attachment") })
}

func (s *Store) GetFlowRun(ctx context.Context, threadID int64) (threads.FlowRun, bool, error) {
	type got struct {
		f  threads.FlowRun
		ok bool
	}
	g, err := with(s, ctx, func(d *data) (got, error) {
		f, ok := d.flows[threadID]
		return got{cloneFlow(f), ok}, nil
	})
	return g.f, g.ok, err
}

func (s *Store) PutFlowRun(ctx context.Context, f threads.FlowRun) error {
	return do(s, ctx, func(d *data) error {
		d.flows[f.ThreadID] = cloneFlow(f)
		return nil
	})
}

// cloneFlow copies a flow run's maps, which a caller changes.
func cloneFlow(f threads.FlowRun) threads.FlowRun {
	f.Visits, f.Outputs, f.Extra = maps.Clone(f.Visits), maps.Clone(f.Outputs), maps.Clone(f.Extra)
	return f
}

func (s *Store) CreateEvent(ctx context.Context, e *threads.Event) error {
	return do(s, ctx, func(d *data) error {
		e.ID = d.next()
		d.events[e.ID] = *e
		return nil
	})
}

func (s *Store) ListEvents(ctx context.Context, threadID, afterID int64) ([]threads.Event, error) {
	return with(s, ctx, func(d *data) ([]threads.Event, error) {
		return sorted(d.events, func(e threads.Event) bool { return e.ThreadID == threadID && e.ID > afterID }), nil
	})
}

// plans.Store

func (s *Store) CreatePlan(ctx context.Context, p *plans.Plan) error {
	return do(s, ctx, func(d *data) error {
		p.ID = d.next()
		d.plans[p.ID] = *p
		return nil
	})
}

func (s *Store) GetPlan(ctx context.Context, id int64) (plans.Plan, error) {
	return with(s, ctx, func(d *data) (plans.Plan, error) { return get(d.plans, id, "plan") })
}

func (s *Store) LockPlan(ctx context.Context, id int64) (plans.Plan, error) {
	return s.GetPlan(ctx, id)
}

func (s *Store) UpdatePlan(ctx context.Context, p plans.Plan) error {
	return do(s, ctx, func(d *data) error { return put(d.plans, p.ID, p, "plan") })
}

func (s *Store) ListPlans(ctx context.Context, limit int) ([]plans.Plan, error) {
	return with(s, ctx, func(d *data) ([]plans.Plan, error) {
		all := sorted(d.plans, func(plans.Plan) bool { return true })
		slices.Reverse(all)
		if len(all) > limit {
			all = all[:limit]
		}
		return all, nil
	})
}

func (s *Store) PlanByQuestion(ctx context.Context, questionID int64) (plans.Plan, error) {
	return with(s, ctx, func(d *data) (plans.Plan, error) {
		for _, p := range d.plans {
			if p.QuestionID == questionID && questionID != 0 {
				return p, nil
			}
		}
		return plans.Plan{}, fmt.Errorf("plan of question %d: %w", questionID, core.ErrNotFound)
	})
}

// runs.Store

func (s *Store) CreateRun(ctx context.Context, r *runs.Run) error {
	return do(s, ctx, func(d *data) error {
		r.ID, r.CreatedAt = d.next(), s.now()
		d.runs[r.ID] = *r
		return nil
	})
}

func (s *Store) GetRun(ctx context.Context, id int64) (runs.Run, error) {
	return with(s, ctx, func(d *data) (runs.Run, error) { return get(d.runs, id, "run") })
}

func (s *Store) LockRun(ctx context.Context, id int64) (runs.Run, error) { return s.GetRun(ctx, id) }

func (s *Store) SetRunUsage(ctx context.Context, runID int64, u protocol.Usage) error {
	return do(s, ctx, func(d *data) error {
		r, err := get(d.runs, runID, "run")
		if err != nil {
			return err
		}
		r.Usage = u
		d.runs[runID] = r
		return nil
	})
}

func (s *Store) UpdateRun(ctx context.Context, r runs.Run) error {
	return do(s, ctx, func(d *data) error { return put(d.runs, r.ID, r, "run") })
}

func (s *Store) SetRunSteps(ctx context.Context, runID int64, steps []runs.Step) error {
	return do(s, ctx, func(d *data) error {
		r, err := get(d.runs, runID, "run")
		if err != nil {
			return err
		}
		r.Steps = slices.Clone(steps)
		d.runs[runID] = r
		return nil
	})
}

func (s *Store) StartedRuns(ctx context.Context, env string, limit int) ([]runs.Run, error) {
	return with(s, ctx, func(d *data) ([]runs.Run, error) {
		out := sorted(d.runs, func(r runs.Run) bool { return r.Env == env && len(r.Steps) > 0 })
		slices.Reverse(out)
		return out[:min(limit, len(out))], nil
	})
}

func (s *Store) EndedRuns(ctx context.Context, limit int) ([]runs.Run, error) {
	return with(s, ctx, func(d *data) ([]runs.Run, error) {
		out := sorted(d.runs, func(r runs.Run) bool { return r.FinishedAt != nil })
		slices.SortStableFunc(out, func(a, b runs.Run) int { return b.FinishedAt.Compare(*a.FinishedAt) })
		return out[:min(limit, len(out))], nil
	})
}

func (s *Store) ListRuns(ctx context.Context, threadID int64) ([]runs.Run, error) {
	return with(s, ctx, func(d *data) ([]runs.Run, error) {
		return sorted(d.runs, func(r runs.Run) bool { return r.ThreadID == threadID }), nil
	})
}

func (s *Store) LastMeasured(ctx context.Context, agent, model string) (runs.Run, error) {
	return with(s, ctx, func(d *data) (runs.Run, error) {
		out := sorted(d.runs, func(r runs.Run) bool {
			return r.Agent == agent && r.Model == model && r.GivenTokens > 0 && r.Usage.ContextStart > 0
		})
		if len(out) == 0 {
			return runs.Run{}, fmt.Errorf("a measured run of %s: %w", agent, core.ErrNotFound)
		}
		return out[len(out)-1], nil
	})
}

func (s *Store) LockQueuedRuns(ctx context.Context, limit int) ([]runs.Run, error) {
	return with(s, ctx, func(d *data) ([]runs.Run, error) {
		out := sorted(d.runs, func(r runs.Run) bool { return r.State == runs.StateQueued })
		return out[:min(limit, len(out))], nil
	})
}

func (s *Store) ActiveRuns(ctx context.Context) ([]runs.Run, error) {
	return with(s, ctx, func(d *data) ([]runs.Run, error) {
		return sorted(d.runs, func(r runs.Run) bool { return r.State.Active() }), nil
	})
}

func (s *Store) AppendLogs(ctx context.Context, runID int64, lines []string) error {
	return do(s, ctx, func(d *data) error {
		for _, l := range lines {
			id := d.next()
			d.logs[id] = runs.LogLine{ID: id, RunID: runID, Line: l, At: s.now()}
		}
		return nil
	})
}

func (s *Store) ListLogs(ctx context.Context, runID, afterID int64, limit int) ([]runs.LogLine, error) {
	return with(s, ctx, func(d *data) ([]runs.LogLine, error) {
		out := sorted(d.logs, func(l runs.LogLine) bool { return l.RunID == runID && l.ID > afterID })
		if limit > 0 && len(out) > limit {
			out = out[len(out)-limit:]
		}
		return out, nil
	})
}
