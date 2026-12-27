package config

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"image/png"
	"regexp"
	"slices"

	"github.com/bitbyone/uniflow/internal/server/core"
)

// Faces are the pictures uniflow brings, each a file in web/static/faces,
// and for Slack in docs/faces.
var Faces = []string{"architect", "engineer", "reviewer", "tester", "chief", "product", "robot"}

// MaxFace is how big an uploaded picture may be, in bytes, and
// maxFaceSide in pixels. The web UI cuts and shrinks what it uploads.
const (
	MaxFace     = 2 << 20
	maxFaceSide = 1024
)

// OwnFaces is where uniflow serves the uploaded pictures. The internet may
// reach this path, and only this one (ADR 0031).
const OwnFaces = "/avatars/"

var ownFaceRE = regexp.MustCompile(`^[0-9a-f]{64}$`)

// OwnFace reports whether a face is one the person uploaded, named by its
// hash, rather than one of Faces.
func OwnFace(face string) bool { return ownFaceRE.MatchString(face) }

// UploadFace keeps a square PNG as a face, and returns its name. It is
// written anew, so that nothing but the picture is kept and shown.
func (s *Service) UploadFace(ctx context.Context, data []byte) (string, error) {
	c, err := png.DecodeConfig(bytes.NewReader(data))
	if err != nil {
		return "", fmt.Errorf("the picture is no PNG: %w: %w", err, core.ErrInvalid)
	}
	if c.Width != c.Height || c.Width > maxFaceSide {
		return "", fmt.Errorf("the picture has %d×%d pixels; it has to be a square of %d at most: %w", c.Width, c.Height, maxFaceSide, core.ErrInvalid)
	}
	img, err := png.Decode(bytes.NewReader(data))
	if err != nil {
		return "", fmt.Errorf("the picture is damaged: %w: %w", err, core.ErrInvalid)
	}
	var clean bytes.Buffer
	if err := png.Encode(&clean, img); err != nil {
		return "", err
	}
	sum := sha256.Sum256(clean.Bytes())
	face := hex.EncodeToString(sum[:])
	return face, core.Commit(ctx, s.tx, s.pub, func(ctx context.Context) error {
		core.OutboxFrom(ctx).Publish(core.LiveEvent{Kind: core.LiveConfigUpdated})
		return s.store.PutFace(ctx, face, clean.Bytes())
	})
}

// OwnFaceList names the uploaded pictures, the newest last.
func (s *Service) OwnFaceList(ctx context.Context) ([]string, error) { return s.store.ListFaces(ctx) }

// RemoveFace deletes an uploaded picture for good. Personas that have it
// show their emoji from then on, and so may their old posts in Slack.
func (s *Service) RemoveFace(ctx context.Context, face string) error {
	return core.Commit(ctx, s.tx, s.pub, func(ctx context.Context) error {
		core.OutboxFrom(ctx).Publish(core.LiveEvent{Kind: core.LiveConfigUpdated})
		return s.store.DeleteFace(ctx, face)
	})
}

// FacePNG is an uploaded picture.
func (s *Service) FacePNG(ctx context.Context, face string) ([]byte, error) {
	return s.store.GetFace(ctx, face)
}

// checkFace reports whether there is such a face.
func (s *Service) checkFace(ctx context.Context, face string) error {
	if face == "" || slices.Contains(Faces, face) {
		return nil
	}
	if OwnFace(face) {
		if _, err := s.store.GetFace(ctx, face); !errors.Is(err, core.ErrNotFound) {
			return err
		}
	}
	return fmt.Errorf("no face %q: %w", face, core.ErrInvalid)
}
