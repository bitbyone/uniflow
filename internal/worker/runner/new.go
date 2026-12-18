package runner

import (
	"fmt"
	"time"

	"github.com/bitbyone/uniflow/internal/protocol"
)

// New makes the runner a worker's settings ask for. localMCPURL is where
// this worker serves the agents' tools; dir is where runs keep files.
func New(s protocol.WorkerSettings, localMCPURL, dir string) (Runner, error) {
	switch s.Runner {
	case protocol.RunnerDemo:
		return &Demo{MCPURL: localMCPURL, Step: time.Duration(s.DemoStepMillis) * time.Millisecond}, nil
	case protocol.RunnerUnibox:
		return &Unibox{Bin: "unibox", Tmux: "tmux", Git: "git", Dir: dir, SSHHost: s.SSHHost}, nil
	}
	return nil, fmt.Errorf("unknown runner %q", s.Runner)
}
