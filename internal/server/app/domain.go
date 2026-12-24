// Package app wires uniflow's control plane together: the domain slices,
// the stores, the adapters, and their lifecycle.
package app

import (
	"log/slog"

	"github.com/bitbyone/uniflow/internal/server/core"
	"github.com/bitbyone/uniflow/internal/server/core/config"
	"github.com/bitbyone/uniflow/internal/server/core/fleet"
	"github.com/bitbyone/uniflow/internal/server/core/knowledge"
	"github.com/bitbyone/uniflow/internal/server/core/mcps"
	"github.com/bitbyone/uniflow/internal/server/core/plans"
	"github.com/bitbyone/uniflow/internal/server/core/projects"
	"github.com/bitbyone/uniflow/internal/server/core/runs"
	"github.com/bitbyone/uniflow/internal/server/core/tasks"
)

// Store holds uniflow's configuration and state in one database, so that
// one transaction changes both: postgres, or memstore in tests.
type Store interface {
	core.TxRunner
	config.Store
	projects.Store
	fleet.Store
	fleet.TokenStore
	tasks.Store
	runs.Store
	plans.Store
	knowledge.Store
	mcps.Store
}

// Domain is the slices, wired to each other.
type Domain struct {
	Config    *config.Service
	Projects  *projects.Service
	Fleet     *fleet.Service
	Tasks     *tasks.Service
	Plans     *plans.Service
	Knowledge *knowledge.Service
	MCPs      *mcps.Service
	Runs      *runs.Service
}

// Workers is how the domain reaches workers: the hub.
type Workers interface {
	runs.Gateway
	fleet.Link
}

func NewDomain(st Store, pub core.Publisher, w Workers, r runs.Renderer, repos knowledge.Repositories, servers mcps.Client, log *slog.Logger) *Domain {
	d := &Domain{
		Config:    config.NewService(st, st, pub),
		Projects:  projects.NewService(st, st, pub),
		Fleet:     fleet.NewService(st, st, st, pub, w),
		Tasks:     tasks.NewService(st, st, pub),
		Knowledge: knowledge.NewService(st, st, pub, repos, log),
		MCPs:      mcps.NewService(st, st, pub, servers, log),
	}
	d.Plans = plans.NewService(st, st, pub, d.Config, d.Projects, d.Fleet, d.Tasks)
	d.Runs = runs.NewService(runs.Deps{
		Store: st, Tx: st, Pub: pub, Gateway: w, Renderer: r,
		Tasks: d.Tasks, Projects: d.Projects, Config: d.Config, Fleet: d.Fleet, Plans: d.Plans, Knowledge: d.Knowledge, MCPs: d.MCPs, Log: log,
	})
	d.Tasks.SetHooks(d.Runs)
	return d
}
