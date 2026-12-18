// Package envrepo reads env repositories: the sbxenv files of a team's
// sandboxes, which unibox makes envs of.
package envrepo

import (
	"context"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"

	"go.yaml.in/yaml/v3"

	"github.com/bitbyone/uniflow/internal/server/core"
	"github.com/bitbyone/uniflow/internal/server/core/config"
)

// Git finds sbxenv files in a shallow clone of the repository, with the
// git and credentials of the machine the control plane runs on.
type Git struct {
	Bin string // git binary; "git" when empty
}

func (g Git) Find(ctx context.Context, repo string) ([]config.EnvFile, error) {
	dir, err := os.MkdirTemp("", "uniflow-envrepo-")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(dir)
	bin := g.Bin
	if bin == "" {
		bin = "git"
	}
	cmd := exec.CommandContext(ctx, bin, "clone", "--depth", "1", "--quiet", "--", repo, dir)
	cmd.Env = append(os.Environ(), "GIT_TERMINAL_PROMPT=0")
	if out, err := cmd.CombinedOutput(); err != nil {
		return nil, fmt.Errorf("git clone %s: %s: %w", repo, strings.TrimSpace(string(out)), core.ErrInvalid)
	}
	return Scan(dir)
}

// Scan lists the sbxenv files under dir, by their path in it.
func Scan(dir string) ([]config.EnvFile, error) {
	var out []config.EnvFile
	err := filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() && d.Name() == ".git" {
			return filepath.SkipDir
		}
		if d.IsDir() || !strings.HasSuffix(d.Name(), ".sbxenv.yaml") {
			return nil
		}
		b, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		var head struct {
			Name string `yaml:"name"`
		}
		_ = yaml.Unmarshal(b, &head) // a file that does not parse is still offered
		rel, _ := filepath.Rel(dir, p)
		out = append(out, config.EnvFile{File: filepath.ToSlash(rel), Name: head.Name})
		return nil
	})
	slices.SortFunc(out, func(a, b config.EnvFile) int { return strings.Compare(a.File, b.File) })
	return out, err
}
