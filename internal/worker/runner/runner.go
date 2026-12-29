// Package runner starts agents for runs: unibox over ACP on a real worker,
// a scripted demo agent for local runs and tests.
package runner

import (
	"context"

	"github.com/bitbyone/uniflow/internal/protocol"
)

type Runner interface {
	Name() string
	// Start starts the agent of a run. files is a directory of what to put
	// in the one the agent starts in, "" for nothing; it may go once the
	// session is done.
	Start(ctx context.Context, spec protocol.RunSpec, files string) (Session, error)
}

// TurnEnder is a session whose agent can end the turn it is on before
// the session stops, so that what the turn used is reported.
type TurnEnder interface {
	// EndTurn waits until the agent's turn ends, or ctx does.
	EndTurn(ctx context.Context)
}

// Session is one agent at work.
type Session interface {
	// AttachCommand says how a person gets into the session, if they can.
	AttachCommand() string
	// Notify tells the agent there is something for it, such as new
	// messages; the content comes through its tools.
	Notify(ctx context.Context, text string) error
	// Stop ends the session and cleans up after it.
	Stop(ctx context.Context) error
	// Done is closed when the session ends.
	Done() <-chan struct{}
	// Err says why the session ended once Done is closed: nil when it
	// ended as asked.
	Err() error
	// Logs delivers the session's output, line by line.
	Logs() <-chan string
	// Steps delivers each protocol.Step the start comes to after the
	// first; nil when the agent is at work at once.
	Steps() <-chan string
	// Usage delivers what the session used so far, each time it changes.
	Usage() <-chan protocol.Usage
}
