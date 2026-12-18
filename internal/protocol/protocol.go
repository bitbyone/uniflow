// Package protocol is the wire contract between uniflow (the control plane) and
// uniworker. Fields are only ever added; a breaking change bumps
// Version.
package protocol

import (
	"encoding/json"
	"fmt"
	"slices"
)

// Version of the protocol a binary speaks, sent in Hello.
const Version = 4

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
	TypeRunUsage    = "run_usage"
	TypeToolCall    = "tool_call"
	TypeRunFinished = "run_finished"
)

// Message types, server → worker.
const (
	TypeWelcome        = "welcome"
	TypeConfigure      = "configure"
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

// HTTP paths of the control plane a worker uses.
const (
	RegisterPath = "/api/workers/register"
	ConnectPath  = "/api/workers/connect"
)

// Register announces a worker; it waits for the person's approval. The
// worker then connects with "Bearer <worker id>:<secret>".
type Register struct {
	WorkerID string `json:"worker_id"`
	Hostname string `json:"hostname"`
	Secret   string `json:"secret"`
}

type Hello struct {
	ProtocolVersion int    `json:"protocol_version"`
	WorkerID        string `json:"worker_id"`
	Hostname        string `json:"hostname"`
	Version         string `json:"version"`
	// Runs the worker still has from before it reconnected.
	RunningRuns []int64 `json:"running_runs"`
	Machine     Machine `json:"machine"`
}

type Welcome struct {
	WorkerID string `json:"worker_id"`
	// Approved is false while the worker waits for the person; it gets no
	// settings and no runs until then.
	Approved bool `json:"approved"`
}

// WorkerSettings is how a worker runs agents, as set in the web UI.
type WorkerSettings struct {
	Runner           string `json:"runner" yaml:"runner"` // unibox or demo
	Slots            int    `json:"slots" yaml:"slots"`
	MCPListen        string `json:"mcp_listen" yaml:"mcp_listen"`
	MCPPublicURL     string `json:"mcp_public_url" yaml:"mcp_public_url"`
	HeartbeatSeconds int    `json:"heartbeat_seconds" yaml:"heartbeat_seconds"`
	DemoStepMillis   int    `json:"demo_step_millis" yaml:"demo_step_millis"`
}

// Runners a worker can be set to.
const (
	RunnerUnibox = "unibox"
	RunnerDemo   = "demo"
)

type Configure struct {
	Settings WorkerSettings `json:"settings"`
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
	Machine     Machine `json:"machine"`
}

// Machine is what a worker found on its machine for runs: the tools they
// need and the unibox envs they can run in. The person sets these up on
// the machine; the control plane only reads them.
type Machine struct {
	Unibox   string   `json:"unibox"`   // unibox's version, "" when missing
	Envs     []Env    `json:"envs"`     // every unibox env, with or without the kit
	Problems []string `json:"problems"` // what keeps runs from starting, for the person
}

// Env is a unibox env of a worker's machine.
type Env struct {
	Name string `json:"name"`
	// Kit is uniflow's kit as the env's files name it, "" when they do
	// not: its agents cannot reach uniflow's tools then.
	Kit string `json:"kit"`
	// Agents its sandboxes have; empty until unibox has made one.
	Agents []string `json:"agents"`
}

// Ready reports whether a run can start in env with agent ("" for the
// env's own).
func (m Machine) Ready(env, agent string) bool {
	if m.Unibox == "" {
		return false
	}
	for _, e := range m.Envs {
		if e.Name == env {
			return e.Kit != "" && (agent == "" || len(e.Agents) == 0 || slices.Contains(e.Agents, agent))
		}
	}
	return false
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

// RunUsage is what a run has used so far, as its agent reports it.
type RunUsage struct {
	RunID int64 `json:"run_id"`
	Usage Usage `json:"usage"`
}

// Usage of a run: its context now, and its tokens and cost so far. A
// field the agent does not report is 0.
type Usage struct {
	Turns             int     `json:"turns"`
	ContextUsed       int64   `json:"context_used"`
	ContextSize       int64   `json:"context_size"`
	InputTokens       int64   `json:"input_tokens"`
	OutputTokens      int64   `json:"output_tokens"`
	CachedReadTokens  int64   `json:"cached_read_tokens"`
	CachedWriteTokens int64   `json:"cached_write_tokens"`
	ThoughtTokens     int64   `json:"thought_tokens"`
	Cost              float64 `json:"cost"`
	Currency          string  `json:"currency"`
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
