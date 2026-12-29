package runner

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/bitbyone/uniflow/internal/protocol"
	"github.com/bitbyone/uniflow/internal/worker/acp"
)

func TestUniboxSpecClonesTheReposOnTheTaskBranchAndLeavesThePromptToACP(t *testing.T) {
	spec := protocol.RunSpec{
		RunID: 7, ThreadID: 3, Agent: "claude", Env: "dev", Prompt: "do it",
		Repos: []protocol.Repo{{URL: "https://github.com/x/y.git", Branch: protocol.Branch{Name: "uniflow/thread-3", Create: true, From: "main"}}},
	}

	got, _ := json.Marshal(UniboxSpec(spec, ""))

	want := `{"agent":"claude","effort":null,"env":"dev","kind":"unibox.run/v1","model":null,"name":"uf-3-7","prompt":"",` +
		`"repos":[{"branch":{"create":true,"from":"main","name":"uniflow/thread-3"},"repo":"https://github.com/x/y.git","source":"clone"}],` +
		`"resume":false,"rm":false,"sandbox":null}`
	if string(got) != want {
		t.Fatalf("got  %s\nwant %s", got, want)
	}
}

func TestARunMakesTheTaskBranchWhenTheForgeHasNoneAfterAll(t *testing.T) {
	forge := map[string]bool{"https://github.com/x/pushed.git": true}
	u := &Unibox{OnForge: func(_ context.Context, url, branch string) (bool, error) {
		if url == "https://github.com/x/down.git" {
			return false, errors.New("unreachable")
		}
		return forge[url] && branch == "uniflow/thread-3", nil
	}}
	take := protocol.Branch{Name: "uniflow/thread-3", Base: "main"}
	spec := protocol.RunSpec{Repos: []protocol.Repo{
		{URL: "https://github.com/x/pushed.git", Branch: take},
		{URL: "https://github.com/x/nothing.git", Branch: take},
		{URL: "https://github.com/x/down.git", Branch: take},
		{URL: "https://github.com/x/pushed.git", Branch: protocol.Branch{Name: "uniflow/thread-3", Create: true, From: "main", Base: "main"}},
	}}

	got := u.settle(context.Background(), spec)

	want := []protocol.Branch{
		{Name: "uniflow/thread-3", Base: "main"},
		{Name: "uniflow/thread-3", Create: true, From: "main", Base: "main"},
		take,
		{Name: "uniflow/thread-3", Base: "main"},
	}
	for i, r := range got.Repos {
		if r.Branch != want[i] {
			t.Errorf("repo %d: got %+v, want %+v", i, r.Branch, want[i])
		}
	}
	if spec.Repos[1].Branch != take {
		t.Errorf("the spec given changed: %+v", spec.Repos[1].Branch)
	}
}

func TestAPersonasBranchStartsFromTheLeadsOnlyOnceTheForgeHasIt(t *testing.T) {
	forge := map[string]bool{"https://github.com/x/pushed.git uniflow/thread-3": true}
	u := &Unibox{OnForge: func(_ context.Context, url, branch string) (bool, error) { return forge[url+" "+branch], nil }}
	from := protocol.Branch{Name: "uniflow/thread-3-reviewer", Create: true, From: "uniflow/thread-3", Base: "main"}
	spec := protocol.RunSpec{Repos: []protocol.Repo{
		{URL: "https://github.com/x/pushed.git", Branch: from},
		{URL: "https://github.com/x/nothing.git", Branch: from},
	}}

	got := u.settle(context.Background(), spec)

	if b := got.Repos[0].Branch; !b.Create || b.From != "uniflow/thread-3" {
		t.Errorf("from the lead's branch: %+v", b)
	}
	if b := got.Repos[1].Branch; !b.Create || b.From != "main" {
		t.Errorf("from the base: %+v", b)
	}
}

// The fake agent: the test binary run as unibox is, answering ACP as an
// agent would, and writing down what it was asked.
func TestMain(m *testing.M) {
	if os.Getenv("UNIFLOW_FAKE_UNIBOX") != "" {
		fakeUnibox(os.Getenv("UNIFLOW_FAKE_UNIBOX"), os.Args[1:])
		return
	}
	os.Exit(m.Run())
}

func fakeUnibox(record string, args []string) {
	f, _ := os.OpenFile(record, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
	defer f.Close()
	fmt.Fprintf(f, "unibox %s\n", strings.Join(args, " "))
	if len(args) == 0 || args[0] != "run" {
		return
	}
	fmt.Fprintln(os.Stderr, "preparing task uf-3-7")
	in := bufio.NewScanner(os.Stdin)
	send := func(v any) { b, _ := json.Marshal(v); fmt.Println(string(b)) }
	for in.Scan() {
		var m struct {
			ID     *int64          `json:"id"`
			Method string          `json:"method"`
			Params json.RawMessage `json:"params"`
		}
		_ = json.Unmarshal(in.Bytes(), &m)
		fmt.Fprintf(f, "%s %s\n", m.Method, m.Params)
		reply := func(result any) { send(map[string]any{"jsonrpc": "2.0", "id": m.ID, "result": result}) }
		update := func(u map[string]any) {
			send(map[string]any{"jsonrpc": "2.0", "method": "session/update", "params": map[string]any{"sessionId": "s1", "update": u}})
		}
		switch m.Method {
		case "initialize":
			reply(map[string]any{"protocolVersion": 1, "agentCapabilities": map[string]any{"loadSession": true}})
		case "session/new":
			reply(map[string]any{"sessionId": "s1", "configOptions": []map[string]any{
				{"id": "model", "currentValue": "opus", "options": []map[string]any{{"value": "opus"}, {"value": "sonnet"}}},
				{"id": "mode", "currentValue": "default", "options": []map[string]any{{"value": "default"}, {"value": "bypassPermissions"}}},
			}})
		case "session/set_config_option":
			reply(map[string]any{})
		case "session/prompt":
			var p struct{ Prompt []struct{ Text string } }
			_ = json.Unmarshal(m.Params, &p)
			update(map[string]any{"sessionUpdate": "tool_call", "toolCallId": "t1", "title": "Write hello.txt"})
			send(map[string]any{"jsonrpc": "2.0", "id": 1000, "method": "session/request_permission", "params": map[string]any{"sessionId": "s1",
				"options": []map[string]any{{"optionId": "no", "kind": "reject_once"}, {"optionId": "yes", "kind": "allow_once"}}}})
			// The agent goes on once it is answered, as a real one does.
			if in.Scan() {
				fmt.Fprintf(f, "answer %s\n", in.Bytes())
			}
			update(map[string]any{"sessionUpdate": "agent_message_chunk", "content": map[string]any{"type": "text", "text": "on it: "}})
			update(map[string]any{"sessionUpdate": "agent_message_chunk", "content": map[string]any{"type": "text", "text": p.Prompt[0].Text}})
			update(map[string]any{"sessionUpdate": "usage_update", "used": 25000, "size": 1000000, "cost": map[string]any{"amount": 0.25, "currency": "USD"}})
			reply(map[string]any{"stopReason": "end_turn", "usage": map[string]any{"totalTokens": 110, "inputTokens": 100, "outputTokens": 10}})
		}
	}
}

func TestARunIsAnACPSessionWhoseTurnsAreItsPromptAndEachNotification(t *testing.T) {
	dir := t.TempDir()
	record := filepath.Join(dir, "record")
	self, _ := os.Executable()
	bin := filepath.Join(dir, "unibox")
	if err := os.WriteFile(bin, []byte("#!/bin/sh\nUNIFLOW_FAKE_UNIBOX="+record+" exec "+self+" \"$@\"\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	u := &Unibox{Bin: bin, Dir: filepath.Join(dir, "runs"), MCPURL: "http://host.docker.internal:7071/mcp"}
	ctx := context.Background()

	s, err := u.Start(ctx, protocol.RunSpec{RunID: 7, ThreadID: 3, Env: "dev", Model: "sonnet", Prompt: "fix the login"}, "")
	if err != nil {
		t.Fatal(err)
	}
	var logs []string
	var usage protocol.Usage
	await := func(line string) {
		t.Helper()
		timeout := time.After(5 * time.Second)
		for !slices.Contains(logs, line) {
			select {
			case l := <-s.Logs():
				logs = append(logs, l)
			case usage = <-s.Usage():
			case <-timeout:
				t.Fatalf("no %q in %q", line, logs)
			}
		}
	}
	await("on it: fix the login")
	if err := s.Notify(ctx, "[uniflow] You have new messages from the person."); err != nil {
		t.Fatal(err)
	}
	await("on it: [uniflow] You have new messages from the person.")
	await("[turn] end_turn")
	for _, want := range []string{protocol.StepCode, protocol.StepAgent, protocol.StepWork} {
		if got := <-s.Steps(); got != want {
			t.Fatalf("the start came to %q, want %q", got, want)
		}
	}
	for timeout := time.After(5 * time.Second); usage.Turns < 2; {
		select {
		case l := <-s.Logs():
			logs = append(logs, l)
		case usage = <-s.Usage():
		case <-timeout:
			t.Fatalf("the second turn did not end: %+v", usage)
		}
	}
	if err := s.Stop(ctx); err != nil {
		t.Fatal(err)
	}
	<-s.Done()

	if s.Err() != nil {
		t.Errorf("a session stopped as asked ended with %v", s.Err())
	}
	for _, want := range []string{"[unibox] preparing task uf-3-7", "[tool] Write hello.txt"} {
		if !slices.Contains(logs, want) {
			t.Errorf("no %q in %q", want, logs)
		}
	}
	want := protocol.Usage{Turns: 2, ContextStart: 25000, ContextUsed: 25000, ContextSize: 1000000, InputTokens: 200, OutputTokens: 20, Cost: 0.25, Currency: "USD"}
	if usage != want {
		t.Errorf("usage %+v, want %+v", usage, want)
	}
	b, _ := os.ReadFile(record)
	for _, want := range []string{
		"unibox run --spec " + filepath.Join(u.Dir, "run-7.json") + " --acp\n",
		`session/new {"cwd":"/work/uf-3-7","mcpServers":[{"type":"http","name":"uniflow","url":"http://host.docker.internal:7071/mcp","headers":[]}]}`,
		`session/set_config_option {"sessionId":"s1","configId":"model","value":"sonnet"}`,
		`session/set_config_option {"sessionId":"s1","configId":"mode","value":"bypassPermissions"}`,
		`answer {"jsonrpc":"2.0","id":1000,"result":{"outcome":{"outcome":"selected","optionId":"yes"}}}`,
		"unibox --yes task rm uf-3-7\n",
	} {
		if !strings.Contains(string(b), want) {
			t.Errorf("no %q in what unibox saw:\n%s", want, b)
		}
	}
}

func TestARunChoosesTheEffortWhateverTheAgentCallsIt(t *testing.T) {
	options := []acp.ConfigOption{
		{ID: "model", CurrentValue: "gemini-4-neon", Options: []acp.ConfigValue{{Value: "gemini-4-neon"}, {Value: "claude-opus-5-5"}}},
		{ID: "thought_level", CurrentValue: "high", Options: []acp.ConfigValue{{Value: "medium"}, {Value: "high"}}},
	}

	got := Settings(options, "claude-opus-5-5", "medium")

	if want := [][2]string{{"model", "claude-opus-5-5"}, {"thought_level", "medium"}}; !reflect.DeepEqual(got, want) {
		t.Fatalf("settings %v", got)
	}
	if u := Unoffered(options, "claude-opus-5-5", "medium"); len(u) != 0 {
		t.Fatalf("unoffered %v", u)
	}
}

func TestARunSaysWhichModelTheAgentDoesNotOffer(t *testing.T) {
	options := []acp.ConfigOption{{ID: "model", CurrentValue: "opus", Options: []acp.ConfigValue{{Value: "opus"}, {Value: "sonnet"}}}}

	got := Unoffered(options, "opus-5", "high")

	if len(got) != 2 || !strings.Contains(got[0], "model opus-5 is not one the agent offers (opus, sonnet); it runs with opus") ||
		!strings.Contains(got[1], "offers no choice of effort") {
		t.Fatalf("unoffered %q", got)
	}
}
