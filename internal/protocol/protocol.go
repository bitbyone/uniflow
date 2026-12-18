// Package protocol is the wire contract between uniflow (the control plane) and
// uniworker. Fields are only ever added; a breaking change bumps
// Version.
package protocol

import (
	"encoding/json"
	"fmt"
)

// Version of the protocol a binary speaks, sent in Hello.
const Version = 2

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
}

type Welcome struct {
	WorkerID string `json:"worker_id"`
	// Approved is false while the worker waits for the person; it gets no
	// settings and no runs until then.
	Approved bool `json:"approved"`
}

// WorkerSettings is how a worker runs agents, as set in the web UI.
type WorkerSettings struct {
	Runner           string   `json:"runner" yaml:"runner"` // unibox or demo
	Slots            int      `json:"slots" yaml:"slots"`
	Envs             []string `json:"envs" yaml:"envs"`
	Agents           []string `json:"agents" yaml:"agents"`
	SSHHost          string   `json:"ssh_host" yaml:"ssh_host"`
	MCPListen        string   `json:"mcp_listen" yaml:"mcp_listen"`
	MCPPublicURL     string   `json:"mcp_public_url" yaml:"mcp_public_url"`
	HeartbeatSeconds int      `json:"heartbeat_seconds" yaml:"heartbeat_seconds"`
	DemoStepMillis   int      `json:"demo_step_millis" yaml:"demo_step_millis"`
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
}

// RunSpec is everything a worker needs to run one agent on one task.
type RunSpec struct {
	RunID   int64  `json:"run_id"`
	TaskID  int64  `json:"task_id"`
	Persona string `json:"persona"`
	Agent   string `json:"agent"`
	Model   string `json:"model"`
	Effort  string `json:"effort"`
	Env     string `json:"env"`
	// EnvSource says where the env comes from, for a worker whose unibox
	// does not know it yet; nil for an env set up by hand.
	EnvSource *EnvSource `json:"env_source,omitempty"`
	Repos     []Repo     `json:"repos"`
	Prompt    string     `json:"prompt"`
	JobToken  string     `json:"job_token"`
}

// EnvSource is an sbxenv file of an env repository.
type EnvSource struct {
	Repo string `json:"repo"` // git URL
	File string `json:"file"` // path in the repository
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
