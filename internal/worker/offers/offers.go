// Package offers asks the agents of a machine's sandboxes what a run may
// choose of them: the models and reasoning efforts each offers a session
// over ACP. Opening a session costs no tokens; nothing is prompted.
package offers

import (
	"context"
	"fmt"
	"os/exec"
	"slices"
	"strings"
	"time"

	"github.com/bitbyone/uniflow/internal/protocol"
	"github.com/bitbyone/uniflow/internal/worker/acp"
)

// Commands start each agent's ACP server in a sandbox, as unibox does for
// a run.
var Commands = map[string][]string{
	"claude":   {"claude-agent-acp"},
	"codex":    {"codex-acp"},
	"copilot":  {"copilot", "--acp", "--stdio"},
	"opencode": {"opencode", "acp"},
	"agy":      {"agy", "acp"},
}

// Timeout is how long an agent may take to open a session.
const Timeout = time.Minute

// Sandboxes runs the agents in sbx's sandboxes.
type Sandboxes struct {
	SBX     string // the sbx binary
	Version string // the worker's, told to the agent
}

// Ask opens a session with an agent in a sandbox and says what it offers.
func (s Sandboxes) Ask(ctx context.Context, sandbox, agent string) (protocol.AgentOffers, error) {
	command, ok := Commands[agent]
	if !ok {
		return protocol.AgentOffers{}, fmt.Errorf("uniflow does not know how %s speaks ACP", agent)
	}
	ctx, cancel := context.WithTimeout(ctx, Timeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, s.SBX, "exec", "-i", sandbox, "--", "sh", "-lc", "cd /tmp && exec "+strings.Join(command, " "))
	in, err := cmd.StdinPipe()
	if err != nil {
		return protocol.AgentOffers{}, err
	}
	out, err := cmd.StdoutPipe()
	if err != nil {
		return protocol.AgentOffers{}, err
	}
	if err := cmd.Start(); err != nil {
		return protocol.AgentOffers{}, fmt.Errorf("start %s in %s: %w", agent, sandbox, err)
	}
	defer func() {
		_ = in.Close()
		_ = cmd.Process.Kill()
		_ = cmd.Wait()
	}()
	conn := acp.Connect(out, in, quiet{})
	if err := conn.Call(ctx, "initialize", acp.InitializeRequest{ProtocolVersion: acp.ProtocolVersion,
		ClientInfo: &acp.Implementation{Name: "uniworker", Version: s.Version}}, nil); err != nil {
		return protocol.AgentOffers{}, fmt.Errorf("%s: initialize: %w", agent, err)
	}
	var ns acp.NewSessionResponse
	if err := conn.Call(ctx, "session/new", acp.NewSessionRequest{Cwd: "/tmp", MCPServers: []acp.MCPServer{}}, &ns); err != nil {
		return protocol.AgentOffers{}, fmt.Errorf("%s: open a session: %w", agent, err)
	}
	return Of(agent, ns.ConfigOptions), nil
}

// Of is what a session's config options offer.
func Of(agent string, options []acp.ConfigOption) protocol.AgentOffers {
	o := protocol.AgentOffers{Agent: agent}
	for _, opt := range options {
		switch {
		case opt.ID == acp.ModelOption && o.Models == nil:
			o.Model, o.Models = opt.CurrentValue, named(opt)
		case slices.Contains(acp.EffortOptions, opt.ID) && o.Efforts == nil:
			o.Effort, o.Efforts = opt.CurrentValue, named(opt)
		}
	}
	return o
}

// named are an option's values but its "default", which choosing none
// gets: the persona's empty value says that.
func named(o acp.ConfigOption) []protocol.Offer {
	out := []protocol.Offer{}
	for _, v := range o.Named() {
		if v.Value == "default" {
			continue
		}
		name := v.Name
		if name == v.Value {
			name = ""
		}
		out = append(out, protocol.Offer{Value: v.Value, Name: name})
	}
	return out
}

// quiet takes nothing an agent says of its own accord while it is only
// asked what it offers.
type quiet struct{}

func (quiet) Update(acp.SessionNotification) {}

func (quiet) Permission(acp.PermissionRequest) acp.PermissionOutcome {
	return acp.PermissionOutcome{Outcome: "cancelled"}
}
