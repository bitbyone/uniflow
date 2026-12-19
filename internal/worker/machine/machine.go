// Package machine finds what a worker's machine has for runs: unibox, and
// its envs, each with whether its files name uniflow's kit. The person sets these up on the
// machine (ADR 0008); the worker only reports them.
package machine

import (
	"cmp"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"

	"go.yaml.in/yaml/v3"

	"github.com/bitbyone/uniflow/internal/protocol"
)

// KitImage is the repository uniflow's kit is published to.
const KitImage = "docker.io/bitbyone/uniflow-kit"

// KitProvides is what uniflow's kit provides, by which a copy of it in a
// directory is known.
const KitProvides = "uniflow"

type Finder struct {
	Unibox string // unibox binary
}

// Find looks at the machine. What it cannot find is said in the
// machine's problems.
func (f Finder) Find(ctx context.Context) protocol.Machine {
	m := protocol.Machine{Envs: []protocol.Env{}, Problems: []string{}}
	problem := func(format string, a ...any) { m.Problems = append(m.Problems, fmt.Sprintf(format, a...)) }

	var v struct {
		Version string `json:"version"`
	}
	if err := f.unibox(ctx, &v, "version"); err != nil {
		problem("unibox: %v", err)
		return m
	}
	m.Unibox = v.Version

	var envs struct {
		Envs map[string]struct {
			Files []string `json:"files"`
		} `json:"envs"`
	}
	if err := f.unibox(ctx, &envs, "env", "ls"); err != nil {
		problem("unibox env ls: %v", err)
		return m
	}
	var sandboxes struct {
		Sandboxes []struct {
			Name   string                     `json:"name"`
			Env    string                     `json:"env"`
			State  string                     `json:"state"`
			Agents map[string]json.RawMessage `json:"agents"` // each agent's command
		} `json:"sandboxes"`
	}
	if err := f.unibox(ctx, &sandboxes, "sandbox", "ls"); err != nil {
		problem("unibox sandbox ls: %v", err)
	}
	for name, e := range envs.Envs {
		env := protocol.Env{Name: name, Agents: []string{}, Secrets: []protocol.Secret{}, SignIns: []protocol.SignIn{}}
		kit, err := Kit(e.Files)
		if err != nil {
			problem("env %s: %v", name, err)
		}
		env.Kit = kit
		if kit != "" {
			var secrets struct {
				Secrets []protocol.Secret `json:"secrets"`
			}
			if err := f.unibox(ctx, &secrets, "secret", "ls", "-e", name); err != nil {
				problem("unibox secret ls -e %s: %v", name, err)
			}
			env.Secrets = append(env.Secrets, secrets.Secrets...)
		}
		for _, s := range sandboxes.Sandboxes {
			if s.Env != name {
				continue
			}
			if env.Sandbox == "" {
				env.Sandbox, env.Running = s.Name, s.State == "running"
			}
			for a := range s.Agents {
				if !slices.Contains(env.Agents, a) {
					env.Agents = append(env.Agents, a)
				}
			}
		}
		slices.Sort(env.Agents)
		m.Envs = append(m.Envs, env)
	}
	slices.SortFunc(m.Envs, func(a, b protocol.Env) int { return strings.Compare(a.Name, b.Name) })
	if !slices.ContainsFunc(m.Envs, func(e protocol.Env) bool { return e.Kit != "" }) {
		problem("no unibox env has uniflow's kit; add %s to an env's kits", KitImage)
	}
	return m
}

// KeepToken keeps a token in the machine's keychain through unibox, for
// its env's sandboxes or, with no env, every env's; env is an env of the
// machine to name to unibox then. The value goes on unibox's standard
// input, never its arguments.
func (f Finder) KeepToken(ctx context.Context, t protocol.Token, env, value string) error {
	args := []string{"secret", "set", t.Service, "-e", cmp.Or(t.Env, env), "--stdin", "--scope", scope(t)}
	cmd := exec.CommandContext(ctx, f.Unibox, args...)
	cmd.Stdin = strings.NewReader(value)
	return quiet(cmd)
}

// DropToken forgets a token KeepToken kept.
func (f Finder) DropToken(ctx context.Context, t protocol.Token, env string) error {
	return quiet(exec.CommandContext(ctx, f.Unibox, "secret", "rm", t.Service, "-e", cmp.Or(t.Env, env), "--scope", scope(t)))
}

func scope(t protocol.Token) string {
	if t.Env == "" {
		return "global"
	}
	return "env"
}

// quiet runs a command, its error saying what it wrote to stderr.
func quiet(cmd *exec.Cmd) error {
	var errout strings.Builder
	cmd.Stderr = &errout
	if err := cmd.Run(); err != nil {
		if msg := strings.TrimSpace(errout.String()); msg != "" {
			return fmt.Errorf("%s", msg)
		}
		return err
	}
	return nil
}

func (f Finder) unibox(ctx context.Context, v any, args ...string) error {
	out, err := exec.CommandContext(ctx, f.Unibox, append(args, "--json")...).Output()
	if err != nil {
		return err
	}
	return json.Unmarshal(out, v)
}

// Kit is uniflow's kit as an env's sbxenv files name it: the image, or a
// directory holding a kit that provides uniflow. "" when none does.
func Kit(files []string) (string, error) {
	for _, file := range files {
		path := expand(file)
		b, err := os.ReadFile(path)
		if err != nil {
			return "", err
		}
		var doc struct {
			Kits []yaml.Node `yaml:"kits"`
		}
		if err := yaml.Unmarshal(b, &doc); err != nil {
			return "", fmt.Errorf("%s: %w", file, err)
		}
		for _, k := range doc.Kits {
			source := k.Value
			if k.Kind == yaml.MappingNode {
				var entry struct {
					Source string `yaml:"source"`
				}
				_ = k.Decode(&entry)
				source = entry.Source
			}
			if isKit(source, filepath.Dir(path)) {
				return source, nil
			}
		}
	}
	return "", nil
}

// isKit tells uniflow's kit as sbx tells a directory from an image: by a
// path's leading dot, slash or tilde.
func isKit(source, base string) bool {
	if source == "" {
		return false
	}
	if !strings.HasPrefix(source, ".") && !strings.HasPrefix(source, "/") && !strings.HasPrefix(source, "~") {
		ref, _, _ := strings.Cut(source, "@")
		if i := strings.LastIndex(ref, ":"); i > strings.LastIndex(ref, "/") {
			ref = ref[:i]
		}
		return ref == KitImage || strings.TrimPrefix(KitImage, "docker.io/") == ref
	}
	dir := expand(source)
	if !filepath.IsAbs(dir) {
		dir = filepath.Join(base, dir)
	}
	descriptors, _ := filepath.Glob(filepath.Join(dir, "*.yaml"))
	for _, d := range descriptors {
		b, err := os.ReadFile(d)
		if err != nil {
			continue
		}
		var kit struct {
			Provides []string `yaml:"provides"`
		}
		if yaml.Unmarshal(b, &kit) == nil && slices.Contains(kit.Provides, KitProvides) {
			return true
		}
	}
	return false
}

func expand(path string) string {
	if rest, ok := strings.CutPrefix(path, "~/"); ok {
		if home, err := os.UserHomeDir(); err == nil {
			return filepath.Join(home, rest)
		}
	}
	return path
}
