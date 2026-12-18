package runner

import (
	"encoding/json"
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
