package api

import (
	"fmt"
	"io"
	"net/http"
	"strings"

	"github.com/bitbyone/uniflow/internal/server/core"
	"github.com/bitbyone/uniflow/internal/server/core/config"
)

// faceRoutes are of the pictures the person uploads for personas. They are
// served outside /api, at a path the internet may be let to.
func (a *API) faceRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/faces", handle(func(r *http.Request) (any, error) {
		data, err := io.ReadAll(http.MaxBytesReader(nil, r.Body, config.MaxFace))
		if err != nil {
			return nil, fmt.Errorf("the picture: %w: %w", err, core.ErrInvalid)
		}
		face, err := a.Config.UploadFace(r.Context(), data)
		return map[string]string{"face": face}, err
	}))
	mux.HandleFunc("GET /api/faces", handle(func(r *http.Request) (any, error) {
		faces, err := a.Config.OwnFaceList(r.Context())
		return append([]string{}, faces...), err
	}))
	mux.HandleFunc("DELETE /api/faces/{face}", handle(func(r *http.Request) (any, error) {
		return nil, a.Config.RemoveFace(r.Context(), r.PathValue("face"))
	}))
	mux.HandleFunc("GET "+config.OwnFaces+"{file}", a.face)
	// Nothing else is there, not even the SPA.
	mux.HandleFunc(config.OwnFaces, http.NotFound)
	mux.HandleFunc(strings.TrimSuffix(config.OwnFaces, "/"), http.NotFound)
}

func (a *API) face(w http.ResponseWriter, r *http.Request) {
	png, err := a.Config.FacePNG(r.Context(), strings.TrimSuffix(r.PathValue("file"), ".png"))
	if err != nil {
		fail(w, err)
		return
	}
	w.Header().Set("Content-Type", "image/png")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
	_, _ = w.Write(png)
}
