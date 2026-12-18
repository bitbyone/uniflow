package machine

import (
	"context"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/bitbyone/uniflow/internal/protocol"
)

// A machine with three envs: one names the published kit, one a copy of
// it in a directory, one neither; only the first has a sandbox yet.
func TestAMachineSaysWhichOfItsEnvsHaveUniflowsKit(t *testing.T) {
	dir := t.TempDir()
	write := func(name, body string) string {
		p := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(body), 0o755); err != nil {
			t.Fatal(err)
		}
		return p
	}
	published := write("envs/published.sbxenv.yaml", "kits:\n  - docker.io/docker/sbx-kit-claude:latest\n  - source: docker.io/bitbyone/uniflow-kit:0.1.0\n")
	copied := write("envs/copied.sbxenv.yaml", "kits:\n  - ../kits/uniflow\n")
	write("kits/uniflow/uniflow.yaml", "kind: mixin\nprovides: [\"uniflow\"]\n")
	plain := write("envs/plain.sbxenv.yaml", "kits:\n  - ../kits/other\n")
	write("kits/other/other.yaml", "kind: mixin\n")
	f := Finder{
		Unibox: write("unibox", `#!/bin/sh
case "$1" in
version) echo '{"api_version":2,"version":"0.30.0"}' ;;
env) echo '{"api_version":2,"envs":{"published":{"files":["`+published+`"]},"copied":{"files":["`+copied+`"]},"plain":{"files":["`+plain+`"]}}}' ;;
sandbox) echo '{"api_version":2,"sandboxes":[{"name":"published","env":"published","agents":{"codex":"codex","claude":"claude"}}]}' ;;
esac`),
		Rex: write("rex", `#!/bin/sh
echo '{"version":"1.4.0"}'`),
	}

	got := f.Find(context.Background())

	want := protocol.Machine{Unibox: "0.30.0", Rex: "1.4.0", Problems: []string{}, Envs: []protocol.Env{
		{Name: "copied", Kit: "../kits/uniflow", Agents: []string{}},
		{Name: "plain", Agents: []string{}},
		{Name: "published", Kit: "docker.io/bitbyone/uniflow-kit:0.1.0", Agents: []string{"claude", "codex"}},
	}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got  %+v\nwant %+v", got, want)
	}
	if !got.Ready("published", "codex") || got.Ready("published", "copilot") || !got.Ready("copied", "copilot") || got.Ready("plain", "") {
		t.Error("runs go to an env with the kit and an agent its sandbox has, or any while it has none yet")
	}
}

func TestAMachineWithoutUniboxSaysSo(t *testing.T) {
	got := Finder{Unibox: filepath.Join(t.TempDir(), "unibox"), Rex: "rex"}.Find(context.Background())

	if got.Unibox != "" || len(got.Problems) != 1 || got.Ready("personal", "") {
		t.Errorf("got %+v", got)
	}
}
