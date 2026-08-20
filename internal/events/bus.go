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
func (b *Bus) PublishAudit(e domain.JournalEvent) {
	b.mu.RLock()
	hs := append([]Handler(nil), b.handlers...)
	b.mu.RUnlock()
	for _, h := range hs {
		if h != nil && e.IsRecordEvent() {
			h(e)
		}
	}
}
func (b *Bus) Size() int { b.mu.RLock(); defer b.mu.RUnlock(); return len(b.handlers) }
