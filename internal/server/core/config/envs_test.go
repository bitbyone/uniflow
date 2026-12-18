package config_test

import (
	"context"
	"errors"
	"testing"

	"github.com/bitbyone/uniflow/internal/server/core"
	"github.com/bitbyone/uniflow/internal/server/core/config"
	"github.com/bitbyone/uniflow/internal/server/store/memstore"
)

type nopPublisher struct{}

func (nopPublisher) Publish(core.LiveEvent) {}

func TestAnEnvIsAnSbxenvFileOfItsRepository(t *testing.T) {
	ctx := context.Background()
	st := memstore.New()
	s := config.NewService(st, st, nopPublisher{})
	repo := "https://github.com/example/agent-sandboxes.git"

	for _, file := range []string{"", "sandboxes/dev.yaml", "/etc/dev.sbxenv.yaml", "../dev.sbxenv.yaml"} {
		if _, err := s.SaveEnv(ctx, config.Env{Name: "dev", Repo: repo, File: file}); !errors.Is(err, core.ErrInvalid) {
			t.Errorf("file %q: err = %v, want invalid", file, err)
		}
	}
	if _, err := s.SaveEnv(ctx, config.Env{Name: "dev", Repo: repo, File: "sandboxes/dev.sbxenv.yaml"}); err != nil {
		t.Fatal(err)
	}
	if e, err := s.Env(ctx, "dev"); err != nil || e.File != "sandboxes/dev.sbxenv.yaml" {
		t.Errorf("env = %+v, %v", e, err)
	}
	if err := s.RemoveEnv(ctx, "dev"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Env(ctx, "dev"); !errors.Is(err, core.ErrNotFound) {
		t.Errorf("removed env: err = %v, want not found", err)
	}
}
