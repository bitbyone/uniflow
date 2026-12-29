package files_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/bitbyone/uniflow/internal/server/store/files"
	"github.com/bitbyone/uniflow/internal/server/store/sealed"
)

func TestTheFilesOfAnEarlierUniflowAreReadToImport(t *testing.T) {
	dir := t.TempDir()
	box, err := sealed.Load(dir)
	must(t, err)
	write(t, dir, "personas.yaml", "- name: engineer\n  display_name: Engineer\n  agent: claude\n  prompt_template: \"{{.Thread}}\"\n")
	write(t, dir, "projects.yaml", "next_id: 4\nprojects:\n  - id: 3\n    name: web\n    env: dev\n    persona: engineer\n"+
		"    team: [architect]\n    flows:\n      - name: review\n        source: \"name: review\\n\"\n    default_flow: review\n")
	write(t, dir, "workers.yaml", "- id: box\n  approved: true\n  secret_hash: h\n  settings:\n    runner: unibox\n    slots: 2\n")
	write(t, dir, "settings.yaml", "slack:\n  enabled: true\n  bot_token: xoxb-1\nkroki_url: http://kroki\n")
	write(t, dir, "tokens.yaml", "- service: github\n  env: dev\n  value: "+box.Seal("ghp_secret")+"\n  version: v1\n")

	c, ok, err := files.Read(dir, box)
	must(t, err)

	if !ok || len(c.Personas) != 1 || c.Personas[0].PromptTemplate != "{{.Thread}}" || c.Personas[0].Agent != "claude" {
		t.Fatalf("personas %+v", c.Personas)
	}
	p := c.Projects[0]
	if p.ID != 3 || c.NextProjectID != 4 || p.Team[0] != "architect" || p.Flows[0].Source != "name: review\n" || p.DefaultFlow != "review" {
		t.Fatalf("project %+v, next %d", p, c.NextProjectID)
	}
	if w := c.Workers[0]; !w.Approved || w.SecretHash != "h" || w.Settings.Slots != 2 {
		t.Fatalf("worker %+v", w)
	}
	if c.Settings.Slack.BotToken != "xoxb-1" || c.Settings.KrokiURL != "http://kroki" {
		t.Fatalf("settings %+v", c.Settings)
	}
	if c.Tokens[0].Value != "ghp_secret" || c.Tokens[0].Key() != "github@dev" {
		t.Fatalf("token %+v", c.Tokens[0].Token)
	}

	must(t, files.PutAside(dir))
	if _, ok, _ := files.Read(dir, box); ok {
		t.Fatal("the files are read again")
	}
	if _, err := os.Stat(filepath.Join(dir, "projects.yaml"+files.Imported)); err != nil {
		t.Fatal(err)
	}
}

func TestADirectoryWithoutTheFilesHoldsNothing(t *testing.T) {
	dir := t.TempDir()
	box, err := sealed.Load(dir)
	must(t, err)
	if _, ok, err := files.Read(dir, box); ok || err != nil {
		t.Fatalf("ok %v, err %v", ok, err)
	}
}

func write(t *testing.T, dir, name, text string) {
	t.Helper()
	must(t, os.WriteFile(filepath.Join(dir, name), []byte(text), 0o600))
}

func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}
