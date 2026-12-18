package envrepo_test

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/bitbyone/uniflow/internal/server/core/config"
	"github.com/bitbyone/uniflow/internal/server/envrepo"
)

func TestFindListsTheSbxenvFilesOfARepository(t *testing.T) {
	repo := t.TempDir()
	write(t, repo, "sandboxes/personal.sbxenv.yaml", "schemaVersion: \"1\"\nname: personal\n")
	write(t, repo, "sandboxes/test.sbxenv.yaml", "name: test\n")
	write(t, repo, "sandboxes/personal.unibox.yaml", "ports: {}\n")
	write(t, repo, "kits/node/node.yaml", "kind: mixin\n")
	git(t, repo, "init", "--quiet", "-b", "main")
	git(t, repo, "add", ".")
	git(t, repo, "-c", "user.name=t", "-c", "user.email=t@t", "commit", "--quiet", "-m", "envs")

	got, err := envrepo.Git{}.Find(context.Background(), repo)
	if err != nil {
		t.Fatal(err)
	}
	want := []config.EnvFile{
		{File: "sandboxes/personal.sbxenv.yaml", Name: "personal"},
		{File: "sandboxes/test.sbxenv.yaml", Name: "test"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("found %+v, want %+v", got, want)
	}
}

func TestARepositoryThatCannotBeClonedIsInvalid(t *testing.T) {
	_, err := envrepo.Git{}.Find(context.Background(), filepath.Join(t.TempDir(), "missing"))
	if err == nil {
		t.Fatal("found envs in a repository that is not there")
	}
}

func write(t *testing.T, dir, name, content string) {
	t.Helper()
	p := filepath.Join(dir, name)
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func git(t *testing.T, dir string, args ...string) {
	t.Helper()
	if out, err := exec.Command("git", append([]string{"-C", dir}, args...)...).CombinedOutput(); err != nil {
		t.Fatalf("git %v: %v: %s", args, err, out)
	}
}
