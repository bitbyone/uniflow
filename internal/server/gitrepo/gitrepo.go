// Package gitrepo reads git repositories with the machine's git, signed
// in as the machine is. It only reads: nothing is checked out or pushed.
package gitrepo

import (
	"bufio"
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/bitbyone/uniflow/internal/server/core/knowledge"
)

// Git implements knowledge.Repositories.
type Git struct{}

func git(ctx context.Context, dir string, stdin io.Reader, args ...string) ([]byte, error) {
	cmd := exec.CommandContext(ctx, "git", args...)
	cmd.Dir = dir
	cmd.Stdin = stdin
	// Nobody is there to type a password: fail instead.
	cmd.Env = append(os.Environ(), "GIT_TERMINAL_PROMPT=0", "LC_ALL=C")
	if os.Getenv("GIT_SSH_COMMAND") == "" {
		cmd.Env = append(cmd.Env, "GIT_SSH_COMMAND=ssh -o BatchMode=yes")
	}
	cmd.WaitDelay = 5 * time.Second
	var out, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &stderr
	if err := cmd.Run(); err != nil {
		if ctx.Err() != nil {
			return nil, fmt.Errorf("git %s: %w", args[0], ctx.Err())
		}
		return nil, fmt.Errorf("git %s: %s", args[0], reason(stderr.String(), err))
	}
	return out.Bytes(), nil
}

// reason is what git says went wrong, in a line.
func reason(stderr string, err error) string {
	last := ""
	for l := range strings.Lines(stderr) {
		l = strings.TrimSpace(l)
		if s, ok := strings.CutPrefix(l, "fatal: "); ok {
			return s
		}
		if l != "" {
			last = l
		}
	}
	if last == "" {
		return err.Error()
	}
	return last
}

// Refs implements knowledge.Repositories.
func (Git) Refs(ctx context.Context, url string) (map[string]string, error) {
	ctx, cancel := context.WithTimeout(ctx, time.Minute)
	defer cancel()
	out, err := git(ctx, "", nil, "ls-remote", "--", url, "HEAD", "refs/heads/*", "refs/tags/*")
	if err != nil {
		return nil, err
	}
	refs, tags := map[string]string{}, map[string]string{}
	for l := range strings.Lines(string(out)) {
		commit, name, ok := strings.Cut(strings.TrimSpace(l), "\t")
		if !ok {
			continue
		}
		if name == "HEAD" {
			refs[""] = commit
		} else if b, ok := strings.CutPrefix(name, "refs/heads/"); ok {
			refs[b] = commit
		} else if t, ok := strings.CutPrefix(name, "refs/tags/"); ok {
			// An annotated tag's commit follows it as NAME^{}.
			tags[strings.TrimSuffix(t, "^{}")] = commit
		}
	}
	for t, commit := range tags {
		if _, ok := refs[t]; !ok {
			refs[t] = commit
		}
	}
	return refs, nil
}

type tree struct {
	dir     string
	entries []knowledge.Entry
	blobs   map[string]string // by path
}

// Open implements knowledge.Repositories.
func (Git) Open(ctx context.Context, url, commit string) (knowledge.Tree, error) {
	dir, err := os.MkdirTemp("", "uniflow-git-")
	if err != nil {
		return nil, err
	}
	t := &tree{dir: dir, blobs: map[string]string{}}
	if err := t.fetch(ctx, url, commit); err != nil {
		_ = t.Close()
		return nil, err
	}
	return t, nil
}

func (t *tree) fetch(ctx context.Context, url, commit string) error {
	if _, err := git(ctx, t.dir, nil, "init", "--quiet", "--bare", "--template="); err != nil {
		return err
	}
	if _, err := git(ctx, t.dir, nil, "-c", "gc.auto=0", "-c", "maintenance.auto=false", "fetch", "--quiet", "--depth=1",
		"--no-tags", "--no-recurse-submodules", "--", url, commit); err != nil {
		return err
	}
	out, err := git(ctx, t.dir, nil, "ls-tree", "-r", "-l", "-z", commit)
	if err != nil {
		return err
	}
	// Each is MODE TYPE BLOB SIZE<tab>PATH; links and submodules are left.
	for e := range strings.SplitSeq(string(out), "\x00") {
		meta, p, ok := strings.Cut(e, "\t")
		f := strings.Fields(meta)
		if !ok || len(f) != 4 || f[0] != "100644" && f[0] != "100755" || !readable(p) {
			continue
		}
		size, err := strconv.ParseInt(f[3], 10, 64)
		if err != nil {
			continue
		}
		t.entries = append(t.entries, knowledge.Entry{Path: p, Size: size, Executable: f[0] == "100755"})
		t.blobs[p] = f[2]
	}
	return nil
}

// readable leaves out paths no machine should be asked to write.
func readable(p string) bool {
	return fs.ValidPath(p) && utf8.ValidString(p) && !strings.Contains(p, `\`) && strings.IndexFunc(p, unicode.IsControl) < 0
}

func (t *tree) Entries() []knowledge.Entry { return t.entries }

func (t *tree) Read(ctx context.Context, paths []string) (map[string][]byte, error) {
	if len(paths) == 0 {
		return map[string][]byte{}, nil
	}
	var in strings.Builder
	for _, p := range paths {
		blob, ok := t.blobs[p]
		if !ok {
			return nil, fmt.Errorf("the repository has no file %s", p)
		}
		in.WriteString(blob + "\n")
	}
	out, err := git(ctx, t.dir, strings.NewReader(in.String()), "cat-file", "--batch")
	if err != nil {
		return nil, err
	}
	files := map[string][]byte{}
	r := bufio.NewReader(bytes.NewReader(out))
	for _, p := range paths {
		// BLOB blob SIZE, then the contents and a newline.
		head, err := r.ReadString('\n')
		if err != nil {
			return nil, fmt.Errorf("git cat-file: %w", err)
		}
		f := strings.Fields(head)
		if len(f) != 3 {
			return nil, errors.New("git cat-file: " + strings.TrimSpace(head))
		}
		size, err := strconv.Atoi(f[2])
		if err != nil {
			return nil, fmt.Errorf("git cat-file: %w", err)
		}
		b := make([]byte, size+1)
		if _, err := io.ReadFull(r, b); err != nil {
			return nil, fmt.Errorf("git cat-file: %w", err)
		}
		files[p] = b[:size]
	}
	return files, nil
}

func (t *tree) Close() error { return os.RemoveAll(t.dir) }
