package runner

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/bitbyone/uniflow/internal/protocol"
)

func TestUniboxSpecClonesTheReposOnTheTaskBranch(t *testing.T) {
	spec := protocol.RunSpec{
		RunID: 7, TaskID: 3, Agent: "claude", Env: "dev", Prompt: "do it",
		Repos: []protocol.Repo{{URL: "https://github.com/x/y.git", Branch: protocol.Branch{Name: "uniflow/task-3", Create: true, From: "main"}}},
	}

	got, _ := json.Marshal(UniboxSpec(spec))

	want := `{"agent":"claude","effort":null,"env":"dev","kind":"unibox.run/v1","model":null,"name":"uf-3-7","prompt":"do it",` +
		`"repos":[{"branch":{"create":true,"from":"main","name":"uniflow/task-3"},"repo":"https://github.com/x/y.git","source":"clone"}],` +
		`"resume":false,"rm":false,"sandbox":null}`
	if string(got) != want {
		t.Fatalf("got  %s\nwant %s", got, want)
	}
}

func TestARunIsASessionOfRexThatTheWorkerTypesInto(t *testing.T) {
	dir := t.TempDir()
	calls := filepath.Join(dir, "calls")
	// rex makes session s1 with terminal b1, shows one screen, and its
	// program ends once the session is destroyed.
	fake := func(name, script string) string {
		p := filepath.Join(dir, name)
		body := "#!/bin/sh\necho \"" + name + " $*\" >> " + calls + "\n" + script
		if err := os.WriteFile(p, []byte(body), 0o755); err != nil {
			t.Fatal(err)
		}
		return p
	}
	ended := filepath.Join(dir, "ended")
	rex := fake("rex", `case "$1" in
new) echo '{"session_id":"s1","initial_windows":[{"block_ids":["b1"]}]}' ;;
capture) printf 'Working on it\n\n' ;;
wait) while [ ! -f `+ended+` ]; do sleep 0.05; done ;;
api) touch `+ended+` ;;
esac`)
	u := &Unibox{Bin: fake("unibox", ""), Rex: rex, Dir: filepath.Join(dir, "runs"), Poll: 10 * time.Millisecond}
	ctx := context.Background()

	s, err := u.Start(ctx, protocol.RunSpec{RunID: 7, TaskID: 3, Env: "dev"})
	if err != nil {
		t.Fatal(err)
	}
	if got := <-s.Logs(); got != "Working on it" {
		t.Errorf("log = %q", got)
	}
	if err := s.Notify(ctx, "[uniflow] You have new messages from the person."); err != nil {
		t.Fatal(err)
	}
	if err := s.Stop(ctx); err != nil {
		t.Fatal(err)
	}
	<-s.Done()

	if s.Err() != nil {
		t.Errorf("a session stopped as asked ended with %v", s.Err())
	}
	if got := s.AttachCommand(); got != rex+" focus -s uniflow-7" {
		t.Errorf("attach = %q", got)
	}
	b, _ := os.ReadFile(calls)
	for _, want := range []string{
		"rex new uniflow-7 --json --shell=none -- " + u.Bin + " run --spec " + filepath.Join(u.Dir, "run-7.json"),
		"rex wait -s s1 b1",
		"rex send --submit -s s1 -b b1 -- [uniflow] You have new messages from the person.",
		"rex api call -s s1 session.destroy",
		"unibox --yes task rm uf-3-7",
	} {
		if !strings.Contains(string(b), want+"\n") {
			t.Errorf("no %q in calls:\n%s", want, b)
		}
	}
}

func TestTheLogHasTheLinesThatAreNewOnTheScreen(t *testing.T) {
	seen := map[string]int{}

	first := NewLines(seen, "> fix the login\nThinking\n\n")
	second := NewLines(seen, "> fix the login\nEditing auth.go\nEditing auth.go\n")

	if !slices.Equal(first, []string{"> fix the login", "Thinking"}) {
		t.Errorf("first = %q", first)
	}
	if !slices.Equal(second, []string{"Editing auth.go", "Editing auth.go"}) {
		t.Errorf("second = %q", second)
	}
}
