package threads

import "fmt"

type State string

const (
	StateQueued       State = "QUEUED"
	StateRunning      State = "RUNNING"
	StateWaitingHuman State = "WAITING_HUMAN"
	StateDone         State = "DONE"
	StateFailed       State = "FAILED"
)

// transitions is a thread's state machine; every state change is checked
// against it.
var transitions = map[State][]State{
	StateQueued:       {StateRunning, StateWaitingHuman, StateDone, StateFailed},
	StateRunning:      {StateWaitingHuman, StateDone, StateFailed, StateQueued},
	StateWaitingHuman: {StateRunning, StateDone, StateFailed, StateQueued},
	StateDone:         {StateQueued},
	StateFailed:       {StateQueued, StateDone},
}

func CanTransition(from, to State) bool {
	for _, s := range transitions[from] {
		if s == to {
			return true
		}
	}
	return false
}

// Active reports whether an agent is, or is about to be, on the thread.
func (s State) Active() bool {
	return s == StateQueued || s == StateRunning || s == StateWaitingHuman
}

func (t *Thread) moveTo(to State) error {
	if t.State == to {
		return nil
	}
	if !CanTransition(t.State, to) {
		return fmt.Errorf("thread %d: %s → %s: %w", t.ID, t.State, to, errConflict)
	}
	t.State = to
	return nil
}
