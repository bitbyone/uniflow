package gitrepo_test

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/bitbyone/uniflow/internal/server/gitrepo"
)

func TestReadsARepositoryAtACommit(t *testing.T) {
	ctx, repo := context.Background(), t.TempDir()
	write(t, repo, "docs/a.md", "# A\n", 0o644)
	write(t, repo, "run.sh", "#!/bin/sh\n", 0o755)
	write(t, repo, "empty.md", "", 0o644)
	if err := os.Symlink("/etc/passwd", filepath.Join(repo, "link.md")); err != nil {
		t.Fatal(err)
	}
	git(t, repo, "init", "--quiet", "-b", "main")
	commit(t, repo)
	first := git(t, repo, "rev-parse", "HEAD")
	git(t, repo, "tag", "-a", "v1", "-m", "v1")
	write(t, repo, "docs/a.md", "# A2\n", 0o644)
	commit(t, repo)

	refs, err := gitrepo.Git{}.Refs(ctx, repo)
	if err != nil {
		t.Fatal(err)
	}
	if head := git(t, repo, "rev-parse", "HEAD"); refs[""] != head || refs["main"] != head || refs["v1"] != first {
		t.Fatalf("refs %v", refs)
	}

	tree, err := gitrepo.Git{}.Open(ctx, repo, first)
	if err != nil {
		t.Fatal(err)
	}
	defer tree.Close()
	got := []string{}
	for _, e := range tree.Entries() {
		if e.Executable != (e.Path == "run.sh") {
			t.Errorf("%s executable: %t", e.Path, e.Executable)
		}
		got = append(got, e.Path)
	}
	if strings.Join(got, " ") != "docs/a.md empty.md run.sh" {
		t.Fatalf("entries %v", got)
	}
	files, err := tree.Read(ctx, []string{"run.sh", "empty.md", "docs/a.md"})
	if err != nil {
		t.Fatal(err)
	}
	if string(files["docs/a.md"]) != "# A\n" || len(files["empty.md"]) != 0 || string(files["run.sh"]) != "#!/bin/sh\n" {
		t.Fatalf("files %q", files)
	}
}

func TestSaysWhyARepositoryCannotBeRead(t *testing.T) {
	_, err := gitrepo.Git{}.Refs(context.Background(), filepath.Join(t.TempDir(), "none"))
	if err == nil || !strings.Contains(err.Error(), "does not") {
		t.Fatalf("err = %v", err)
	}
}

func write(t *testing.T, dir, name, text string, mode os.FileMode) {
	t.Helper()
	p := filepath.Join(dir, name)
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(text), mode); err != nil {
		t.Fatal(err)
	}
}

func commit(t *testing.T, repo string) {
	t.Helper()
	git(t, repo, "add", ".")
	git(t, repo, "commit", "--quiet", "-m", "x")
}

func git(t *testing.T, dir string, args ...string) string {
	t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "GIT_CONFIG_GLOBAL=/dev/null", "GIT_CONFIG_SYSTEM=/dev/null",
		"GIT_AUTHOR_NAME=t", "GIT_AUTHOR_EMAIL=t@example.com", "GIT_COMMITTER_NAME=t", "GIT_COMMITTER_EMAIL=t@example.com")
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %v: %v: %s", args, err, out)
	}
	return strings.TrimSpace(string(out))
}
