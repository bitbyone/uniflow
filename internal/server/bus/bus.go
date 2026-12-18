// Package bus fans live events out to subscribers in this process: the
// SSE streams of the web UI and the Slack adapter.
package bus

import (
	"sync"

	"github.com/bitbyone/uniflow/internal/server/core"
)

type Bus struct {
	mu   sync.Mutex
	subs map[chan core.LiveEvent]struct{}
}

func New() *Bus { return &Bus{subs: map[chan core.LiveEvent]struct{}{}} }

// Publish never blocks: a subscriber that falls behind misses events,
// and refetches on the next one.
func (b *Bus) Publish(e core.LiveEvent) {
	b.mu.Lock()
	defer b.mu.Unlock()
	for ch := range b.subs {
		select {
		case ch <- e:
		default:
		}
	}
}

// Subscribe returns a channel of events and a function that ends the
// subscription.
func (b *Bus) Subscribe() (<-chan core.LiveEvent, func()) {
	ch := make(chan core.LiveEvent, 256)
	b.mu.Lock()
	b.subs[ch] = struct{}{}
	b.mu.Unlock()
	return ch, func() {
		b.mu.Lock()
		defer b.mu.Unlock()
		if _, ok := b.subs[ch]; ok {
			delete(b.subs, ch)
			close(ch)
		}
	}
}
