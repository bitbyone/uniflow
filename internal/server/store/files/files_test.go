package files_test

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/bitbyone/uniflow/internal/protocol"
	"github.com/bitbyone/uniflow/internal/server/core"
	"github.com/bitbyone/uniflow/internal/server/core/config"
	"github.com/bitbyone/uniflow/internal/server/core/fleet"
	"github.com/bitbyone/uniflow/internal/server/core/projects"
	"github.com/bitbyone/uniflow/internal/server/store/files"
)

func TestConfigurationSurvivesARestart(t *testing.T) {
	dir, ctx := t.TempDir(), context.Background()
	s := open(t, dir)
	must(t, s.UpsertPersona(ctx, config.DefaultPersona()))
	p := projects.Project{Name: "web", Env: "dev", Persona: "engineer", Repos: []projects.Repo{{URL: "https://x/y.git", BaseBranch: "main"}}}
	must(t, s.CreateProject(ctx, &p))
	must(t, s.UpsertWorker(ctx, fleet.Worker{ID: "box", Approved: true, SecretHash: "h", Settings: fleet.DefaultSettings()}))

	again := open(t, dir)

	got, err := again.GetProject(ctx, p.ID)
	must(t, err)
	if got.Name != "web" || got.Repos[0].BaseBranch != "main" {
		t.Errorf("project %+v", got)
	}
	persona, err := again.GetPersona(ctx, "engineer")
	must(t, err)
	if persona.PromptTemplate != config.DefaultPersona().PromptTemplate {
		t.Error("the prompt template changed on the way through YAML")
	}
	w, err := again.GetWorker(ctx, "box")
	must(t, err)
	if !w.Approved || w.SecretHash != "h" || w.Settings.Runner != protocol.RunnerUnibox {
		t.Errorf("worker %+v", w)
	}
}

func TestProjectIDsAreNeverReused(t *testing.T) {
	s, ctx := open(t, t.TempDir()), context.Background()
	a := projects.Project{Name: "a"}
	b := projects.Project{Name: "b"}
	must(t, s.CreateProject(ctx, &a))
	must(t, s.CreateProject(ctx, &b))

	if a.ID == b.ID || a.ID == 0 {
		t.Fatalf("ids %d and %d", a.ID, b.ID)
	}
}

func TestTokensAreInAFileOnlyTheUserCanRead(t *testing.T) {
	dir, ctx := t.TempDir(), context.Background()
	s := open(t, dir)

	must(t, s.SaveSettings(ctx, config.Settings{Slack: config.Slack{Enabled: true, BotToken: "xoxb-1"}}))

	info, err := os.Stat(filepath.Join(dir, "settings.yaml"))
	must(t, err)
	if info.Mode().Perm() != 0o600 {
		t.Errorf("settings.yaml is %v", info.Mode().Perm())
	}
	b, _ := os.ReadFile(filepath.Join(dir, "settings.yaml"))
	if !strings.Contains(string(b), "xoxb-1") {
		t.Errorf("settings.yaml:\n%s", b)
	}
}

func TestMissingThingsAreNotFound(t *testing.T) {
	s, ctx := open(t, t.TempDir()), context.Background()

	_, err1 := s.GetWorker(ctx, "nope")
	_, err2 := s.GetProject(ctx, 7)
	err3 := s.DeleteWorker(ctx, "nope")

	for _, err := range []error{err1, err2, err3} {
		if !errors.Is(err, core.ErrNotFound) {
			t.Errorf("err = %v, want not found", err)
		}
	}
}

func open(t *testing.T, dir string) *files.Store {
	t.Helper()
	s, err := files.Open(dir)
	must(t, err)
	return s
}

func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func TestTokensAreKeptEncryptedByAKeyOfTheirOwn(t *testing.T) {
	dir, ctx := t.TempDir(), context.Background()
	s := open(t, dir)
	tok := fleet.Token{Token: protocol.Token{Service: "github", Env: "dev"}, Value: "ghp_secret", Version: "v1"}
	must(t, s.PutToken(ctx, tok))
	must(t, s.PutToken(ctx, fleet.Token{Token: protocol.Token{Service: "copilot"}, Value: "github_pat_x", Version: "v1"}))

	b, err := os.ReadFile(filepath.Join(dir, "tokens.yaml"))
	must(t, err)
	if strings.Contains(string(b), "ghp_secret") || strings.Contains(string(b), "github_pat_x") {
		t.Fatalf("a value in the clear:\n%s", b)
	}
	if fi, err := os.Stat(filepath.Join(dir, "token.key")); err != nil || fi.Mode().Perm() != 0o600 {
		t.Fatalf("%v %v", fi, err)
	}
	got, err := open(t, dir).ListTokens(ctx)
	must(t, err)
	if len(got) != 2 || got[1].Value != "ghp_secret" || got[0].Value != "github_pat_x" {
		t.Fatalf("%+v", got)
	}

	must(t, s.DeleteToken(ctx, tok.Token))
	if got, _ := s.ListTokens(ctx); len(got) != 1 {
		t.Fatalf("%+v", got)
	}
	must(t, os.WriteFile(filepath.Join(dir, "token.key"), []byte(strings.Repeat("ab", 32)), 0o600))
	if _, err := s.ListTokens(ctx); err == nil {
		t.Fatal("another key opened the tokens")
	}
}
