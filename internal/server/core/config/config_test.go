package config_test

import (
	"bytes"
	"context"
	"errors"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/bitbyone/uniflow/internal/server/core"
	"github.com/bitbyone/uniflow/internal/server/core/config"
	"github.com/bitbyone/uniflow/internal/server/store/memstore"
)

type nopPublisher struct{}

func (nopPublisher) Publish(core.LiveEvent) {}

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

func TestAPersonaHasAnUploadedFace(t *testing.T) {
	ctx := context.Background()
	st := memstore.New()
	s := config.NewService(st, st, nopPublisher{})

	face, err := s.UploadFace(ctx, picture(t, 8, 8))
	if err != nil || !config.OwnFace(face) {
		t.Fatalf("face %q, %v", face, err)
	}
	if p, err := s.SavePersona(ctx, config.Persona{Name: "a", Agent: "claude", Face: face}); err != nil || p.Face != face {
		t.Fatalf("persona %+v, %v", p, err)
	}
	if _, err := s.SavePersona(ctx, config.Persona{Name: "a", Agent: "claude", Face: strings.Repeat("0", 64)}); !errors.Is(err, core.ErrInvalid) {
		t.Fatalf("a face never uploaded: %v", err)
	}
	if err := s.RemoveFace(ctx, face); err != nil {
		t.Fatal(err)
	}
	if p, err := s.Persona(ctx, "a"); err != nil || p.Face != "" {
		t.Fatalf("its face was deleted: %+v, %v", p, err)
	}
	for what, data := range map[string][]byte{"not square": picture(t, 8, 9), "too big": picture(t, 2000, 2000), "no picture": []byte("<svg/>")} {
		if _, err := s.UploadFace(ctx, data); !errors.Is(err, core.ErrInvalid) {
			t.Errorf("%s: %v", what, err)
		}
	}
}

func picture(t *testing.T, w, h int) []byte {
	t.Helper()
	var b bytes.Buffer
	if err := png.Encode(&b, image.NewGray(image.Rect(0, 0, w, h))); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

func TestADescriptionIsOneShortLine(t *testing.T) {
	st, ctx := memstore.New(), context.Background()
	s := config.NewService(st, st, nopPublisher{})
	p, err := s.SavePersona(ctx, config.Persona{Name: "a", Agent: "claude", Description: "Looks after\n the words. "})
	if err != nil || p.Description != "Looks after the words." {
		t.Errorf("description %q, err %v", p.Description, err)
	}
	for n, want := range map[int]error{config.MaxDescription: nil, config.MaxDescription + 1: core.ErrInvalid} {
		if _, err := s.SavePersona(ctx, config.Persona{Name: "a", Agent: "claude", Description: strings.Repeat("ž", n)}); !errors.Is(err, want) {
			t.Errorf("%d characters: %v, want %v", n, err, want)
		}
	}
}
