package runs

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/bitbyone/uniflow/internal/server/core"
	"github.com/bitbyone/uniflow/internal/server/core/mcps"
	"github.com/bitbyone/uniflow/internal/server/core/threads"
)

// MCPTools are the tools a run on a worker may use of an MCP server it was
// given.
func (s *Service) MCPTools(ctx context.Context, workerID string, runID int64, server string) ([]mcps.Tool, error) {
	if _, err := s.active(ctx, workerID, runID); err != nil {
		return nil, err
	}
	return s.MCPs.RunTools(ctx, runID, server)
}

// MCPCall calls a tool of an MCP server for a run on a worker, and keeps
// the call as an event of the thread.
func (s *Service) MCPCall(ctx context.Context, workerID string, runID int64, server, tool string, args json.RawMessage) (mcps.Result, error) {
	r, err := s.active(ctx, workerID, runID)
	if err != nil {
		return mcps.Result{}, err
	}
	name := server + "/" + tool
	if r.Token != "" && bytes.Contains(args, []byte(r.Token)) {
		return mcps.Result{}, errors.New("your job token is for uniflow's tools only: call this one without it")
	}
	_ = s.Store.AppendLogs(ctx, r.ID, []string{"[tool] " + name + " " + brief(args)})
	s.Pub.Publish(core.LiveEvent{Kind: core.LiveRunLog, ThreadID: r.ThreadID, ID: r.ID})
	began := s.now()
	res, err := s.MCPs.Call(ctx, runID, server, tool, args)
	// The call was made: it is kept even if the agent no longer waits.
	s.recordMCP(context.WithoutCancel(ctx), r, name, args, began, res, err)
	return res, err
}

func (s *Service) recordMCP(ctx context.Context, r Run, name string, raw json.RawMessage, began time.Time, res mcps.Result, err error) {
	args := map[string]any{}
	_ = json.Unmarshal(raw, &args)
	data := map[string]any{"tool": name, "args": args, "ms": s.now().Sub(began).Milliseconds()}
	switch {
	case err != nil:
		data["error"] = err.Error()
	case res.Failed:
		data["error"] = res.Text
	default:
		data["result"] = res.Text
	}
	e := threads.Event{ThreadID: r.ThreadID, RunID: r.ID, At: began, Kind: threads.EventTool, Actor: r.Persona, ActorKind: threads.AuthorAgent,
		Summary: name + " " + brief(raw), Data: threads.EventData(data)}
	if rerr := s.Threads.Record(ctx, e); rerr != nil {
		s.Log.Warn("record tool call", "run", r.ID, "tool", name, "err", rerr)
	}
}

// active is a run that is on a worker now.
func (s *Service) active(ctx context.Context, workerID string, runID int64) (Run, error) {
	r, err := s.Store.GetRun(ctx, runID)
	if err == nil && (r.WorkerID != workerID || !r.State.OnWorker()) {
		err = fmt.Errorf("run %d is not active on worker %s: %w", runID, workerID, core.ErrConflict)
	}
	return r, err
}
