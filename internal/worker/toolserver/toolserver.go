// Package toolserver serves the uniflow tools to agents over MCP
// (streamable HTTP). It accepts a job token only while its run is on this
// worker, and forwards calls by run id, never with the token.
package toolserver

import (
	"context"
	"encoding/json"
	"net/http"
	"sync"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/bitbyone/uniflow/internal/protocol"
)

// Forwarder takes a tool call to the server and returns its answer.
type Forwarder interface {
	Call(ctx context.Context, runID int64, tool string, args json.RawMessage) (string, error)
}

type Server struct {
	fwd Forwarder
	mcp *mcp.Server

	mu     sync.Mutex
	tokens map[string]int64
}

func New(fwd Forwarder, version string) *Server {
	s := &Server{fwd: fwd, tokens: map[string]int64{}}
	s.mcp = mcp.NewServer(&mcp.Implementation{Name: "uniflow", Version: version}, nil)
	add(s, protocol.ToolUpdateStatus, "Replace the one-line status the person sees for this task. Use it often for progress.",
		func(a protocol.UpdateStatusArgs) string { return a.JobToken })
	add(s, protocol.ToolAskHuman, "Ask the person a question and wait for the answer. Offer options when there are clear choices, or choices with a detail each when the person has to weigh them.",
		func(a protocol.AskHumanArgs) string { return a.JobToken })
	add(s, protocol.ToolReadMessages, "Read the person's new messages in the task's thread. Call it whenever you are told there are new messages.",
		func(a protocol.ReadMessagesArgs) string { return a.JobToken })
	add(s, protocol.ToolRenderDiagram, "Render a Mermaid diagram and post it to the task's thread.",
		func(a protocol.RenderDiagramArgs) string { return a.JobToken })
	add(s, protocol.ToolFinish, "Say your work is done, with a short summary and links. Ends your session. The lead's ends the task; another persona's summary goes to the lead.",
		func(a protocol.FinishArgs) string { return a.JobToken })
	add(s, protocol.ToolDelegate, "Lead only: hand work to a persona of your team, who starts on it in this task, or give one at work more to do. Their result comes back to you as a message.",
		func(a protocol.DelegateArgs) string { return a.JobToken })
	add(s, protocol.ToolSendMessage, "Write to another persona working on this task, or to the lead. They read it with read_messages.",
		func(a protocol.SendMessageArgs) string { return a.JobToken })
	add(s, protocol.ToolUniflowState, "Control project only: uniflow's configuration as it is, as a plan, and the personas, envs and flows there are to plan with.",
		func(a protocol.StateArgs) string { return a.JobToken })
	add(s, protocol.ToolCheckPlan, "Control project only: check a uniflow.plan/v1 against uniflow as it is, doing nothing; says what each step would change and what does not hold.",
		func(a protocol.PlanArgs) string { return a.JobToken })
	add(s, protocol.ToolProposePlan, "Control project only: put a plan that holds to the person, who applies it or not; waits for their answer, and says what applying it did.",
		func(a protocol.PlanArgs) string { return a.JobToken })
	return s
}

// Allow accepts token for a run until Revoke.
func (s *Server) Allow(token string, runID int64) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.tokens[token] = runID
}

func (s *Server) Revoke(token string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.tokens, token)
}

// Run is the run token was allowed for.
func (s *Server) Run(token string) (int64, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	id, ok := s.tokens[token]
	return id, ok && token != ""
}

// Handler is the MCP endpoint. Sandboxes reach it by another host name
// than localhost, so the localhost check is off; the job token guards it.
func (s *Server) Handler() http.Handler {
	return mcp.NewStreamableHTTPHandler(func(*http.Request) *mcp.Server { return s.mcp },
		&mcp.StreamableHTTPOptions{DisableLocalhostProtection: true})
}

func add[In any](s *Server, name, desc string, token func(In) string) {
	mcp.AddTool(s.mcp, &mcp.Tool{Name: name, Description: desc},
		func(ctx context.Context, _ *mcp.CallToolRequest, in In) (*mcp.CallToolResult, any, error) {
			runID, ok := s.Run(token(in))
			if !ok {
				return failed("unknown or expired job_token; use the one from your instructions"), nil, nil
			}
			args, err := withoutToken(in)
			if err != nil {
				return nil, nil, err
			}
			text, err := s.fwd.Call(ctx, runID, name, args)
			if err != nil {
				return failed(err.Error()), nil, nil
			}
			return &mcp.CallToolResult{Content: []mcp.Content{&mcp.TextContent{Text: text}}}, nil, nil
		})
}

func failed(msg string) *mcp.CallToolResult {
	return &mcp.CallToolResult{IsError: true, Content: []mcp.Content{&mcp.TextContent{Text: msg}}}
}

func withoutToken(v any) (json.RawMessage, error) {
	b, err := json.Marshal(v)
	if err != nil {
		return nil, err
	}
	var m map[string]json.RawMessage
	if err := json.Unmarshal(b, &m); err != nil {
		return nil, err
	}
	delete(m, "job_token")
	return json.Marshal(m)
}
