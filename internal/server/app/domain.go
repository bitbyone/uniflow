// Package app wires uniflow-server together: the domain slices, the store,
// the adapters, and their lifecycle.
package app

import (
	"log/slog"

	"github.com/bitbyone/uniflow/internal/server/core"
	"github.com/bitbyone/uniflow/internal/server/core/config"
	"github.com/bitbyone/uniflow/internal/server/core/fleet"
	"github.com/bitbyone/uniflow/internal/server/core/projects"
	"github.com/bitbyone/uniflow/internal/server/core/runs"
	"github.com/bitbyone/uniflow/internal/server/core/tasks"
)

// Store is everything the domain persists; postgres and memstore both
// are one.
type Store interface {
	core.TxRunner
	config.Store
	projects.Store
	fleet.Store
	tasks.Store
	runs.Store
}

// Domain is the slices, wired to each other.
type Domain struct {
	Config   *config.Service
	Projects *projects.Service
	Fleet    *fleet.Service
	Tasks    *tasks.Service
	Runs     *runs.Service
}

func NewDomain(st Store, pub core.Publisher, gw runs.Gateway, r runs.Renderer, log *slog.Logger) *Domain {
	d := &Domain{
		Config:   config.NewService(st, st, pub),
		Projects: projects.NewService(st, st, pub),
		Fleet:    fleet.NewService(st, st, pub),
		Tasks:    tasks.NewService(st, st, pub),
	}
	d.Runs = runs.NewService(runs.Deps{
		Store: st, Tx: st, Pub: pub, Gateway: gw, Renderer: r,
		Tasks: d.Tasks, Projects: d.Projects, Config: d.Config, Fleet: d.Fleet, Log: log,
	})
	d.Tasks.SetHooks(d.Runs)
	return d
}
