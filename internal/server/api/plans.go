package api

import (
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/bitbyone/uniflow/internal/server/core"
	"github.com/bitbyone/uniflow/internal/server/core/plans"
)

// planRoutes are uniflow's configuration as plans: as it is, checked,
// proposed, and applied or rejected (ADR 0020). A plan an agent proposed
// waits on its question, so it is applied by answering it, and the agent
// hears what came of it.
func (a *API) planRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/state", handle(func(r *http.Request) (any, error) { return a.Plans.State(r.Context()) }))
	mux.HandleFunc("GET /api/plans", handle(func(r *http.Request) (any, error) { return a.Plans.List(r.Context()) }))
	mux.HandleFunc("GET /api/plans/{id}", handle(a.plan))
	mux.HandleFunc("POST /api/plans/check", handle(func(r *http.Request) (any, error) {
		spec, err := planBody(r)
		if err != nil {
			return nil, err
		}
		return a.Plans.Check(r.Context(), spec)
	}))
	mux.HandleFunc("POST /api/plans", handle(func(r *http.Request) (any, error) {
		var in struct {
			Spec json.RawMessage `json:"spec"`
			By   string          `json:"by"`
		}
		if err := decode(r, &in); err != nil {
			return nil, err
		}
		spec, err := plans.Decode(in.Spec)
		if err != nil {
			return nil, err
		}
		p, c, err := a.Plans.Propose(r.Context(), spec, by(in.By), 0, 0)
		if err != nil {
			return nil, err
		}
		return map[string]any{"plan": p, "check": c}, nil
	}))
	mux.HandleFunc("POST /api/plans/{id}/apply", a.decide("Apply", func(r *http.Request, id int64, who string) (plans.Plan, error) {
		return a.Plans.Apply(r.Context(), id, who)
	}))
	mux.HandleFunc("POST /api/plans/{id}/reject", a.decide("Reject", func(r *http.Request, id int64, who string) (plans.Plan, error) {
		return a.Plans.Reject(r.Context(), id, who)
	}))
}

// plan is a plan, and what it would change while it is proposed.
func (a *API) plan(r *http.Request) (any, error) {
	id, err := pathID(r, "id")
	if err != nil {
		return nil, err
	}
	p, err := a.Plans.Get(r.Context(), id)
	if err != nil {
		return nil, err
	}
	out := map[string]any{"plan": p}
	if p.State == plans.StateProposed {
		c, err := a.Plans.Check(r.Context(), p.Spec)
		if err != nil {
			return nil, err
		}
		out["check"] = c
	}
	return out, nil
}

// decide applies or rejects a plan: by answering the question it waits
// on, if an agent proposed it, else at once.
func (a *API) decide(answer string, direct func(r *http.Request, id int64, by string) (plans.Plan, error)) http.HandlerFunc {
	return handle(func(r *http.Request) (any, error) {
		var in struct{ By string }
		id, err := pathID(r, "id")
		if err == nil {
			err = decode(r, &in)
		}
		if err != nil {
			return nil, err
		}
		p, err := a.Plans.Get(r.Context(), id)
		if err != nil {
			return nil, err
		}
		if p.QuestionID == 0 {
			return direct(r, id, by(in.By))
		}
		if err := a.Threads.Answer(r.Context(), p.QuestionID, answer, by(in.By)); err != nil {
			return nil, fmt.Errorf("plan %d: %w", id, err)
		}
		return a.Plans.Get(r.Context(), id)
	})
}

// planBody is a request's body read as a plan.
func planBody(r *http.Request) (plans.Spec, error) {
	var raw json.RawMessage
	if err := json.NewDecoder(http.MaxBytesReader(nil, r.Body, 1<<20)).Decode(&raw); err != nil {
		return plans.Spec{}, fmt.Errorf("request body: %w: %w", err, core.ErrInvalid)
	}
	return plans.Decode(raw)
}
