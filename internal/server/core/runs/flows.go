package runs

import (
	"cmp"
	"context"
	"fmt"
	"regexp"
	"slices"
	"strings"
	"text/template"

	"github.com/bitbyone/uniflow/internal/protocol"
	"github.com/bitbyone/uniflow/internal/server/core/projects"
	"github.com/bitbyone/uniflow/internal/server/core/threads"
)

// A project's flow runs a thread step by step: each step a persona's run,
// the person's answer, or a persona leading freely; where it goes next
// is the step's outcome's (ADR 0019).

// Free is the flow of a thread its lead decides.
const Free = "free"

// flowNamed is a first message that names the flow to run: "flow:review …".
var flowNamed = regexp.MustCompile(`^\s*flow:([\w-]+)\s*`)

// flowState is a thread's flow at work: where it is and what it is.
type flowState struct {
	run  threads.FlowRun
	def  *projects.FlowDef
	step *projects.Step
}

// flowOf is the flow the thread runs, if one is at work.
func (s *Service) flowOf(ctx context.Context, threadID int64) (*flowState, error) {
	fr, ok, err := s.Threads.FlowRun(ctx, threadID)
	if err != nil || !ok || !fr.Active() {
		return nil, err
	}
	def, err := projects.ReadFlow(fr.Source)
	if err != nil {
		return nil, fmt.Errorf("flow %s of thread %d: %w", fr.Name, threadID, err)
	}
	st := def.Steps[fr.Step]
	if st == nil {
		return nil, fmt.Errorf("flow %s of thread %d has no step %s", fr.Name, threadID, fr.Step)
	}
	return &flowState{run: fr, def: def, step: st}, nil
}

// pickFlow names the flow a thread runs: the one chosen, the one its first
// message names, none when the message names a persona to lead it, else
// the project's default.
func (s *Service) pickFlow(ctx context.Context, t threads.Thread, p projects.Project) (string, error) {
	if t.Flow != "" {
		return t.Flow, nil
	}
	ms, err := s.Threads.Messages(ctx, t.ID, 0)
	if err != nil {
		return "", err
	}
	flow := cmp.Or(p.DefaultFlow, Free)
	if len(ms) > 0 {
		if m := flowNamed.FindStringSubmatch(ms[0].Text); m != nil {
			flow = m[1]
		} else if t.Lead != "" {
			flow = Free
		}
	}
	return flow, s.Threads.SetFlow(ctx, t.ID, flow)
}

// startFlow runs a project's flow on a thread from its start; a thread
// reopened starts it again, with what its steps handed on before.
func (s *Service) startFlow(ctx context.Context, t threads.Thread, p projects.Project) error {
	f, ok := p.Flow(t.Flow)
	if !ok {
		return s.Threads.Fail(ctx, t.ID, fmt.Sprintf("Project %s has no flow %s.", p.Name, t.Flow))
	}
	def, errs := projects.ParseFlow(f.Source, p)
	if len(errs) > 0 {
		return s.Threads.Fail(ctx, t.ID, fmt.Sprintf("Flow %s cannot run: %s.", f.Name, strings.Join(errs, "; ")))
	}
	fr, _, err := s.Threads.FlowRun(ctx, t.ID)
	if err != nil {
		return err
	}
	if fr.Active() {
		return nil
	}
	outputs := fr.Outputs
	if outputs == nil {
		outputs = map[string]threads.StepOutput{}
	}
	fr = threads.FlowRun{ThreadID: t.ID, Name: f.Name, Source: f.Source, Visits: map[string]int{}, Outputs: outputs, Extra: map[string]int{}}
	if t.Lead == "" {
		if err := s.Threads.SetLead(ctx, t.ID, p.Persona); err != nil {
			return err
		}
	}
	return s.enter(ctx, t.ID, p.Env, fr, def, def.Start)
}

// enter takes the flow to a step: a persona's run, or the person's
// question; done or fail end it. A step that ran its max_visits goes
// where on_max says.
func (s *Service) enter(ctx context.Context, threadID int64, env string, fr threads.FlowRun, def *projects.FlowDef, step string) error {
	for hops := 0; hops <= len(def.Steps); hops++ {
		if step == projects.FlowDone || step == projects.FlowFail {
			return s.endFlow(ctx, threadID, fr, step)
		}
		st := def.Steps[step]
		if st == nil {
			return s.endFlow(ctx, threadID, fr, projects.FlowFail)
		}
		round := fr.Visits[step] + 1
		if st.MaxVisits > 0 && round > st.MaxVisits+fr.Extra[step] {
			switch st.OnMax {
			case projects.FlowAsk:
				return s.askPastMax(ctx, threadID, fr, step, round-1)
			case "":
				return s.endFlow(ctx, threadID, fr, projects.FlowFail)
			}
			step = st.OnMax
			continue
		}
		fr.Visits[step], fr.Step = round, step
		if err := s.Threads.SaveFlowRun(ctx, fr); err != nil {
			return err
		}
		if err := s.Threads.Record(ctx, threads.Event{ThreadID: threadID, Kind: threads.EventFlowStep, Actor: "uniflow", ActorKind: threads.AuthorSystem,
			Target: st.Persona, Summary: fmt.Sprintf("%s · %s, round %d", fr.Name, step, round),
			Data: threads.EventData(map[string]any{"flow": fr.Name, "step": step, "kind": st.Kind(), "round": round, "persona": st.Persona})}); err != nil {
			return err
		}
		if st.Kind() == "ask" {
			text, err := stepText(st.Ask, fr, round)
			if err != nil {
				return err
			}
			opts := make([]threads.Option, 0, len(st.Options))
			for _, o := range st.Options {
				opts = append(opts, threads.Option{Label: o})
			}
			_, err = s.Threads.Ask(ctx, threadID, 0, "flow:"+step, threads.System(), text, opts)
			return err
		}
		_, err := s.queue(ctx, threadID, env, st.Persona, st.Model, st.Effort)
		return err
	}
	return s.endFlow(ctx, threadID, fr, projects.FlowFail)
}

// Answers to a step that ran its max_visits.
const (
	onceMore  = "One more round"
	finishNow = "Finish the thread"
	failNow   = "Fail the thread"
)

// askPastMax asks the person how to go on once a step ran its rounds.
func (s *Service) askPastMax(ctx context.Context, threadID int64, fr threads.FlowRun, step string, rounds int) error {
	if err := s.Threads.SaveFlowRun(ctx, fr); err != nil {
		return err
	}
	text := fmt.Sprintf("Step %s of flow %s ran %d times, its most. How shall it go on?", step, fr.Name, rounds)
	_, err := s.Threads.Ask(ctx, threadID, 0, "flowmax:"+step, threads.System(), text,
		[]threads.Option{{Label: onceMore}, {Label: finishNow}, {Label: failNow}})
	return err
}

// flowAnswered goes on with a flow the person answered a question of.
func (s *Service) flowAnswered(ctx context.Context, q threads.Question) error {
	tm, err := s.team(ctx, q.ThreadID)
	if err != nil {
		return err
	}
	fr, ok, err := s.Threads.FlowRun(ctx, q.ThreadID)
	if err != nil || !ok {
		return err
	}
	def, err := projects.ReadFlow(fr.Source)
	if err != nil {
		return err
	}
	if step, ok := strings.CutPrefix(q.CallID, "flowmax:"); ok {
		switch q.Answer {
		case finishNow:
			return s.endFlow(ctx, q.ThreadID, fr, projects.FlowDone)
		case failNow:
			return s.endFlow(ctx, q.ThreadID, fr, projects.FlowFail)
		}
		fr.Extra[step]++
		return s.enter(ctx, q.ThreadID, tm.project.Env, fr, def, step)
	}
	step := strings.TrimPrefix(q.CallID, "flow:")
	return s.advance(ctx, tm, fr, def, step, q.Answer, q.Answer, q.AnsweredBy)
}

// advance keeps what a step handed on and goes where its outcome leads.
func (s *Service) advance(ctx context.Context, tm team, fr threads.FlowRun, def *projects.FlowDef, step, outcome, summary, by string) error {
	st := def.Steps[step]
	if st == nil {
		return fmt.Errorf("flow %s has no step %s", fr.Name, step)
	}
	fr.Outputs[step] = threads.StepOutput{Summary: summary, Outcome: outcome, Round: fr.Visits[step], By: by}
	return s.enter(ctx, tm.thread.ID, tm.project.Env, fr, def, st.Then(outcome))
}

// endFlow ends a thread's flow: done finishes the thread with what its last
// step handed on, fail fails it.
func (s *Service) endFlow(ctx context.Context, threadID int64, fr threads.FlowRun, how string) error {
	at := fr.Step
	fr.Step, fr.Ended = "", how
	if err := s.Threads.SaveFlowRun(ctx, fr); err != nil {
		return err
	}
	if err := s.Threads.Record(ctx, threads.Event{ThreadID: threadID, Kind: threads.EventFlowEnded, Actor: "uniflow", ActorKind: threads.AuthorSystem,
		Summary: fmt.Sprintf("%s %s", fr.Name, how), Data: threads.EventData(map[string]any{"flow": fr.Name, "how": how, "step": at})}); err != nil {
		return err
	}
	if how == projects.FlowFail {
		return s.Threads.Fail(ctx, threadID, fmt.Sprintf("Flow %s failed at step %s.", fr.Name, at))
	}
	last := fr.Outputs[at].Summary
	return s.Threads.Finish(ctx, threadID, threads.System(), cmp.Or(last, fmt.Sprintf("Flow %s is done.", fr.Name)))
}

// finishStep is the persona of a flow's step saying it is done.
func (s *Service) finishStep(ctx context.Context, r Run, tm team, from threads.Author, a protocol.FinishArgs) (string, error) {
	st := tm.flow.step
	outcome := strings.TrimSpace(a.Outcome)
	if len(st.Outcomes) > 0 && !slices.Contains(st.Outcomes, outcome) {
		return "", fmt.Errorf("finish your step with an outcome, one of: %s", strings.Join(st.Outcomes, ", "))
	}
	step := tm.flow.run.Step
	err := s.commit(ctx, func(ctx context.Context) error {
		unread, err := s.unread(ctx, r)
		if err != nil {
			return err
		}
		if len(unread) > 0 {
			return fmt.Errorf("%d message(s) for you are unread: call read_messages, and finish only if the step is still done", len(unread))
		}
		if others, err := s.othersAtWork(ctx, r); err != nil {
			return err
		} else if len(others) > 0 {
			return fmt.Errorf("%s still at work: wait for what they hand back, or send_message them to stop", strings.Join(others, ", "))
		}
		head := step
		if outcome != "" {
			head += " → " + outcome
		}
		if _, err := s.Threads.Say(ctx, r.ThreadID, from, fmt.Sprintf("*%s*\n%s", head, a.Summary), nil); err != nil {
			return err
		}
		if err := s.end(ctx, r, StateFinished, a.Summary, "finished"); err != nil {
			return err
		}
		return s.advance(ctx, tm, tm.flow.run, tm.flow.def, step, outcome, a.Summary, r.Persona)
	})
	return fmt.Sprintf("Done: step %s ended%s. Your session ends now.", step, map[bool]string{true: " with " + outcome, false: ""}[outcome != ""]), err
}

// stepInput is what a step's text can use.
type stepInput struct {
	Thread threads.Thread
	Steps  map[string]threads.StepOutput
	Round  int
}

func stepText(text string, fr threads.FlowRun, round int) (string, error) {
	return renderStep(text, stepInput{Steps: fr.Outputs, Round: round})
}

func renderStep(text string, d stepInput) (string, error) {
	t, err := template.New("step").Parse(text)
	if err != nil {
		return "", fmt.Errorf("step text: %w", err)
	}
	var b strings.Builder
	if err := t.Execute(&b, d); err != nil {
		return "", fmt.Errorf("step text: %w", err)
	}
	return strings.TrimSpace(b.String()), nil
}

// stepData is what the persona of a flow's step is told of it.
func stepData(tm team) (map[string]any, error) {
	f := tm.flow
	round := f.run.Visits[f.run.Step]
	do, err := renderStep(f.step.Do, stepInput{Thread: tm.thread, Steps: f.run.Outputs, Round: round})
	if err != nil {
		return nil, err
	}
	return map[string]any{"Flow": f.run.Name, "Step": f.run.Step, "Round": round, "Branch": branch(tm, tm.lead), "Do": do,
		"Outcomes": strings.Join(f.step.Outcomes, ", "), "Free": f.step.Free}, nil
}
