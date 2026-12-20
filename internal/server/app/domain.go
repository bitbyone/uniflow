// Package app wires uniflow's control plane together: the domain slices,
// the stores, the adapters, and their lifecycle.
package app

import (
	"log/slog"

	"github.com/bitbyone/uniflow/internal/server/core"
	"github.com/bitbyone/uniflow/internal/server/core/config"
	"github.com/bitbyone/uniflow/internal/server/core/fleet"
	"github.com/bitbyone/uniflow/internal/server/core/plans"
	"github.com/bitbyone/uniflow/internal/server/core/projects"
	"github.com/bitbyone/uniflow/internal/server/core/runs"
	"github.com/bitbyone/uniflow/internal/server/core/tasks"
)

// StateStore holds tasks and runs: postgres, or memstore in tests.
type StateStore interface {
	core.TxRunner
	tasks.Store
	runs.Store
	plans.Store
}

// ConfigStore holds configuration: files, or memstore in tests.
type ConfigStore interface {
	core.TxRunner
	config.Store
	projects.Store
	fleet.Store
	fleet.TokenStore
}

// Domain is the slices, wired to each other.
type Domain struct {
	Config   *config.Service
	Projects *projects.Service
	Fleet    *fleet.Service
	Tasks    *tasks.Service
	Plans    *plans.Service
	Runs     *runs.Service
}

// Workers is how the domain reaches workers: the hub.
type Workers interface {
	runs.Gateway
	fleet.Link
}

func NewDomain(state StateStore, cfg ConfigStore, pub core.Publisher, w Workers, r runs.Renderer, log *slog.Logger) *Domain {
	d := &Domain{
		Config:   config.NewService(cfg, cfg, pub),
		Projects: projects.NewService(cfg, cfg, pub),
		Fleet:    fleet.NewService(cfg, cfg, cfg, pub, w),
		Tasks:    tasks.NewService(state, state, pub),
	}
	d.Plans = plans.NewService(state, state, pub, d.Config, d.Projects, d.Fleet, d.Tasks)
	d.Runs = runs.NewService(runs.Deps{
		Store: state, Tx: state, Pub: pub, Gateway: w, Renderer: r,
		Tasks: d.Tasks, Projects: d.Projects, Config: d.Config, Fleet: d.Fleet, Plans: d.Plans, Log: log,
	})
	d.Tasks.SetHooks(d.Runs)
	return d
}
