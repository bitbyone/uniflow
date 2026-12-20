package acp

import "encoding/json"

// The protocol's messages, as far as a run uses them.

type InitializeRequest struct {
	ProtocolVersion    int                `json:"protocolVersion"`
	ClientCapabilities ClientCapabilities `json:"clientCapabilities"`
	ClientInfo         *Implementation    `json:"clientInfo,omitempty"`
}

// ClientCapabilities says what the client offers the agent: neither files
// nor terminals, so the agent works in its sandbox itself.
type ClientCapabilities struct {
	FS       FSCapabilities `json:"fs"`
	Terminal bool           `json:"terminal"`
}

type FSCapabilities struct {
	ReadTextFile  bool `json:"readTextFile"`
	WriteTextFile bool `json:"writeTextFile"`
}

type Implementation struct {
	Name    string `json:"name"`
	Version string `json:"version"`
}

type InitializeResponse struct {
	ProtocolVersion   int               `json:"protocolVersion"`
	AgentCapabilities AgentCapabilities `json:"agentCapabilities"`
}

type AgentCapabilities struct {
	LoadSession bool `json:"loadSession"`
}

type NewSessionRequest struct {
	Cwd        string      `json:"cwd"`
	MCPServers []MCPServer `json:"mcpServers"`
}

// MCPServer is an MCP server over HTTP the agent is to use.
type MCPServer struct {
	Type    string       `json:"type"` // http
	Name    string       `json:"name"`
	URL     string       `json:"url"`
	Headers []HTTPHeader `json:"headers"`
}

type HTTPHeader struct {
	Name  string `json:"name"`
	Value string `json:"value"`
}

type NewSessionResponse struct {
	SessionID     string         `json:"sessionId"`
	ConfigOptions []ConfigOption `json:"configOptions"`
}

// ConfigOption is a setting of a session the client may change, such as
// its model, its reasoning effort or its mode.
type ConfigOption struct {
	ID           string        `json:"id"`
	CurrentValue string        `json:"currentValue"`
	Options      []ConfigValue `json:"options"`
}

// ConfigValue is one value an option takes, or a group of them.
type ConfigValue struct {
	Value   string        `json:"value"`
	Name    string        `json:"name"`
	Options []ConfigValue `json:"options"`
}

// The config options that choose a session's model and its reasoning
// effort, as the agents name them.
const ModelOption = "model"

var EffortOptions = []string{"effort", "reasoning_effort", "thought_level"}

// Values are the values an option takes, out of their groups.
func (o ConfigOption) Values() []string {
	var out []string
	var walk func([]ConfigValue)
	walk = func(vs []ConfigValue) {
		for _, v := range vs {
			if v.Value != "" {
				out = append(out, v.Value)
			}
			walk(v.Options)
		}
	}
	walk(o.Options)
	return out
}

// Named are the values an option takes with their names, out of their
// groups.
func (o ConfigOption) Named() []ConfigValue {
	var out []ConfigValue
	var walk func([]ConfigValue)
	walk = func(vs []ConfigValue) {
		for _, v := range vs {
			if v.Value != "" {
				out = append(out, ConfigValue{Value: v.Value, Name: v.Name})
			}
			walk(v.Options)
		}
	}
	walk(o.Options)
	return out
}

type SetConfigOptionRequest struct {
	SessionID string `json:"sessionId"`
	ConfigID  string `json:"configId"`
	Value     string `json:"value"`
}

type PromptRequest struct {
	SessionID string         `json:"sessionId"`
	Prompt    []ContentBlock `json:"prompt"`
}

type ContentBlock struct {
	Type string `json:"type"`
	Text string `json:"text,omitempty"`
}

// Text is a prompt of one text block.
func Text(s string) []ContentBlock { return []ContentBlock{{Type: "text", Text: s}} }

type PromptResponse struct {
	StopReason string `json:"stopReason"`
	// Usage is the turn's tokens, where the agent says them; not yet in
	// ACP's stable schema.
	Usage *Usage `json:"usage"`
}

type Usage struct {
	TotalTokens       int64 `json:"totalTokens"`
	InputTokens       int64 `json:"inputTokens"`
	OutputTokens      int64 `json:"outputTokens"`
	CachedReadTokens  int64 `json:"cachedReadTokens"`
	CachedWriteTokens int64 `json:"cachedWriteTokens"`
	ThoughtTokens     int64 `json:"thoughtTokens"`
}

type CancelNotification struct {
	SessionID string `json:"sessionId"`
}

type SessionNotification struct {
	SessionID string        `json:"sessionId"`
	Update    SessionUpdate `json:"update"`
}

// SessionUpdate is one of the updates of a session; which, its Kind says.
type SessionUpdate struct {
	Kind    string        `json:"sessionUpdate"`
	Content *ContentBlock `json:"-"`
	// A tool call's.
	ToolCallID string `json:"toolCallId"`
	Title      string `json:"title"`
	Status     string `json:"status"`
	// usage_update's: the context used and its size, in tokens, and what
	// the session cost so far.
	Used int64 `json:"used"`
	Size int64 `json:"size"`
	Cost *Cost `json:"cost"`
}

// UnmarshalJSON takes content as a block, which a tool call's update has
// as a list instead.
func (u *SessionUpdate) UnmarshalJSON(b []byte) error {
	type plain SessionUpdate
	var v struct {
		plain
		Content json.RawMessage `json:"content"`
	}
	if err := json.Unmarshal(b, &v); err != nil {
		return err
	}
	*u = SessionUpdate(v.plain)
	var c ContentBlock
	if json.Unmarshal(v.Content, &c) == nil && c.Type != "" {
		u.Content = &c
	}
	return nil
}

type Cost struct {
	Amount   float64 `json:"amount"`
	Currency string  `json:"currency"`
}

// Kinds of session updates.
const (
	UpdateAgentMessage = "agent_message_chunk"
	UpdateToolCall     = "tool_call"
	UpdateToolCallDone = "tool_call_update"
	UpdateUsage        = "usage_update"
)

type PermissionRequest struct {
	SessionID string             `json:"sessionId"`
	Options   []PermissionOption `json:"options"`
}

type PermissionOption struct {
	OptionID string `json:"optionId"`
	Name     string `json:"name"`
	Kind     string `json:"kind"` // allow_once, allow_always, reject_once, reject_always
}

type PermissionOutcome struct {
	Outcome  string `json:"outcome"` // selected or cancelled
	OptionID string `json:"optionId,omitempty"`
}

// Allow picks the option that allows, for good where there is one.
func (r PermissionRequest) Allow() PermissionOutcome {
	pick := ""
	for _, kind := range []string{"allow_always", "allow_once"} {
		for _, o := range r.Options {
			if o.Kind == kind && pick == "" {
				pick = o.OptionID
			}
		}
	}
	if pick == "" {
		return PermissionOutcome{Outcome: "cancelled"}
	}
	return PermissionOutcome{Outcome: "selected", OptionID: pick}
}
