package runs

import (
	"fmt"
	"strings"

	"github.com/bitbyone/uniflow/internal/server/core/blocks"
	"github.com/bitbyone/uniflow/internal/server/core/config"
	"github.com/bitbyone/uniflow/internal/server/core/threads"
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
	// PartBlock is a text or a group's heading.
	PartBlock   PartKind = "block"
	PartSkills  PartKind = "skills"
	PartDocs    PartKind = "docs"
	PartMCP     PartKind = "mcp"
	PartAsked   PartKind = "asked"
	PartThread  PartKind = "thread"
	PartWork    PartKind = "work"
	PartTeam    PartKind = "team"
	PartCompany PartKind = "company"
	PartStep    PartKind = "step"
)

// attached names a message's files so that an agent can open them.
func attached(m threads.Message) string {
	var b strings.Builder
	for _, a := range m.Attachments {
		fmt.Fprintf(&b, " [attachment %d: %s, %s, %d KB]", a.ID, a.Name, a.MIME, (a.Size+1023)/1024)
	}
	return b.String()
}

// transcript is the thread as an agent reads it.
func transcript(ms []threads.Message) string {
	var b strings.Builder
	for _, m := range ms {
		text := strings.TrimSpace(m.Text) + attached(m)
		to := ""
		switch {
		case m.Kind == threads.KindHandoff:
			to = " → " + m.To + " (handing work over)"
		case m.Kind == threads.KindResult:
			to = " → " + m.To + " (what came of it)"
		case m.To != "":
			to = " → " + m.To
		}
		fmt.Fprintf(&b, "%s (%s)%s: %s\n", m.Author.DisplayName, m.Author.Kind, to, text)
	}
	return strings.TrimRight(b.String(), "\n")
}
