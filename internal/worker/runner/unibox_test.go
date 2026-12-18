package runner

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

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

func TestAnEnvUniboxLacksIsAddedFromItsRepository(t *testing.T) {
	dir := t.TempDir()
	calls := filepath.Join(dir, "calls")
	// unibox knows no env; git "clones" by making the directory.
	fake := func(name, script string) string {
		p := filepath.Join(dir, name)
		body := "#!/bin/sh\necho \"" + name + " $*\" >> " + calls + "\n" + script
		if err := os.WriteFile(p, []byte(body), 0o755); err != nil {
			t.Fatal(err)
		}
		return p
	}
	u := &Unibox{
		Bin: fake("unibox", `[ "$1" = env ] && [ "$2" = show ] && exit 1; exit 0`),
		Git: fake("git", `mkdir -p "$7/.git"`),
		Dir: filepath.Join(dir, "runs"),
	}
	spec := protocol.RunSpec{Env: "personal", EnvSource: &protocol.EnvSource{
		Repo: "https://github.com/x/agent-sandboxes.git", File: "sandboxes/personal.sbxenv.yaml",
	}}

	if err := u.ensureEnv(context.Background(), spec); err != nil {
		t.Fatal(err)
	}
	if err := u.ensureEnv(context.Background(), spec); err != nil {
		t.Fatal(err)
	}

	b, _ := os.ReadFile(calls)
	clone := filepath.Join(u.Dir, "envs", "personal")
	want := "unibox env show personal\n" +
		"git clone --depth 1 --quiet -- https://github.com/x/agent-sandboxes.git " + clone + "\n" +
		"unibox --yes env add personal " + filepath.Join(clone, "sandboxes", "personal.sbxenv.yaml") + "\n" +
		"unibox env show personal\n" +
		"unibox --yes env add personal " + filepath.Join(clone, "sandboxes", "personal.sbxenv.yaml") + "\n"
	if string(b) != want {
		t.Errorf("calls:\n%s\nwant:\n%s", b, want)
	}
}
