package runs

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"strings"

	"github.com/bitbyone/uniflow/internal/protocol"
	"github.com/bitbyone/uniflow/internal/server/core"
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
	text, deferred, err := s.tool(ctx, r, c)
	switch {
	case err != nil:
		return &protocol.ToolResult{CallID: c.CallID, Error: err.Error()}, nil
	case deferred:
		return nil, nil
	}
	if c.Tool != protocol.ToolReadMessages && c.Tool != protocol.ToolFinish {
		text += s.unreadNotice(ctx, r)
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

// unreadNotice tells an agent within its turn that the person wrote: the
// message delivered to the session waits for the turn to end, and an
// agent may finish before that.
func (s *Service) unreadNotice(ctx context.Context, r Run) string {
	unread, err := s.unread(ctx, r)
	if err != nil || len(unread) == 0 {
		return ""
	}
	return fmt.Sprintf("\n\nThe person wrote %d new message(s); call read_messages.", len(unread))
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
		return "Status updated.", false, s.Tasks.SetStatus(ctx, r.TaskID, a.Text)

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

	case protocol.ToolFinish:
		var a protocol.FinishArgs
		if err := decode(c.Args, &a); err != nil {
			return "", false, err
		}
		err := s.commit(ctx, func(ctx context.Context) error {
			// The person may have changed the work while the agent did it.
			unread, err := s.unread(ctx, r)
			if err != nil {
				return err
			}
			if len(unread) > 0 {
				return fmt.Errorf("the person wrote %d message(s) you have not read: call read_messages, and finish only if the work is still done", len(unread))
			}
			if err := s.Tasks.Finish(ctx, r.TaskID, from, a.Summary); err != nil {
				return err
			}
			return s.end(ctx, r, StateFinished, a.Summary, "finished")
		})
		return "Done. Your session ends now.", false, err
	}
	return "", false, fmt.Errorf("unknown tool %q", c.Tool)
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
	return tasks.Author{Kind: tasks.AuthorAgent, Name: p.Name, DisplayName: p.DisplayName, Icon: p.Icon}, nil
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
		s = s[:200] + "…"
	}
	return s
}
