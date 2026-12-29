package runner

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/bitbyone/uniflow/internal/protocol"
	"github.com/bitbyone/uniflow/internal/worker/acp"
)

// Demo is a scripted agent: it talks to the worker's MCP endpoint like a
// real one would, so that the whole loop runs without unibox or an LLM.
type Demo struct {
	MCPURL string
	// Step is how long each pretend piece of work takes.
	Step time.Duration
}

func (d *Demo) Name() string { return "demo" }

func (d *Demo) Start(ctx context.Context, spec protocol.RunSpec, _ string) (Session, error) {
	ctx, cancel := context.WithCancel(context.WithoutCancel(ctx))
	s := &demoSession{spec: spec, step: d.Step, cancel: cancel,
		done: make(chan struct{}), logs: make(chan string, 64), notified: make(chan struct{}, 1)}
	client := mcp.NewClient(&mcp.Implementation{Name: "uniflow-demo-agent", Version: "0"}, nil)
	cs, err := client.Connect(ctx, &mcp.StreamableClientTransport{Endpoint: d.MCPURL}, nil)
	if err != nil {
		cancel()
		return nil, fmt.Errorf("demo agent: connect to %s: %w", d.MCPURL, err)
	}
	s.mcp, s.url = cs, d.MCPURL
	go func() {
		defer cs.Close()
		err := s.script(ctx)
		if ctx.Err() != nil {
			err = nil // stopped
		}
		s.err = err
		close(s.done)
	}()
	return s, nil
}

type demoSession struct {
	spec     protocol.RunSpec
	step     time.Duration
	mcp      *mcp.ClientSession
	url      string
	cancel   context.CancelFunc
	done     chan struct{}
	err      error
	logs     chan string
	notified chan struct{}
	stopOnce sync.Once
}

func (s *demoSession) AttachCommand() string        { return "" }
func (s *demoSession) Usage() <-chan protocol.Usage { return nil }
func (s *demoSession) Steps() <-chan string         { return nil }
func (s *demoSession) Done() <-chan struct{}        { return s.done }
func (s *demoSession) Err() error                   { return s.err }
func (s *demoSession) Logs() <-chan string          { return s.logs }

func (s *demoSession) Notify(_ context.Context, text string) error {
	s.log("notified: " + text)
	select {
	case s.notified <- struct{}{}:
	default:
	}
	return nil
}

func (s *demoSession) Stop(context.Context) error {
	s.stopOnce.Do(s.cancel)
	return nil
}

func (s *demoSession) log(line string) {
	select {
	case s.logs <- line:
	default:
	}
}

// script is what the demo agent does: look, draw, ask, work while
// listening, finish.
func (s *demoSession) script(ctx context.Context) error {
	s.log("demo agent starting in thread " + fmt.Sprint(s.spec.ThreadID))
	if _, err := s.call(ctx, protocol.ToolUpdateStatus, map[string]any{"text": "Reading what is asked"}); err != nil {
		return err
	}
	plan := "flowchart LR\n  A[Read what is asked] --> B[Ask the person] --> C[Work] --> D[Finish]"
	if _, err := s.call(ctx, protocol.ToolRenderDiagram, map[string]any{"mermaid": plan, "title": "How the demo agent works"}); err != nil {
		return err
	}
	answer, err := s.call(ctx, protocol.ToolAskHuman, map[string]any{
		"question": "I am the demo agent. Shall I go ahead?", "options": []string{"Go ahead", "Take it slow"},
	})
	if err != nil {
		return err
	}
	for _, m := range MCPServers(s.url, s.spec)[1:] {
		if err := s.look(ctx, m); err != nil {
			return err
		}
	}
	var notes []string
	for i := 1; i <= 3; i++ {
		if _, err := s.call(ctx, protocol.ToolUpdateStatus, map[string]any{"text": fmt.Sprintf("Working, step %d of 3", i)}); err != nil {
			return err
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(s.step):
		case <-s.notified:
			msgs, err := s.call(ctx, protocol.ToolReadMessages, map[string]any{})
			if err != nil {
				return err
			}
			notes = append(notes, msgs)
		}
	}
	summary := "The demo agent is done. " + answer
	if len(notes) > 0 {
		summary += "\nIt also read:\n" + strings.Join(notes, "\n")
	}
	_, err = s.call(ctx, protocol.ToolFinish, map[string]any{"summary": summary})
	return err
}

// look calls the first tool of an MCP server that only reads.
func (s *demoSession) look(ctx context.Context, m acp.MCPServer) error {
	client := mcp.NewClient(&mcp.Implementation{Name: "uniflow-demo-agent", Version: "0"}, nil)
	cs, err := client.Connect(ctx, &mcp.StreamableClientTransport{Endpoint: m.URL, HTTPClient: &http.Client{Transport: withHeaders(m.Headers)}}, nil)
	if err != nil {
		return fmt.Errorf("connect to %s: %w", m.Name, err)
	}
	defer cs.Close()
	for t, err := range cs.Tools(ctx, nil) {
		if err != nil {
			return fmt.Errorf("tools of %s: %w", m.Name, err)
		}
		s.log(m.Name + " has " + t.Name)
		if t.Annotations == nil || !t.Annotations.ReadOnlyHint {
			continue
		}
		if _, err := cs.CallTool(ctx, &mcp.CallToolParams{Name: t.Name, Arguments: map[string]any{}}); err != nil {
			return fmt.Errorf("%s of %s: %w", t.Name, m.Name, err)
		}
		break
	}
	return nil
}

type withHeaders []acp.HTTPHeader

func (hs withHeaders) RoundTrip(r *http.Request) (*http.Response, error) {
	r = r.Clone(r.Context())
	for _, h := range hs {
		r.Header.Set(h.Name, h.Value)
	}
	return http.DefaultTransport.RoundTrip(r)
}

func (s *demoSession) call(ctx context.Context, tool string, args map[string]any) (string, error) {
	args["job_token"] = s.spec.JobToken
	s.log("→ " + tool)
	res, err := s.mcp.CallTool(ctx, &mcp.CallToolParams{Name: tool, Arguments: args})
	if err != nil {
		return "", fmt.Errorf("%s: %w", tool, err)
	}
	var text strings.Builder
	for _, c := range res.Content {
		if t, ok := c.(*mcp.TextContent); ok {
			text.WriteString(t.Text)
		}
	}
	if res.IsError {
		return "", fmt.Errorf("%s: %s", tool, text.String())
	}
	s.log("← " + text.String())
	return text.String(), nil
}
