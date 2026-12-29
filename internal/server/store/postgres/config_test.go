//go:build integration

package postgres_test

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/bitbyone/uniflow/internal/server/core/blocks"

	"github.com/bitbyone/uniflow/internal/protocol"
	"github.com/bitbyone/uniflow/internal/server/core"
	"github.com/bitbyone/uniflow/internal/server/core/config"
	"github.com/bitbyone/uniflow/internal/server/core/fleet"
	"github.com/bitbyone/uniflow/internal/server/core/projects"
	"github.com/bitbyone/uniflow/internal/server/core/runs"
	"github.com/bitbyone/uniflow/internal/server/core/threads"
	"github.com/bitbyone/uniflow/internal/server/store/postgres"
)

func TestTheConfigurationIsKeptWithItsPartsInOrder(t *testing.T) {
	ctx := context.Background()
	st := open(t, ctx)
	for _, name := range []string{"engineer", "architect", "reviewer"} {
		must(t, st.UpsertPersona(ctx, config.Persona{Name: name, DisplayName: name, Face: name, Agent: "claude"}))
	}
	if one, err := st.GetPersona(ctx, "architect"); err != nil || one.Face != "architect" || one.Agent != "claude" {
		t.Fatalf("persona %+v, %v", one, err)
	}
	own := strings.Repeat("a", 64)
	reviewer := config.Persona{Name: "reviewer", DisplayName: "reviewer", Face: own, Agent: "claude"}
	if err := st.UpsertPersona(ctx, reviewer); err == nil {
		t.Fatal("a persona has a face never uploaded")
	}
	must(t, st.PutFace(ctx, own, []byte("png")))
	must(t, st.PutFace(ctx, own, []byte("png")))
	must(t, st.UpsertPersona(ctx, reviewer))
	if one, err := st.GetPersona(ctx, "reviewer"); err != nil || one.Face != own {
		t.Fatalf("persona %+v, %v", one, err)
	}
	if png, err := st.GetFace(ctx, own); err != nil || string(png) != "png" {
		t.Fatalf("face %q, %v", png, err)
	}
	must(t, st.DeleteFace(ctx, own))
	if one, err := st.GetPersona(ctx, "reviewer"); err != nil || one.Face != "" {
		t.Fatalf("its face was deleted: %+v, %v", one, err)
	}
	if faces, err := st.ListFaces(ctx); err != nil || len(faces) != 0 {
		t.Fatalf("faces %v, %v", faces, err)
	}
	app := config.SlackApp{Persona: "reviewer", AppID: "A1", AppToken: "xapp-1", BotToken: "xoxb-1", BotUser: "U1", Name: "Reviewer"}
	must(t, st.PutSlackApp(ctx, config.SlackApp{Persona: "reviewer", AppID: "A1", AppToken: "xapp-1"}))
	must(t, st.PutSlackApp(ctx, app))
	if apps, err := st.ListSlackApps(ctx); err != nil || len(apps) != 1 || apps[0] != app {
		t.Fatalf("apps %+v, %v", apps, err)
	}
	must(t, st.DeleteSlackApp(ctx, "reviewer"))
	reviewer.Face = "reviewer"
	must(t, st.UpsertPersona(ctx, reviewer))
	if one, err := st.GetPersona(ctx, "reviewer"); err != nil || one.Face != "reviewer" {
		t.Fatalf("persona %+v, %v", one, err)
	}
	p := projects.Project{Name: "web", Env: "dev", Persona: "engineer", SlackChannel: "C1",
		Repos:       []projects.Repo{{URL: "https://x/b.git", BaseBranch: "main"}, {URL: "https://x/a.git"}},
		Team:        []string{"reviewer", "engineer", "architect"},
		Flows:       []projects.Flow{{Name: "review", Source: "# kept\nname: review\n"}, {Name: "build", Source: "name: build\n"}},
		DefaultFlow: "review"}
	must(t, st.CreateProject(ctx, &p))
	must(t, st.UpsertWorker(ctx, fleet.Worker{ID: "box", Approved: true, SecretHash: "h", Settings: fleet.DefaultSettings()}))

	got, err := st.ProjectBySlackChannel(ctx, "C1")
	must(t, err)

	if got.ID != p.ID || got.DefaultFlow != "review" || got.Repos[0].URL != "https://x/b.git" || got.Repos[1].BaseBranch != "" {
		t.Fatalf("project %+v", got)
	}
	if strings.Join(got.Team, ",") != "reviewer,architect" || got.Flows[0].Source != "# kept\nname: review\n" || got.Flows[1].Name != "build" {
		t.Fatalf("team %v, flows %+v", got.Team, got.Flows)
	}
	got.Team, got.Flows, got.DefaultFlow, got.SlackChannel = []string{"architect"}, nil, "", ""
	must(t, st.UpdateProject(ctx, got))
	again, _ := st.GetProject(ctx, p.ID)
	if len(again.Team) != 1 || len(again.Flows) != 0 || again.SlackChannel != "" || len(again.Repos) != 2 {
		t.Fatalf("updated %+v", again)
	}
	w, err := st.GetWorker(ctx, "box")
	must(t, err)
	if w.Settings != fleet.DefaultSettings() || !w.Approved {
		t.Fatalf("worker %+v", w)
	}
}

func TestTheDatabaseRefusesWhatTheConfigurationDoesNotHave(t *testing.T) {
	ctx := context.Background()
	st := open(t, ctx)
	must(t, st.UpsertPersona(ctx, config.DefaultPersona()))
	a := projects.Project{Name: "a", Env: "dev", Persona: "engineer", SlackChannel: "C1"}
	must(t, st.CreateProject(ctx, &a))

	b := blocks.Block{Kind: blocks.Text, Name: "x"}
	must(t, st.CreateBlock(ctx, &b))
	for what, err := range map[string]error{
		"a lead that is no persona":  st.CreateProject(ctx, &projects.Project{Name: "b", Env: "dev", Persona: "nobody"}),
		"a name taken":               st.CreateProject(ctx, &projects.Project{Name: "a", Env: "dev", Persona: "engineer"}),
		"a channel taken":            st.CreateProject(ctx, &projects.Project{Name: "c", Env: "dev", Persona: "engineer", SlackChannel: "C1"}),
		"a default flow it lacks":    st.UpdateProject(ctx, projects.Project{ID: a.ID, Name: "a", Env: "dev", Persona: "engineer", DefaultFlow: "nope"}),
		"a list of nobody":           st.PutList(ctx, blocks.List{Level: blocks.Level{Persona: "nobody"}, Blocks: []int64{b.ID}}),
		"a thread of no project":     st.CreateThread(ctx, &threads.Thread{ProjectID: 99, Title: "x", State: threads.StateQueued}),
		"a run of a persona not had": st.CreateRun(ctx, &runs.Run{ThreadID: thread(t, st, a.ID), Persona: "nobody", State: runs.StateQueued}),
	} {
		if err == nil {
			t.Errorf("%s was kept", what)
		}
		if what != "a thread of no project" && what != "a run of a persona not had" && !errors.Is(err, core.ErrConflict) && !errors.Is(err, core.ErrInvalid) {
			t.Errorf("%s: %v, neither conflict nor invalid", what, err)
		}
	}
}

func TestSecretsAreSealedInTheDatabase(t *testing.T) {
	ctx := context.Background()
	st := open(t, ctx)
	must(t, st.SaveSettings(ctx, config.Settings{Slack: config.Slack{Enabled: true, AppToken: "xapp-1", BotToken: "xoxb-1", UserToken: "xoxp-1"}, KrokiURL: "http://k", PublicURL: "https://p"}))
	must(t, st.PutToken(ctx, fleet.Token{Token: protocol.Token{Service: "github", Env: "dev"}, Value: "ghp_secret", Version: "v1"}))
	must(t, st.PutToken(ctx, fleet.Token{Token: protocol.Token{Service: "copilot"}, Value: "github_pat_x", Version: "v1"}))

	var app, bot, gh string
	must(t, st.InTx(ctx, func(ctx context.Context) error {
		return postgres.Raw(st, ctx, `SELECT s.slack_app_token, s.slack_bot_token, t.value FROM settings s, tokens t WHERE t.service = 'github'`, &app, &bot, &gh)
	}))
	for _, v := range []string{app, bot, gh} {
		if !strings.HasPrefix(v, "v1:") || strings.Contains(v, "secret") || strings.Contains(v, "xoxb") {
			t.Fatalf("kept in the clear: %q", v)
		}
	}
	s, err := st.GetSettings(ctx)
	must(t, err)
	ts, err := st.ListTokens(ctx)
	must(t, err)
	if s.Slack.AppToken != "xapp-1" || s.Slack.BotToken != "xoxb-1" || s.Slack.UserToken != "xoxp-1" || s.PublicURL != "https://p" || len(ts) != 2 || ts[0].Value != "github_pat_x" || ts[1].Value != "ghp_secret" {
		t.Fatalf("settings %+v, tokens %+v", s.Slack.Enabled, len(ts))
	}
	must(t, st.DeleteToken(ctx, protocol.Token{Service: "github", Env: "dev"}))
	if ts, _ := st.ListTokens(ctx); len(ts) != 1 {
		t.Fatalf("%d tokens", len(ts))
	}
}

// An earlier uniflow's configuration files are imported as the database
// migrates, before its state is made to refer to them.
func TestTheConfigurationOfFilesIsImportedUnderTheStateThatReferredToIt(t *testing.T) {
	ctx := context.Background()
	created := time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)
	st := openWith(t, ctx, postgres.Options{Import: func(ctx context.Context, st *postgres.Store) error {
		// The state as it was before: tasks of project 3, no lead.
		if err := postgres.Raw(st, ctx, `INSERT INTO tasks (project_id, title, state, lead) VALUES (3, 'old', 'done', '') RETURNING id`, new(int64)); err != nil {
			return err
		}
		return st.Restore(ctx, postgres.Configuration{
			Personas:      []config.Persona{config.DefaultPersona()},
			Instructions:  map[string]string{"engineer": "You are {{.Persona.DisplayName}}.\n"},
			Projects:      []projects.Project{{ID: 3, Name: "web", Env: "dev", Persona: "engineer", CreatedAt: created}},
			NextProjectID: 5,
			Workers:       []fleet.Worker{{ID: "box", Approved: true, SecretHash: "h", Settings: fleet.DefaultSettings()}},
		})
	}})

	ts, err := st.ListThreads(ctx, threads.Filter{ProjectID: 3})
	must(t, err)
	if len(ts) != 1 || ts[0].Lead != "" {
		t.Fatalf("threads %+v", ts)
	}
	p, err := st.GetProject(ctx, 3)
	must(t, err)
	if !p.CreatedAt.Equal(created) {
		t.Fatalf("project %+v", p)
	}
	next := projects.Project{Name: "api", Env: "dev", Persona: "engineer"}
	must(t, st.CreateProject(ctx, &next))
	if next.ID != 5 {
		t.Fatalf("a new project took id %d", next.ID)
	}
	// The persona's template is the first block of its list.
	bs, err := st.ListBlocks(ctx)
	must(t, err)
	ls, err := st.ListLists(ctx)
	must(t, err)
	if len(bs) != 1 || bs[0].Text != "You are Engineer." || len(ls) != 1 || ls[0].Persona != "engineer" || ls[0].Blocks[0] != bs[0].ID {
		t.Fatalf("blocks %+v, lists %+v", bs, ls)
	}
}

func thread(t *testing.T, st *postgres.Store, projectID int64) int64 {
	t.Helper()
	x := threads.Thread{ProjectID: projectID, Title: "x", State: threads.StateQueued}
	must(t, st.CreateThread(context.Background(), &x))
	return x.ID
}

func TestOnlyChangedTextsAreKept(t *testing.T) {
	ctx := context.Background()
	st := open(t, ctx)
	must(t, st.PutText(ctx, config.TextWork, "One"))
	must(t, st.PutText(ctx, config.TextWork, "Two"))
	must(t, st.PutText(ctx, config.TextCompany, ""))

	got, err := st.ListTexts(ctx)
	must(t, err)
	if len(got) != 2 || got[0].Key != config.TextCompany || got[1].Text != "Two" || got[1].UpdatedAt.IsZero() {
		t.Fatalf("texts %+v", got)
	}
	must(t, st.DeleteText(ctx, config.TextWork))
	if got, err = st.ListTexts(ctx); err != nil || len(got) != 1 {
		t.Fatalf("after the reset %+v, %v", got, err)
	}
}

func TestTheDatabaseKeepsCompanyAgentsOutOfProjects(t *testing.T) {
	ctx := context.Background()
	st := open(t, ctx)
	must(t, st.UpsertPersona(ctx, config.Persona{Name: "engineer", DisplayName: "Engineer", Agent: "claude"}))
	must(t, st.UpsertPersona(ctx, config.Persona{Name: "chief", DisplayName: "Chief", Agent: "claude", Company: true}))
	must(t, st.UpsertPersona(ctx, config.Persona{Name: "product", DisplayName: "Product", Agent: "claude", Company: true}))
	room := projects.Project{Name: "all-hands", Env: "dev", Persona: "chief", Team: []string{"product"}, Room: true}
	must(t, st.CreateProject(ctx, &room))
	if got, err := st.GetProject(ctx, room.ID); err != nil || !got.Room || strings.Join(got.Team, ",") != "product" {
		t.Fatalf("room %+v, %v", got, err)
	}
	for _, p := range []projects.Project{
		{Name: "a", Env: "dev", Persona: "chief"},
		{Name: "b", Env: "dev", Persona: "engineer", Team: []string{"chief"}},
		{Name: "c", Env: "dev", Persona: "engineer", Room: true},
	} {
		if err := st.CreateProject(ctx, &p); !errors.Is(err, core.ErrInvalid) {
			t.Errorf("%s: %v", p.Name, err)
		}
	}
	first := threads.Thread{ProjectID: room.ID, Title: "ask", State: threads.StateQueued}
	must(t, st.CreateThread(ctx, &first))
	second := threads.Thread{ProjectID: room.ID, Title: "do", State: threads.StateQueued, FromThread: first.ID}
	must(t, st.CreateThread(ctx, &second))
	if got, err := st.GetThread(ctx, second.ID); err != nil || got.FromThread != first.ID {
		t.Fatalf("thread %+v, %v", got, err)
	}
	must(t, st.SetApprovers(ctx, []config.Approver{{SlackUser: "U1", Name: "Jan"}}))
	must(t, st.SetApprovers(ctx, []config.Approver{{SlackUser: "U2", Name: "Eva"}}))
	if got, err := st.ListApprovers(ctx); err != nil || len(got) != 1 || got[0].Name != "Eva" {
		t.Fatalf("approvers %+v, %v", got, err)
	}
}
