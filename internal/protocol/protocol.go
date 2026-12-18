// Package protocol is the wire contract between uniflow-server and
// uniflow-worker. Fields are only ever added; a breaking change bumps
// Version.
package protocol

import (
	"encoding/json"
	"fmt"
)

// Version of the protocol a binary speaks, sent in Hello.
const Version = 1

// Envelope is one WebSocket frame.
type Envelope struct {
	Type    string          `json:"type"`
	Payload json.RawMessage `json:"payload"`
}

// Message types, worker → server.
const (
	TypeHello       = "hello"
	TypeHeartbeat   = "heartbeat"
	TypeRunStarted  = "run_started"
	TypeRunLog      = "run_log"
	TypeToolCall    = "tool_call"
	TypeRunFinished = "run_finished"
)

// Message types, server → worker.
const (
	TypeWelcome        = "welcome"
	TypeStartRun       = "start_run"
	TypeStopRun        = "stop_run"
	TypeToolResult     = "tool_result"
	TypeDeliverMessage = "deliver_message"
)

// Encode wraps a payload in an envelope.
func Encode(typ string, payload any) ([]byte, error) {
	raw, err := json.Marshal(payload)
	if err != nil {
		return nil, fmt.Errorf("encode %s: %w", typ, err)
	}
	return json.Marshal(Envelope{Type: typ, Payload: raw})
}

type Hello struct {
	ProtocolVersion int      `json:"protocol_version"`
	WorkerID        string   `json:"worker_id"`
	Hostname        string   `json:"hostname"`
	Version         string   `json:"version"`
	Runner          string   `json:"runner"`
	Envs            []string `json:"envs"`
	Agents          []string `json:"agents"`
	Slots           int      `json:"slots"`
	SSHHost         string   `json:"ssh_host"`
	// Runs the worker still has from before it reconnected.
	RunningRuns []int64 `json:"running_runs"`
}

type Welcome struct {
	WorkerID string `json:"worker_id"`
}

type Metrics struct {
	CPUPercent     float64 `json:"cpu_percent"`
	MemUsedBytes   uint64  `json:"mem_used_bytes"`
	MemTotalBytes  uint64  `json:"mem_total_bytes"`
	DiskUsedBytes  uint64  `json:"disk_used_bytes"`
	DiskTotalBytes uint64  `json:"disk_total_bytes"`
}

type Heartbeat struct {
	Metrics     Metrics `json:"metrics"`
	RunningRuns []int64 `json:"running_runs"`
}

// RunSpec is everything a worker needs to run one agent on one task.
type RunSpec struct {
	RunID    int64  `json:"run_id"`
	TaskID   int64  `json:"task_id"`
	Persona  string `json:"persona"`
	Agent    string `json:"agent"`
	Model    string `json:"model"`
	Effort   string `json:"effort"`
	Env      string `json:"env"`
	Repos    []Repo `json:"repos"`
	Prompt   string `json:"prompt"`
	JobToken string `json:"job_token"`
}

// Repo is a repository a run holds, as unibox takes it.
type Repo struct {
	URL    string `json:"url"`
	Branch Branch `json:"branch"`
}

// Branch says which branch a repository is worked on.
type Branch struct {
	Name   string `json:"name"`
	Create bool   `json:"create"`
	From   string `json:"from"`
}

type StartRun struct {
	Run RunSpec `json:"run"`
}

type StopRun struct {
	RunID  int64  `json:"run_id"`
	Reason string `json:"reason"`
}

// DeliverMessage tells the worker that a run has unread messages; the agent
// fetches them with read_messages.
type DeliverMessage struct {
	RunID  int64  `json:"run_id"`
	Unread int    `json:"unread"`
	From   string `json:"from"`
}

type RunStarted struct {
	RunID         int64  `json:"run_id"`
	AttachCommand string `json:"attach_command"`
}

type RunLog struct {
	RunID int64    `json:"run_id"`
	Lines []string `json:"lines"`
}

// Outcomes of a run.
const (
	OutcomeDone      = "done"
	OutcomeFailed    = "failed"
	OutcomeStopped   = "stopped"
	OutcomeAbandoned = "abandoned"
)

type RunFinished struct {
	RunID   int64  `json:"run_id"`
	Outcome string `json:"outcome"`
	Summary string `json:"summary"`
	Error   string `json:"error"`
}

type ToolCall struct {
	CallID string          `json:"call_id"`
	RunID  int64           `json:"run_id"`
	Tool   string          `json:"tool"`
	Args   json.RawMessage `json:"args"`
}

type ToolResult struct {
	CallID string `json:"call_id"`
	Text   string `json:"text"`
	Error  string `json:"error"`
}
