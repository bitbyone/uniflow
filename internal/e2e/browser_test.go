//go:build browser

package e2e

import (
	"io"
	"io/fs"
	"log/slog"
	"net/http/httptest"
	"os"
	"os/exec"
	"testing"

	"github.com/bitbyone/uniflow/internal/server/app"
	"github.com/bitbyone/uniflow/internal/server/core/config"
	"github.com/bitbyone/uniflow/internal/server/core/projects"
	"github.com/bitbyone/uniflow/internal/server/store/memstore"
	"github.com/bitbyone/uniflow/web"
)

// TestTheWebUI runs web/test in browsers, on the built SPA and a server on
// the in-memory store: a new one for each, as the tests change what is
// there.
func TestTheWebUI(t *testing.T) {
	if _, err := fs.Stat(web.Dist(), "index.html"); err != nil {
		t.Fatal("the SPA is not built: make web")
	}
	for _, browser := range []string{"desktop", "phone"} {
		t.Run(browser, func(t *testing.T) {
			srv, err := app.New(t.Context(), memstore.New(), web.Dist(), slog.New(slog.NewTextHandler(io.Discard, nil)))
			if err != nil {
				t.Fatal(err)
			}
			populate(t, srv.Domain)
			at := httptest.NewServer(srv.Handler)
			// Not Close, which waits for the pages' event streams.
			defer at.CloseClientConnections()

			cmd := exec.CommandContext(t.Context(), "pnpm", "exec", "playwright", "test", "--project", browser)
			cmd.Dir = "../../web"
			cmd.Env = append(os.Environ(), "UNIFLOW_URL="+at.URL)
			cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
			if err := cmd.Run(); err != nil {
				t.Fatal(err)
			}
		})
	}
}

// populate makes the company the tests know: a project with its engineer,
// and a room with its chief.
func populate(t *testing.T, d *app.Domain) {
	t.Helper()
	if _, err := d.Config.SavePersona(t.Context(), config.Persona{Name: "chief", DisplayName: "Chief", Agent: "claude", Face: "chief", Icon: ":compass:", Company: true}); err != nil {
		t.Fatal(err)
	}
	for _, p := range []projects.Project{
		{Name: "shop", Env: "dev", Persona: "engineer", Repos: []projects.Repo{{URL: "https://example.com/shop.git", BaseBranch: "main"}}},
		{Name: "all-hands", Env: "dev", Persona: "chief", Room: true},
	} {
		if _, err := d.Projects.Save(t.Context(), p); err != nil {
			t.Fatal(err)
		}
	}
}
