package runs

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/bitbyone/uniflow/internal/protocol"
	"github.com/bitbyone/uniflow/internal/server/core"
	"github.com/bitbyone/uniflow/internal/server/core/config"
	"github.com/bitbyone/uniflow/internal/server/core/tasks"
)

// ToolCall serves an agent's tool call. A nil result with no error means
// the answer comes later (ask_human) through the gateway.
func (s *Service) ToolCall(ctx context.Context, workerID string, c protocol.ToolCall) (*protocol.ToolResult, error) {
	r, err := s.Store.GetRun(ctx, c.RunID)
	if err != nil {
		return nil, err
	}
	if r.WorkerID != workerID || !r.State.OnWorker() {
		return nil, fmt.Errorf("run %d is not active on worker %s: %w", r.ID, workerID, core.ErrConflict)
	}
	_ = s.Store.AppendLogs(ctx, r.ID, []string{"[tool] " + c.Tool + " " + brief(c.Args)})
	s.Pub.Publish(core.LiveEvent{Kind: core.LiveRunLog, TaskID: r.TaskID, ID: r.ID})
	began := s.now()
	text, deferred, err := s.tool(ctx, r, c)
	if err == nil && !deferred && c.Tool != protocol.ToolReadMessages && c.Tool != protocol.ToolFinish {
		text += s.unreadNotice(ctx, r)
	}
	s.recordTool(ctx, r, c, began, text, deferred, err)
	switch {
	case err != nil:
		return &protocol.ToolResult{CallID: c.CallID, Error: err.Error()}, nil
	case deferred:
		return nil, nil
	}
	return &protocol.ToolResult{CallID: c.CallID, Text: text}, nil
}

// options are the answers an agent suggests, its plain options and its
// choices with their detail, without blank ones.
func options(a protocol.AskHumanArgs) []tasks.Option {
	var os []tasks.Option
	for _, l := range a.Options {
		os = append(os, tasks.Option{Label: l})
	}
	for _, c := range a.Choices {
		os = append(os, tasks.Option{Label: c.Label, Detail: strings.TrimSpace(c.Detail)})
	}
	return slices.DeleteFunc(os, func(o tasks.Option) bool {
		return strings.TrimSpace(o.Label) == ""
	})
}

// recordTool keeps a tool call as an event of the task: its arguments, but
// the job token, what came back, and how long it took.
func (s *Service) recordTool(ctx context.Context, r Run, c protocol.ToolCall, began time.Time, text string, deferred bool, err error) {
	args := map[string]any{}
	_ = json.Unmarshal(c.Args, &args)
	delete(args, "job_token")
	target, _ := args["to"].(string)
	data := map[string]any{"tool": c.Tool, "args": args, "ms": s.now().Sub(began).Milliseconds(), "call_id": c.CallID}
	switch {
	case err != nil:
		data["error"] = err.Error()
	case deferred:
		data["waits"] = true
	default:
		data["result"] = text
	}
	e := tasks.Event{TaskID: r.TaskID, RunID: r.ID, At: began, Kind: tasks.EventTool, Actor: r.Persona, ActorKind: tasks.AuthorAgent,
		Target: strings.ToLower(target), Summary: c.Tool + " " + brief(c.Args), Data: tasks.EventData(data)}
	if rerr := s.Tasks.Record(ctx, e); rerr != nil {
		s.Log.Warn("record tool call", "run", r.ID, "tool", c.Tool, "err", rerr)
	}
}

// unreadNotice tells an agent within its turn that the person wrote: the
// message delivered to the session waits for the turn to end, and an
// agent may finish before that.
func (s *Service) unreadNotice(ctx context.Context, r Run) string {
	unread, err := s.unread(ctx, r)
	if err != nil || len(unread) == 0 {
		return ""
	}
	text, err := s.Config.Say(ctx, config.TextWaiting, map[string]any{"Unread": len(unread)})
	if err != nil {
		s.Log.Warn("tell of unread messages", "run", r.ID, "err", err)
		return ""
	}
	return "\n\n" + text
}

func (s *Service) tool(ctx context.Context, r Run, c protocol.ToolCall) (text string, deferred bool, err error) {
	from, err := s.author(ctx, r)
	if err != nil {
		return "", false, err
	}
	switch c.Tool {
	case protocol.ToolUpdateStatus:
		var a protocol.UpdateStatusArgs
		if err := decode(c.Args, &a); err != nil {
			return "", false, err
		}
		text := strings.TrimSpace(a.Text)
		if tm, err := s.team(ctx, r.TaskID); err != nil {
			return "", false, err
		} else if r.Persona != tm.lead && text != "" {
			text = from.DisplayName + ": " + text
		}
		return "Status updated.", false, s.Tasks.SetStatus(ctx, r.TaskID, text)

	case protocol.ToolAskHuman:
		var a protocol.AskHumanArgs
		if err := decode(c.Args, &a); err != nil {
			return "", false, err
		}
		if strings.TrimSpace(a.Question) == "" {
			return "", false, fmt.Errorf("ask_human needs a question")
		}
		_, err := s.Tasks.Ask(ctx, r.TaskID, r.ID, c.CallID, from, a.Question, options(a))
		return "", err == nil, err

	case protocol.ToolReadMessages:
		return s.readMessages(ctx, r)

	case protocol.ToolRenderDiagram:
		var a protocol.RenderDiagramArgs
		if err := decode(c.Args, &a); err != nil {
			return "", false, err
		}
		return s.diagram(ctx, r, from, a)

	case protocol.ToolDelegate:
		var a protocol.DelegateArgs
		if err := decode(c.Args, &a); err != nil {
			return "", false, err
		}
		text, err := s.delegate(ctx, r, from, a)
		return text, false, err

	case protocol.ToolSendMessage:
		var a protocol.SendMessageArgs
		if err := decode(c.Args, &a); err != nil {
			return "", false, err
		}
		text, err := s.sendMessage(ctx, r, from, a)
		return text, false, err

	case protocol.ToolUniflowState, protocol.ToolCheckPlan, protocol.ToolProposePlan,
		protocol.ToolListTasks, protocol.ToolReadTask, protocol.ToolReadKnowledge, protocol.ToolStartTask:
		return s.companyTool(ctx, r, from, c)

	case protocol.ToolFinish:
		var a protocol.FinishArgs
		if err := decode(c.Args, &a); err != nil {
			return "", false, err
		}
		return s.finish(ctx, r, from, a)
	}
	return "", false, fmt.Errorf("unknown tool %q", c.Tool)
}

// finish ends a persona's part: the lead's ends the task once no one else
// is at work, another's hands its summary to the lead.
func (s *Service) finish(ctx context.Context, r Run, from tasks.Author, a protocol.FinishArgs) (string, bool, error) {
	tm, err := s.team(ctx, r.TaskID)
	if err != nil {
		return "", false, err
	}
	if tm.flow != nil && r.Persona == tm.lead {
		text, err := s.finishStep(ctx, r, tm, from, a)
		return text, false, err
	}
	lead := r.Persona == tm.lead
	err = s.commit(ctx, func(ctx context.Context) error {
		// The person, or another persona, may have changed the work while
		// the agent did it.
		unread, err := s.unread(ctx, r)
		if err != nil {
			return err
		}
		if len(unread) > 0 {
			return fmt.Errorf("%d message(s) for you are unread: call read_messages, and finish only if the work is still done", len(unread))
		}
		if !lead {
			if err := s.handBack(ctx, tm, r, from, tasks.KindResult, a.Summary); err != nil {
				return err
			}
			return s.end(ctx, r, StateFinished, a.Summary, "finished")
		}
		if others, err := s.othersAtWork(ctx, r); err != nil {
			return err
		} else if len(others) > 0 {
			return fmt.Errorf("%s still at work: wait for what they hand back, or send_message them to stop and finish", strings.Join(others, ", "))
		}
		if err := s.Tasks.Finish(ctx, r.TaskID, from, a.Summary); err != nil {
			return err
		}
		return s.end(ctx, r, StateFinished, a.Summary, "finished")
	})
	if !lead {
		return "Done: your summary went to " + tm.lead + ". Your session ends now.", false, err
	}
	return "Done. Your session ends now.", false, err
}

func (s *Service) readMessages(ctx context.Context, r Run) (string, bool, error) {
	var text string
	err := s.commit(ctx, func(ctx context.Context) error {
		r, err := s.Store.LockRun(ctx, r.ID)
		if err != nil {
			return err
		}
		all, err := s.Tasks.Messages(ctx, r.TaskID, r.ReadCursor)
		if err != nil || len(all) == 0 {
			text = "No new messages."
			return err
		}
		unread, err := s.unread(ctx, r)
		if err != nil {
			return err
		}
		if len(unread) == 0 {
			text = "No new messages."
		} else {
			text = transcript(unread)
		}
		r.ReadCursor = all[len(all)-1].ID
		return s.update(ctx, r)
	})
	return text, false, err
}

func (s *Service) diagram(ctx context.Context, r Run, from tasks.Author, a protocol.RenderDiagramArgs) (string, bool, error) {
	png, rerr := s.Renderer.RenderMermaid(ctx, a.Mermaid)
	if rerr != nil {
		text := fmt.Sprintf("*%s*\n```\n%s\n```", a.Title, a.Mermaid)
		if _, err := s.Tasks.Say(ctx, r.TaskID, from, text, nil); err != nil {
			return "", false, err
		}
		return "The diagram could not be rendered (" + rerr.Error() + "); its source was posted instead.", false, nil
	}
	att := &tasks.Attachment{Name: a.Title + ".png", MIME: "image/png", Data: png}
	_, err := s.Tasks.Say(ctx, r.TaskID, from, a.Title, att)
	return "Diagram posted.", false, err
}

func (s *Service) author(ctx context.Context, r Run) (tasks.Author, error) {
	p, err := s.Config.Persona(ctx, r.Persona)
	if err != nil {
		return tasks.Author{}, err
	}
	return tasks.Author{Kind: tasks.AuthorAgent, Name: p.Name, DisplayName: p.DisplayName, Icon: p.Icon, Face: p.Face}, nil
}

func decode(raw json.RawMessage, v any) error {
	if err := json.Unmarshal(raw, v); err != nil {
		return fmt.Errorf("arguments: %w", err)
	}
	return nil
}

// brief is a tool call's arguments for the run's log, cut short.
func brief(raw json.RawMessage) string {
	s := string(raw)
	if len(s) > 200 {
		s = strings.ToValidUTF8(s[:200], "") + "…"
	}
	return s
}
