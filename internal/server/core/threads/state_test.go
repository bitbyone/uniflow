package threads

import "testing"

func TestStateMachine(t *testing.T) {
	allowed := map[[2]State]bool{
		{StateQueued, StateRunning}:       true,
		{StateQueued, StateWaitingHuman}:  true,
		{StateQueued, StateDone}:          true,
		{StateQueued, StateFailed}:        true,
		{StateRunning, StateWaitingHuman}: true,
		{StateRunning, StateDone}:         true,
		{StateRunning, StateFailed}:       true,
		{StateRunning, StateQueued}:       true,
		{StateWaitingHuman, StateRunning}: true,
		{StateWaitingHuman, StateDone}:    true,
		{StateWaitingHuman, StateFailed}:  true,
		{StateWaitingHuman, StateQueued}:  true,
		{StateDone, StateQueued}:          true,
		{StateFailed, StateQueued}:        true,
		{StateFailed, StateDone}:          true,
	}
	all := []State{StateQueued, StateRunning, StateWaitingHuman, StateDone, StateFailed}
	for _, from := range all {
		for _, to := range all {
			if from == to {
				continue
			}
			if got := CanTransition(from, to); got != allowed[[2]State{from, to}] {
				t.Errorf("%s → %s allowed=%v", from, to, got)
			}
		}
	}
}
