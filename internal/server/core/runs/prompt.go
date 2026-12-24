package runs

import (
	"fmt"
	"strings"
	"text/template"

	"github.com/bitbyone/uniflow/internal/server/core"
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

// Part is a part of a run's prompt: what it is about, and its text. A
// prompt is its parts one after another.
type Part struct {
	Kind PartKind `json:"kind"`
	Text string   `json:"text"`
	// Tokens are about what it takes.
	Tokens int64 `json:"tokens"`
}

type PartKind string

const (
	// PartInstructions is the persona's template, filled in.
	PartInstructions PartKind = "instructions"
	// PartProject is what the persona is told only in the project.
	PartProject  PartKind = "project"
	PartTask     PartKind = "task"
	PartThread   PartKind = "thread"
	PartWork     PartKind = "work"
	PartTeam     PartKind = "team"
	PartOperator PartKind = "operator"
	PartStep     PartKind = "step"
	PartSkills   PartKind = "skills"
	PartDocs     PartKind = "docs"
	PartMCP      PartKind = "mcp"
)

func part(kind PartKind, text string) Part {
	return Part{Kind: kind, Text: text, Tokens: core.Tokens(text)}
}

// renderPrompt is the persona's template filled in, what it is told only
// in the project, and what a run needs that the template leaves out: the
// task, the conversation, and how to work through uniflow's tools. A
// template may then say only who the persona is.
func renderPrompt(d promptData, inProject string) ([]Part, error) {
	own := strings.TrimRight(d.Persona.PromptTemplate, "\n")
	var out []Part
	add := func(kind PartKind, tpl string) error {
		t, err := template.New(d.Persona.Name).Option("missingkey=error").Parse(tpl)
		if err != nil {
			return fmt.Errorf("persona %s template: %w", d.Persona.Name, err)
		}
		var b strings.Builder
		if err := t.Execute(&b, d); err != nil {
			return fmt.Errorf("persona %s template: %w", d.Persona.Name, err)
		}
		out = append(out, part(kind, b.String()))
		return nil
	}
	if err := add(PartInstructions, own); err != nil {
		return nil, err
	}
	if inProject != "" {
		out = append(out, part(PartProject, "\n\n# In this project\n"+inProject))
	}
	for _, m := range []struct {
		field string
		kind  PartKind
		tpl   string
	}{
		{".Task", PartTask, "You work on task #{{.Task.ID}} of project {{.Project.Name}} in the uniflow software factory.\n\n# The task\n{{.Task.Title}}"},
		{".Thread", PartThread, "# The conversation so far\n{{.Thread}}"},
		{".JobToken", PartWork, config.HowYouWork},
	} {
		if strings.Contains(own, m.field) {
			continue
		}
		if err := add(m.kind, "\n\n"+m.tpl); err != nil {
			return nil, err
		}
	}
	return out, nil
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
