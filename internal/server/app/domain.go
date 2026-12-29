// Package app wires uniflow's control plane together: the domain slices,
// the stores, the adapters, and their lifecycle.
package app

import (
	"context"
	"log/slog"

	"github.com/bitbyone/uniflow/internal/server/core"
	"github.com/bitbyone/uniflow/internal/server/core/blocks"
	"github.com/bitbyone/uniflow/internal/server/core/config"
	"github.com/bitbyone/uniflow/internal/server/core/fleet"
	"github.com/bitbyone/uniflow/internal/server/core/knowledge"
	"github.com/bitbyone/uniflow/internal/server/core/mcps"
	"github.com/bitbyone/uniflow/internal/server/core/plans"
	"github.com/bitbyone/uniflow/internal/server/core/projects"
	"github.com/bitbyone/uniflow/internal/server/core/runs"
	"github.com/bitbyone/uniflow/internal/server/core/threads"
)

// Store holds uniflow's configuration and state in one database, so that
// one transaction changes both: postgres, or memstore in tests.
type Store interface {
	core.TxRunner
	config.Store
	projects.Store
	fleet.Store
	fleet.TokenStore
	threads.Store
	runs.Store
	plans.Store
	knowledge.Store
	blocks.Store
	mcps.Store
}

// Domain is the slices, wired to each other.
type Domain struct {
	Config    *config.Service
	Projects  *projects.Service
	Fleet     *fleet.Service
	Threads   *threads.Service
	Plans     *plans.Service
	Knowledge *knowledge.Service
	MCPs      *mcps.Service
	Blocks    *blocks.Service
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
		Fleet:     fleet.NewService(st, st, st, pub, w),
		Threads:   threads.NewService(st, st, pub),
		Knowledge: knowledge.NewService(st, st, pub, repos, log),
		MCPs:      mcps.NewService(st, st, pub, servers, log),
	}
	d.Projects = projects.NewService(st, st, pub, d.Config)
	d.Blocks = blocks.NewService(blocks.Deps{Store: st, Tx: st, Pub: pub, Config: d.Config, Projects: d.Projects, Knowledge: d.Knowledge, MCPs: d.MCPs})
	d.Knowledge.SetMentions(d.Blocks)
	d.Plans = plans.NewService(st, st, pub, d.Config, d.Projects, d.Fleet, d.Threads)
	d.Runs = runs.NewService(runs.Deps{
		Store: st, Tx: st, Pub: pub, Gateway: w, Renderer: r,
		Threads: d.Threads, Projects: d.Projects, Config: d.Config, Fleet: d.Fleet, Plans: d.Plans, Knowledge: d.Knowledge, MCPs: d.MCPs, Blocks: d.Blocks, Log: log,
	})
	d.Threads.SetHooks(d.Runs)
	return d
}

// EnsureDefaults seeds an empty database with the default persona and
// what it is told.
func (d *Domain) EnsureDefaults(ctx context.Context) error {
	made, err := d.Config.EnsureDefaults(ctx)
	if err != nil || !made {
		return err
	}
	return d.Blocks.Seed(ctx, config.DefaultPersona().Name, "Role", config.DefaultRole)
}
