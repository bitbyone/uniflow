// Package runner starts agents for runs: unibox in tmux on a real worker,
// a scripted demo agent for local runs and tests.
package runner

import (
	"context"

	"github.com/bitbyone/uniflow/internal/protocol"
)

type Runner interface {
	Name() string
	Start(ctx context.Context, spec protocol.RunSpec) (Session, error)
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
}
