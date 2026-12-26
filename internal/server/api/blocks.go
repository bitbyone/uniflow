package api

import (
	"fmt"
	"net/http"
	"strconv"

	"github.com/bitbyone/uniflow/internal/server/core"
	"github.com/bitbyone/uniflow/internal/server/core/blocks"
)

// blockRoutes are what personas are told and given (ADR 0028).
func (a *API) blockRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/blocks", handle(func(r *http.Request) (any, error) { return a.Blocks.Layout(r.Context()) }))
	mux.HandleFunc("POST /api/blocks/change", handle(func(r *http.Request) (any, error) {
		var ch blocks.Change
		if err := decode(r, &ch); err != nil {
			return nil, err
		}
		made, err := a.Blocks.Apply(r.Context(), ch)
		out := map[string]int64{}
		for k, v := range made {
			out[strconv.FormatInt(k, 10)] = v
		}
		return map[string]any{"made": out}, err
	}))
	mux.HandleFunc("POST /api/blocks/{id}/share", byID(func(r *http.Request, id int64) (any, error) {
		return nil, a.Blocks.Share(r.Context(), id)
	}))
	// What every persona gets in every project.
	mux.HandleFunc("GET /api/blocks/agents", handle(func(r *http.Request) (any, error) { return a.Runs.Agents(r.Context()) }))
	mux.HandleFunc("GET /api/blocks/{id}/reach", byID(func(r *http.Request, id int64) (any, error) {
		return a.Blocks.Reach(r.Context(), id)
	}))
	// What a level gives: the company's with neither, a persona's, a
	// project's, or a persona's in a project.
	mux.HandleFunc("GET /api/blocks/preview", handle(func(r *http.Request) (any, error) {
		var project int64
		if v := r.URL.Query().Get("project"); v != "" {
			var err error
			if project, err = strconv.ParseInt(v, 10, 64); err != nil {
				return nil, fmt.Errorf("project %q: %w", v, core.ErrInvalid)
			}
		}
		return a.Runs.Preview(r.Context(), project, r.URL.Query().Get("persona"))
	}))
}
