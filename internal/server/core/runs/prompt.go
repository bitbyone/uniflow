package runs

import (
	"fmt"
	"strings"
	"text/template"

	"github.com/bitbyone/uniflow/internal/server/core/config"
	"github.com/bitbyone/uniflow/internal/server/core/projects"
	"github.com/bitbyone/uniflow/internal/server/core/tasks"
)

// promptData is what a persona's prompt template can use.
type promptData struct {
	Task     tasks.Task
	Project  projects.Project
	Persona  config.Persona
	Thread   string
	JobToken string
}

func renderPrompt(d promptData) (string, error) {
	t, err := template.New(d.Persona.Name).Option("missingkey=error").Parse(d.Persona.PromptTemplate)
	if err != nil {
		return "", fmt.Errorf("persona %s template: %w", d.Persona.Name, err)
	}
	var b strings.Builder
	if err := t.Execute(&b, d); err != nil {
		return "", fmt.Errorf("persona %s template: %w", d.Persona.Name, err)
	}
	return b.String(), nil
}

// transcript is the thread as an agent reads it.
func transcript(ms []tasks.Message) string {
	var b strings.Builder
	for _, m := range ms {
		text := strings.TrimSpace(m.Text)
		if m.AttachmentID != nil {
			text += " [image]"
		}
		to := ""
		switch {
		case m.Kind == tasks.KindHandoff:
			to = " → " + m.To + " (handing work over)"
		case m.Kind == tasks.KindResult:
			to = " → " + m.To + " (what came of it)"
		case m.To != "":
			to = " → " + m.To
		}
		fmt.Fprintf(&b, "%s (%s)%s: %s\n", m.Author.DisplayName, m.Author.Kind, to, text)
	}
	return strings.TrimRight(b.String(), "\n")
}
