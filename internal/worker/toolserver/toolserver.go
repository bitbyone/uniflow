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
	// File reads a file where the run's agent works.
	File(ctx context.Context, runID int64, path string) ([]byte, error)
	// Attachment puts a file of the run's thread there, and says where.
	Attachment(ctx context.Context, runID, id int64) (string, error)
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
	add(s, protocol.ToolUpdateStatus, func(a protocol.UpdateStatusArgs) string { return a.JobToken })
	add(s, protocol.ToolAskHuman, func(a protocol.AskHumanArgs) string { return a.JobToken })
	add(s, protocol.ToolReadMessages, func(a protocol.ReadMessagesArgs) string { return a.JobToken })
	add(s, protocol.ToolRenderDiagram, func(a protocol.RenderDiagramArgs) string { return a.JobToken })
	addWith(s, protocol.ToolPostImage, func(a protocol.PostImageArgs) string { return a.JobToken }, s.image)
	addWith(s, protocol.ToolOpenFile, func(a protocol.OpenFileArgs) string { return a.JobToken }, s.attachment)
	add(s, protocol.ToolFinish, func(a protocol.FinishArgs) string { return a.JobToken })
	add(s, protocol.ToolDelegate, func(a protocol.DelegateArgs) string { return a.JobToken })
	add(s, protocol.ToolSendMessage, func(a protocol.SendMessageArgs) string { return a.JobToken })
	add(s, protocol.ToolUniflowState, func(a protocol.StateArgs) string { return a.JobToken })
	add(s, protocol.ToolListThreads, func(a protocol.ListThreadsArgs) string { return a.JobToken })
	add(s, protocol.ToolReadThread, func(a protocol.ReadThreadArgs) string { return a.JobToken })
	add(s, protocol.ToolReadKnowledge, func(a protocol.ReadKnowledgeArgs) string { return a.JobToken })
	add(s, protocol.ToolStartThread, func(a protocol.StartThreadArgs) string { return a.JobToken })
	add(s, protocol.ToolCheckPlan, func(a protocol.PlanArgs) string { return a.JobToken })
	add(s, protocol.ToolProposePlan, func(a protocol.PlanArgs) string { return a.JobToken })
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

// image reads the picture an agent names.
func (s *Server) image(ctx context.Context, runID int64, a protocol.PostImageArgs) (json.RawMessage, error) {
	data, err := s.fwd.File(ctx, runID, a.Path)
	if err != nil {
		return nil, err
	}
	return json.Marshal(protocol.PostedImage{Path: a.Path, Caption: a.Caption, Data: data})
}

// attachment brings the file an agent names to it.
func (s *Server) attachment(ctx context.Context, runID int64, a protocol.OpenFileArgs) (json.RawMessage, error) {
	at, err := s.fwd.Attachment(ctx, runID, a.Attachment)
	if err != nil {
		return nil, err
	}
	return json.Marshal(protocol.OpenedFile{Attachment: a.Attachment, Path: at})
}

func add[In any](s *Server, name string, token func(In) string) {
	addWith(s, name, token, func(_ context.Context, _ int64, in In) (json.RawMessage, error) { return withoutToken(in) })
}

// addWith serves a tool whose arguments become others on their way.
func addWith[In any](s *Server, name string, token func(In) string, forward func(context.Context, int64, In) (json.RawMessage, error)) {
	mcp.AddTool(s.mcp, &mcp.Tool{Name: name, Description: protocol.ToolNamed(name).Description},
		func(ctx context.Context, _ *mcp.CallToolRequest, in In) (*mcp.CallToolResult, any, error) {
			runID, ok := s.Run(token(in))
			if !ok {
				return failed("unknown or expired job_token; use the one from your instructions"), nil, nil
			}
			args, err := forward(ctx, runID, in)
			if err != nil {
				return failed(err.Error()), nil, nil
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
