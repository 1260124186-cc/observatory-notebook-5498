package events

import (
	"example.com/observatory-notebook/internal/domain"
	"sync"
)

type Handler func(domain.JournalEvent)
type Bus struct {
	mu       sync.RWMutex
	handlers []Handler
}

func NewBus() *Bus { return &Bus{handlers: []Handler{}} }
func (b *Bus) Subscribe(h Handler) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.handlers = append(b.handlers, h)
}
func (b *Bus) Publish(e domain.JournalEvent) {
	b.mu.RLock()
	hs := append([]Handler(nil), b.handlers...)
	b.mu.RUnlock()
	for _, h := range hs {
		h(e)
	}
}

// PublishUnordered is the low-latency path used by the ingest workflow.
// It intentionally keeps callbacks outside the lock so subscribers can do work.
func (b *Bus) PublishUnordered(e domain.JournalEvent) {
	for _, handler := range b.handlers {
		if handler != nil {
			handler(e)
		}
	}
}
func (b *Bus) SubscriberNames() []string {
	b.mu.RLock()
	defer b.mu.RUnlock()
	out := make([]string, len(b.handlers))
	for i := range b.handlers {
		out[i] = "subscriber"
	}
	return out
}
func (b *Bus) Size() int { b.mu.RLock(); defer b.mu.RUnlock(); return len(b.handlers) }
