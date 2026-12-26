package runs

import (
	"fmt"
	"strings"

	"github.com/bitbyone/uniflow/internal/server/core/blocks"
	"github.com/bitbyone/uniflow/internal/server/core/config"
	"github.com/bitbyone/uniflow/internal/server/core/tasks"
)

// Part is a part of a run's prompt: what it is about, and its text. A
// prompt is its parts one after another.
type Part struct {
	Kind PartKind `json:"kind"`
	// Said is the text of uniflow's it was made with, "" for a block.
	Said config.TextKey `json:"said"`
	// Block is the block it is of, its level and the groups it is in.
	Block *blocks.Node `json:"block,omitempty"`
	Text  string       `json:"text"`
	// Tokens are about what it takes.
	Tokens int64 `json:"tokens"`
}

type PartKind string

const (
	// PartBlock is a text, a group's heading or a whole document.
	PartBlock    PartKind = "block"
	PartSkills   PartKind = "skills"
	PartDocs     PartKind = "docs"
	PartMCP      PartKind = "mcp"
	PartTask     PartKind = "task"
	PartThread   PartKind = "thread"
	PartWork     PartKind = "work"
	PartTeam     PartKind = "team"
	PartOperator PartKind = "operator"
	PartStep     PartKind = "step"
)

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
