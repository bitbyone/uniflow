// Package protocol is the wire contract between uniflow (the control plane) and
// uniworker. Fields are only ever added; a breaking change bumps
// Version.
package protocol

import (
	"encoding/json"
	"fmt"
	"slices"
	"time"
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
	TypeRunStep     = "run_step"
	TypeRunLog      = "run_log"
	TypeRunUsage    = "run_usage"
	TypeToolCall    = "tool_call"
	TypeRunFinished = "run_finished"
	TypeTokenKept   = "token_kept"
	TypeSignInOut   = "sign_in_output"
	TypeSignInEnded = "sign_in_ended"
)

// Message types, server → worker.
const (
	TypeWelcome        = "welcome"
	TypeConfigure      = "configure"
	TypeStartRun       = "start_run"
	TypeStopRun        = "stop_run"
	TypeToolResult     = "tool_result"
	TypeDeliverMessage = "deliver_message"
	TypeKeepToken      = "keep_token"
	TypeDropToken      = "drop_token"
	TypeCheckSignIns   = "check_sign_ins"
	TypeStartSignIn    = "start_sign_in"
	TypeSignInInput    = "sign_in_input"
	TypeStopSignIn     = "stop_sign_in"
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
	// RunFilesPath is a tar of the files a run given to the worker has.
	RunFilesPath = "/api/runs/{id}/files"
	// RunAttachmentPath is a file of the thread of a run given to the
	// worker.
	RunAttachmentPath = "/api/runs/{id}/attachments/{attachment}"
	// RunMCPPath is an MCP server a run given to the worker has.
	RunMCPPath = "/api/runs/{id}/mcp/{server}"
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
	// Tokens are the versions of the tokens the control plane gave the
	// machine that it keeps, by Token.Key.
	Tokens map[string]string `json:"tokens"`
}

// Env is a unibox env of a worker's machine.
type Env struct {
	Name string `json:"name"`
	// Kit is uniflow's kit as the env's files name it, "" when they do
	// not: its agents cannot reach uniflow's tools then.
	Kit string `json:"kit"`
	// Agents its sandboxes have; empty until unibox has made one.
	Agents []string `json:"agents"`
	// Sandbox is the env's sandbox, "" until unibox has made one, and
	// Running whether it runs now.
	Sandbox string `json:"sandbox"`
	Running bool   `json:"running"`
	// Secrets are the tokens its sandboxes need, as unibox says.
	Secrets []Secret `json:"secrets"`
	// SignIns say whether each of its agents is signed in.
	SignIns []SignIn `json:"sign_ins"`
	// Offers are what each of its agents lets a run choose.
	Offers []AgentOffers `json:"offers,omitempty"`
}

// AgentOffers are the models and efforts an agent of an env's sandbox
// offers a session, as it says over ACP, and which it takes when none is
// chosen. Error says why the agent could not be asked.
type AgentOffers struct {
	Agent   string    `json:"agent"`
	Model   string    `json:"model,omitempty"`
	Models  []Offer   `json:"models,omitempty"`
	Effort  string    `json:"effort,omitempty"`
	Efforts []Offer   `json:"efforts,omitempty"`
	Error   string    `json:"error,omitempty"`
	AskedAt time.Time `json:"asked_at,omitzero"`
}

// Offer is a value an agent offers, with its name for people.
type Offer struct {
	Value string `json:"value"`
	Name  string `json:"name,omitempty"`
}

// Secret is a token an env's sandboxes need, and whether the machine
// keeps it: never its value.
type Secret struct {
	Service  string `json:"service"`
	Stored   bool   `json:"stored"`
	Optional bool   `json:"optional"`
	// Scope is whose it is, as unibox says: "global", "env <name>".
	Scope string `json:"scope"`
	// Hint says what token it takes, Page where one is made.
	Hint string `json:"hint"`
	Page string `json:"page"`
}

// SignIn is whether an agent of an env's sandbox is signed in to its
// provider.
type SignIn struct {
	Agent string `json:"agent"`
	State string `json:"state"`
	// Token is the service whose token signs the agent in, for an agent
	// that takes a token rather than a sign-in.
	Token     string    `json:"token,omitempty"`
	CheckedAt time.Time `json:"checked_at,omitzero"`
}

// Sign-in states.
const (
	SignedIn  = "signed_in"
	SignedOut = "signed_out"
	// SignInUnknown until the sandbox is looked at: that starts it.
	SignInUnknown = "unknown"
)

// Token is a token the control plane keeps for the machines: a service's,
// for one env's sandboxes, or every env's when Env is "".
type Token struct {
	Service string `json:"service"`
	Env     string `json:"env"`
}

// Key names a token among a machine's.
func (t Token) Key() string {
	if t.Env == "" {
		return t.Service + "@*"
	}
	return t.Service + "@" + t.Env
}

// KeepToken has a worker keep a token in its machine's keychain, through
// unibox. Version tells one value from the next.
type KeepToken struct {
	Token
	Version string `json:"version"`
	Value   string `json:"value"`
}

// DropToken has a worker forget a token the control plane gave it.
type DropToken struct {
	Token
}

// TokenKept says how keeping or dropping a token went: Version is the
// one kept, "" for one dropped.
type TokenKept struct {
	Token
	Version string `json:"version"`
	Error   string `json:"error"`
}

// CheckSignIns has a worker look at whether an env's agents are signed
// in, starting its sandbox.
type CheckSignIns struct {
	Env string `json:"env"`
}

// StartSignIn has a worker run an agent's sign-in in an env's sandbox,
// passing what it prints on and what the person types in.
type StartSignIn struct {
	ID    string `json:"id"`
	Env   string `json:"env"`
	Agent string `json:"agent"`
}

type SignInInput struct {
	ID   string `json:"id"`
	Text string `json:"text"`
}

type StopSignIn struct {
	ID string `json:"id"`
}

// SignInOutput is what a sign-in printed, as it came.
type SignInOutput struct {
	ID   string `json:"id"`
	Text string `json:"text"`
}

type SignInEnded struct {
	ID       string `json:"id"`
	SignedIn bool   `json:"signed_in"`
	Error    string `json:"error"`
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

// RunSpec is everything a worker needs to run one agent in one thread.
type RunSpec struct {
	RunID    int64  `json:"run_id"`
	ThreadID int64  `json:"thread_id"`
	Persona  string `json:"persona"`
	Agent    string `json:"agent"`
	Model    string `json:"model"`
	Effort   string `json:"effort"`
	Env      string `json:"env"`
	Repos    []Repo `json:"repos"`
	Prompt   string `json:"prompt"`
	JobToken string `json:"job_token"`
	// Files says the run has files, its skills and documents, to fetch
	// from RunFilesPath into the directory its agent starts in.
	Files bool `json:"files,omitempty"`
	// MCPServers are the MCP servers the run has besides uniflow's tools,
	// by name, each at RunMCPPath.
	MCPServers []string `json:"mcp_servers,omitempty"`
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
	// Base is the branch a new one starts from, should the worker find
	// that the forge has no Name after all: a run that pushed nothing
	// leaves none.
	Base string `json:"base,omitempty"`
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
	// Text is what the agent is told, its next turn.
	Text string `json:"text"`
}

type RunStarted struct {
	RunID         int64  `json:"run_id"`
	AttachCommand string `json:"attach_command"`
	// Step is how far its start is, "" from a worker that does not tell.
	Step string `json:"step,omitempty"`
}

// RunStep says a run's start came to another step.
type RunStep struct {
	RunID int64  `json:"run_id"`
	Step  string `json:"step"`
}

// Steps of a run's start, in order; StepWork is its end.
const (
	StepSandbox = "sandbox" // its env's sandbox is made or started
	StepCode    = "code"    // its directory is prepared, the repositories cloned
	StepAgent   = "agent"   // its agent runs and opens a session
	StepWork    = "work"    // the agent has its prompt
)

// Steps are the steps of a run's start in their order.
var Steps = []string{StepSandbox, StepCode, StepAgent, StepWork}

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
	Turns int `json:"turns"`
	// ContextStart is the first context the agent reported.
	ContextStart      int64   `json:"context_start,omitempty"`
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
