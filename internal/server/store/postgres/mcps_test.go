//go:build integration

package postgres_test

import (
	"context"
	"encoding/json"
	"errors"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/bitbyone/uniflow/internal/server/core"
	"github.com/bitbyone/uniflow/internal/server/core/config"
	"github.com/bitbyone/uniflow/internal/server/core/mcps"
	"github.com/bitbyone/uniflow/internal/server/core/projects"
	"github.com/bitbyone/uniflow/internal/server/core/runs"
	"github.com/bitbyone/uniflow/internal/server/core/tasks"
	"github.com/bitbyone/uniflow/internal/server/store/postgres"
)

func TestMCPServersAreKeptWithTheirSecretSealed(t *testing.T) {
	ctx := context.Background()
	st := open(t, ctx)
	must(t, st.UpsertPersona(ctx, config.Persona{Name: "engineer", DisplayName: "Engineer", Agent: "claude", PromptTemplate: "{{.Task}}"}))
	p := projects.Project{Name: "web", Env: "dev", Persona: "engineer"}
	must(t, st.CreateProject(ctx, &p))
	task := tasks.Task{ProjectID: p.ID, Title: "x", State: tasks.StateDone, Lead: "engineer"}
	must(t, st.CreateTask(ctx, &task))
	run := runs.Run{TaskID: task.ID, Persona: "engineer", Agent: "claude", Env: "dev", State: runs.StateQueued}
	must(t, st.CreateRun(ctx, &run))

	srv := mcps.Server{ProjectID: p.ID, Name: "tracker", URL: "https://x/mcp", Auth: mcps.Header, Header: "X-Key", CheckedAt: time.Now()}
	must(t, st.CreateMCPServer(ctx, &srv))
	again := srv
	if err := st.CreateMCPServer(ctx, &again); !errors.Is(err, core.ErrConflict) {
		t.Fatalf("the same name twice: %v", err)
	}
	must(t, st.PutMCPSecret(ctx, srv.ID, "the token"))
	var raw string
	must(t, postgres.Raw(st, ctx, `SELECT secret FROM mcp_servers`, &raw))
	if secret, err := st.MCPSecret(ctx, srv.ID); err != nil || secret != "the token" || raw == "" || strings.Contains(raw, "the token") {
		t.Fatalf("the secret is not sealed, or not itself: %v", err)
	}
	tool := func(name string) mcps.Tool {
		return mcps.Tool{Offer: mcps.Offer{Name: name, InputSchema: json.RawMessage(`{"type":"object"}`)}, Hash: "h", Allowed: "h", Was: "was", Decided: true}
	}
	must(t, st.PutMCPTools(ctx, srv.ID, []mcps.Tool{tool("z"), tool("a")}))
	must(t, st.PutMCPTools(ctx, srv.ID, []mcps.Tool{tool("z"), tool("b")}))
	srv.ProjectID, srv.Name = 0, "issues"
	must(t, st.UpdateMCPServer(ctx, srv))

	srvs, err := st.ListMCPServers(ctx)
	must(t, err)
	if len(srvs) != 1 || srvs[0].Name != "issues" || srvs[0].ProjectID != 0 || !srvs[0].HasSecret || len(srvs[0].Tools) != 2 ||
		srvs[0].Tools[0].Name != "z" || !srvs[0].Tools[1].Usable() || srvs[0].Tools[1].Was != "was" {
		t.Fatalf("servers %+v", srvs)
	}

	a := mcps.Assignment{ServerID: srv.ID, Persona: "engineer"}
	must(t, st.PutMCPAssignment(ctx, &a))
	b := mcps.Assignment{ServerID: srv.ID, Persona: "engineer"}
	must(t, st.PutMCPAssignment(ctx, &b))
	if a.ID != b.ID {
		t.Fatalf("the same assignment twice: %d, %d", a.ID, b.ID)
	}
	tools := func() []string {
		as, err := st.ListMCPAssignments(ctx)
		must(t, err)
		return as[0].Tools
	}
	if tools() != nil {
		t.Fatalf("one that gives every tool: %v", tools())
	}
	b.Tools = []string{"z", "b"}
	must(t, st.PutMCPAssignment(ctx, &b))
	must(t, st.PutMCPTools(ctx, srv.ID, []mcps.Tool{tool("b"), tool("z"), tool("new")}))
	if got := tools(); !slices.Equal(got, []string{"b", "z"}) {
		t.Fatalf("a look at the server changed what is given: %v", got)
	}
	must(t, st.PutMCPTools(ctx, srv.ID, []mcps.Tool{tool("new")}))
	if got := tools(); got == nil || len(got) != 0 {
		t.Fatalf("one whose tools are gone gives %v", got)
	}
	must(t, st.PutRunMCP(ctx, run.ID, []mcps.Given{{ServerID: srv.ID, Name: "issues", Tools: []string{"z"}}}))
	must(t, st.DeleteMCPServer(ctx, srv.ID))
	given, err := st.ListRunMCP(ctx, run.ID)
	must(t, err)
	if len(given) != 1 || given[0].ServerID != 0 || given[0].Name != "issues" || !slices.Equal(given[0].Tools, []string{"z"}) {
		t.Fatalf("given %+v", given)
	}
	if as, _ := st.ListMCPAssignments(ctx); len(as) != 0 {
		t.Fatalf("assignments of a server that is gone: %+v", as)
	}
}
