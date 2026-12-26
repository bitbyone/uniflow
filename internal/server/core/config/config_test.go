package config_test

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/bitbyone/uniflow/internal/server/core"
	"github.com/bitbyone/uniflow/internal/server/core/config"
)

func TestAPersonaHasAFaceThereIs(t *testing.T) {
	var s config.Service
	_, err := s.SavePersona(context.Background(), config.Persona{Name: "engineer", Agent: "claude", Face: "../engineer"})
	if !errors.Is(err, core.ErrInvalid) {
		t.Fatalf("got %v", err)
	}
	for _, face := range config.Faces {
		for _, file := range []string{face + ".svg", face + "-small.svg"} {
			if _, err := os.Stat(filepath.Join("../../../../web/static/faces", file)); err != nil {
				t.Error(err)
			}
		}
	}
}
