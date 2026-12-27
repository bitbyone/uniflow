package tasks

import (
	"context"
	"encoding/json"
	"strings"
	"time"

	"github.com/bitbyone/uniflow/internal/server/core"
)

// Event is one step of a task as it went: who did what, to whom, when,
// and its details. A task's events are how the person sees its agents
// work together, and what a flow of steps will be built on.
type Event struct {
	ID     int64     `json:"id"`
	TaskID int64     `json:"task_id"`
	RunID  int64     `json:"run_id,omitempty"`
	At     time.Time `json:"at"`
	Kind   EventKind `json:"kind"`
	// Actor is who did it: a persona's name, a person's, or uniflow.
	Actor     string     `json:"actor"`
	ActorKind AuthorKind `json:"actor_kind"`
	// Target is whom it was for: a persona, "" for the thread.
	Target  string `json:"target,omitempty"`
	Summary string `json:"summary"`
	// Data are its details, which its kind says.
	Data json.RawMessage `json:"data,omitempty"`
}

type EventKind string

const (
	EventTaskState   EventKind = "task.state"   // data: from, to
	EventMessage     EventKind = "message"      // data: message_id, kind, question_id, text
	EventRunQueued   EventKind = "run.queued"   // data: agent, model, effort
	EventRunAssigned EventKind = "run.assigned" // data: worker, prompt, branch
	EventRunStarted  EventKind = "run.started"  // data: worker
	EventRunEnded    EventKind = "run.ended"    // data: state, error, summary, usage
	EventTool        EventKind = "tool"         // data: tool, args, result, error, ms
	EventTurn        EventKind = "turn"         // data: turn, input_tokens, output_tokens, cost: the turn's own
	EventFlowStep    EventKind = "flow.step"    // data: flow, step, kind, round, persona
	EventFlowEnded   EventKind = "flow.ended"   // data: flow, how (done, fail), step
	EventPlan        EventKind = "plan"         // data: plan_id, state, results, decided_by
)

// maxEventText is how much of a text an event keeps.
const maxEventText = 16 << 10

// Record keeps an event of a task, in the transaction under way if there
// is one.
func (s *Service) Record(ctx context.Context, e Event) error {
	if e.At.IsZero() {
		e.At = s.now()
	}
	return s.commit(ctx, func(ctx context.Context) error {
		if err := s.store.CreateEvent(ctx, &e); err != nil {
			return err
		}
		core.OutboxFrom(ctx).Publish(core.LiveEvent{Kind: core.LiveTaskEvent, TaskID: e.TaskID, ID: e.ID})
		return nil
	})
}

// Events are a task's events after afterID, oldest first.
func (s *Service) Events(ctx context.Context, taskID, afterID int64) ([]Event, error) {
	return s.store.ListEvents(ctx, taskID, afterID)
}

// EventData is an event's details as JSON, its long texts cut.
func EventData(v map[string]any) json.RawMessage {
	for k, x := range v {
		if s, ok := x.(string); ok && len(s) > maxEventText {
			v[k] = strings.ToValidUTF8(s[:maxEventText], "") + "…"
		}
	}
	b, _ := json.Marshal(v)
	return b
}

func (s *Service) messageEvent(ctx context.Context, m Message) error {
	data := map[string]any{"message_id": m.ID, "text": m.Text}
	if m.Kind != KindPlain {
		data["kind"] = m.Kind
	}
	if m.QuestionID != nil {
		data["question_id"] = *m.QuestionID
	}
	if m.AttachmentID != nil {
		data["attachment_id"] = *m.AttachmentID
	}
	return s.Record(ctx, Event{TaskID: m.TaskID, At: m.CreatedAt, Kind: EventMessage, Actor: m.Author.Name, ActorKind: m.Author.Kind,
		Target: m.To, Summary: title(m.Text), Data: EventData(data)})
}
