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
	"github.com/bitbyone/uniflow/internal/server/core/tasks"
)

// A project's flow runs a task step by step: each step a persona's run,
// the person's answer, or a persona leading freely; where it goes next
// is the step's outcome's (ADR 0019).

// Free is the flow of a task its lead decides.
const Free = "free"

// flowNamed is a first message that names the flow to run: "flow:review …".
var flowNamed = regexp.MustCompile(`^\s*flow:([\w-]+)\s*`)

// flowState is a task's flow at work: where it is and what it is.
type flowState struct {
	run  tasks.FlowRun
	def  *projects.FlowDef
	step *projects.Step
}

// flowOf is the flow the task runs, if one is at work.
func (s *Service) flowOf(ctx context.Context, taskID int64) (*flowState, error) {
	fr, ok, err := s.Tasks.FlowRun(ctx, taskID)
	if err != nil || !ok || !fr.Active() {
		return nil, err
	}
	def, err := projects.ReadFlow(fr.Source)
	if err != nil {
		return nil, fmt.Errorf("flow %s of task %d: %w", fr.Name, taskID, err)
	}
	st := def.Steps[fr.Step]
	if st == nil {
		return nil, fmt.Errorf("flow %s of task %d has no step %s", fr.Name, taskID, fr.Step)
	}
	return &flowState{run: fr, def: def, step: st}, nil
}

// pickFlow names the flow a task runs: the one chosen, the one its first
// message names, none when the message names a persona to lead it, else
// the project's default.
func (s *Service) pickFlow(ctx context.Context, t tasks.Task, p projects.Project) (string, error) {
	if t.Flow != "" {
		return t.Flow, nil
	}
	ms, err := s.Tasks.Messages(ctx, t.ID, 0)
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
	return flow, s.Tasks.SetFlow(ctx, t.ID, flow)
}

// startFlow runs a project's flow on a task from its start; a task
// reopened starts it again, with what its steps handed on before.
func (s *Service) startFlow(ctx context.Context, t tasks.Task, p projects.Project) error {
	f, ok := p.Flow(t.Flow)
	if !ok {
		return s.Tasks.Fail(ctx, t.ID, fmt.Sprintf("Project %s has no flow %s.", p.Name, t.Flow))
	}
	def, errs := projects.ParseFlow(f.Source, p)
	if len(errs) > 0 {
		return s.Tasks.Fail(ctx, t.ID, fmt.Sprintf("Flow %s cannot run: %s.", f.Name, strings.Join(errs, "; ")))
	}
	fr, _, err := s.Tasks.FlowRun(ctx, t.ID)
	if err != nil {
		return err
	}
	if fr.Active() {
		return nil
	}
	outputs := fr.Outputs
	if outputs == nil {
		outputs = map[string]tasks.StepOutput{}
	}
	fr = tasks.FlowRun{TaskID: t.ID, Name: f.Name, Source: f.Source, Visits: map[string]int{}, Outputs: outputs, Extra: map[string]int{}}
	if t.Lead == "" {
		if err := s.Tasks.SetLead(ctx, t.ID, p.Persona); err != nil {
			return err
		}
	}
	return s.enter(ctx, t.ID, p.Env, fr, def, def.Start)
}

// enter takes the flow to a step: a persona's run, or the person's
// question; done or fail end it. A step that ran its max_visits goes
// where on_max says.
func (s *Service) enter(ctx context.Context, taskID int64, env string, fr tasks.FlowRun, def *projects.FlowDef, step string) error {
	for hops := 0; hops <= len(def.Steps); hops++ {
		if step == projects.FlowDone || step == projects.FlowFail {
			return s.endFlow(ctx, taskID, fr, step)
		}
		st := def.Steps[step]
		if st == nil {
			return s.endFlow(ctx, taskID, fr, projects.FlowFail)
		}
		round := fr.Visits[step] + 1
		if st.MaxVisits > 0 && round > st.MaxVisits+fr.Extra[step] {
			switch st.OnMax {
			case projects.FlowAsk:
				return s.askPastMax(ctx, taskID, fr, step, round-1)
			case "":
				return s.endFlow(ctx, taskID, fr, projects.FlowFail)
			}
			step = st.OnMax
			continue
		}
		fr.Visits[step], fr.Step = round, step
		if err := s.Tasks.SaveFlowRun(ctx, fr); err != nil {
			return err
		}
		if err := s.Tasks.Record(ctx, tasks.Event{TaskID: taskID, Kind: tasks.EventFlowStep, Actor: "uniflow", ActorKind: tasks.AuthorSystem,
			Target: st.Persona, Summary: fmt.Sprintf("%s · %s, round %d", fr.Name, step, round),
			Data: tasks.EventData(map[string]any{"flow": fr.Name, "step": step, "kind": st.Kind(), "round": round, "persona": st.Persona})}); err != nil {
			return err
		}
		if st.Kind() == "ask" {
			text, err := stepText(st.Ask, fr, round)
			if err != nil {
				return err
			}
			opts := make([]tasks.Option, 0, len(st.Options))
			for _, o := range st.Options {
				opts = append(opts, tasks.Option{Label: o})
			}
			_, err = s.Tasks.Ask(ctx, taskID, 0, "flow:"+step, tasks.System(), text, opts)
			return err
		}
		_, err := s.queue(ctx, taskID, env, st.Persona, st.Model, st.Effort)
		return err
	}
	return s.endFlow(ctx, taskID, fr, projects.FlowFail)
}

// Answers to a step that ran its max_visits.
const (
	onceMore  = "One more round"
	finishNow = "Finish the task"
	failNow   = "Fail the task"
)

// askPastMax asks the person how to go on once a step ran its rounds.
func (s *Service) askPastMax(ctx context.Context, taskID int64, fr tasks.FlowRun, step string, rounds int) error {
	if err := s.Tasks.SaveFlowRun(ctx, fr); err != nil {
		return err
	}
	text := fmt.Sprintf("Step %s of flow %s ran %d times, its most. How shall it go on?", step, fr.Name, rounds)
	_, err := s.Tasks.Ask(ctx, taskID, 0, "flowmax:"+step, tasks.System(), text,
		[]tasks.Option{{Label: onceMore}, {Label: finishNow}, {Label: failNow}})
	return err
}

// flowAnswered goes on with a flow the person answered a question of.
func (s *Service) flowAnswered(ctx context.Context, q tasks.Question) error {
	tm, err := s.team(ctx, q.TaskID)
	if err != nil {
		return err
	}
	fr, ok, err := s.Tasks.FlowRun(ctx, q.TaskID)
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
			return s.endFlow(ctx, q.TaskID, fr, projects.FlowDone)
		case failNow:
			return s.endFlow(ctx, q.TaskID, fr, projects.FlowFail)
		}
		fr.Extra[step]++
		return s.enter(ctx, q.TaskID, tm.project.Env, fr, def, step)
	}
	step := strings.TrimPrefix(q.CallID, "flow:")
	return s.advance(ctx, tm, fr, def, step, q.Answer, q.Answer, q.AnsweredBy)
}

// advance keeps what a step handed on and goes where its outcome leads.
func (s *Service) advance(ctx context.Context, tm team, fr tasks.FlowRun, def *projects.FlowDef, step, outcome, summary, by string) error {
	st := def.Steps[step]
	if st == nil {
		return fmt.Errorf("flow %s has no step %s", fr.Name, step)
	}
	fr.Outputs[step] = tasks.StepOutput{Summary: summary, Outcome: outcome, Round: fr.Visits[step], By: by}
	return s.enter(ctx, tm.task.ID, tm.project.Env, fr, def, st.Then(outcome))
}

// endFlow ends a task's flow: done finishes the task with what its last
// step handed on, fail fails it.
func (s *Service) endFlow(ctx context.Context, taskID int64, fr tasks.FlowRun, how string) error {
	at := fr.Step
	fr.Step, fr.Ended = "", how
	if err := s.Tasks.SaveFlowRun(ctx, fr); err != nil {
		return err
	}
	if err := s.Tasks.Record(ctx, tasks.Event{TaskID: taskID, Kind: tasks.EventFlowEnded, Actor: "uniflow", ActorKind: tasks.AuthorSystem,
		Summary: fmt.Sprintf("%s %s", fr.Name, how), Data: tasks.EventData(map[string]any{"flow": fr.Name, "how": how, "step": at})}); err != nil {
		return err
	}
	if how == projects.FlowFail {
		return s.Tasks.Fail(ctx, taskID, fmt.Sprintf("Flow %s failed at step %s.", fr.Name, at))
	}
	last := fr.Outputs[at].Summary
	return s.Tasks.Finish(ctx, taskID, tasks.System(), cmp.Or(last, fmt.Sprintf("Flow %s is done.", fr.Name)))
}

// finishStep is the persona of a flow's step saying it is done.
func (s *Service) finishStep(ctx context.Context, r Run, tm team, from tasks.Author, a protocol.FinishArgs) (string, error) {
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
		if _, err := s.Tasks.Say(ctx, r.TaskID, from, fmt.Sprintf("*%s*\n%s", head, a.Summary), nil); err != nil {
			return err
		}
		if err := s.end(ctx, r, StateFinished, a.Summary, "finished"); err != nil {
			return err
		}
		return s.advance(ctx, tm, tm.flow.run, tm.flow.def, step, outcome, a.Summary, r.Persona)
	})
	return fmt.Sprintf("Done: step %s ended%s. Your session ends now.", step, map[bool]string{true: " with " + outcome, false: ""}[outcome != ""]), err
}

// stepData is what a step's text can use.
type stepData struct {
	Task  tasks.Task
	Steps map[string]tasks.StepOutput
	Round int
}

func stepText(text string, fr tasks.FlowRun, round int) (string, error) {
	return renderStep(text, stepData{Steps: fr.Outputs, Round: round})
}

func renderStep(text string, d stepData) (string, error) {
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

// stepBrief tells the persona of a flow's step what its step is.
func stepBrief(tm team) (string, error) {
	f := tm.flow
	round := f.run.Visits[f.run.Step]
	do, err := renderStep(f.step.Do, stepData{Task: tm.task, Steps: f.run.Outputs, Round: round})
	if err != nil {
		return "", err
	}
	var b strings.Builder
	fmt.Fprintf(&b, "\n\n# Your step\nThis task runs the flow %s. You do its step %s", f.run.Name, f.run.Step)
	if round > 1 {
		fmt.Fprintf(&b, ", round %d", round)
	}
	fmt.Fprintf(&b, ", on the task's branch, %s.\n\n%s\n\n", branch(tm, tm.lead), do)
	if len(f.step.Outcomes) > 0 {
		fmt.Fprintf(&b, "When the step is done, call finish with a summary and an outcome, one of: %s.", strings.Join(f.step.Outcomes, ", "))
	} else {
		b.WriteString("When the step is done, call finish with a summary of what you did.")
	}
	if !f.step.Free {
		b.WriteString(" Do the step yourself: it hands no work to others.")
	}
	return b.String(), nil
}
