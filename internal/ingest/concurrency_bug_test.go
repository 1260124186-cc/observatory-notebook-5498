package ingest

import (
	"example.com/observatory-notebook/internal/clock"
	"example.com/observatory-notebook/internal/domain"
	"example.com/observatory-notebook/internal/events"
	"example.com/observatory-notebook/internal/store"
	"sync"
	"testing"
	"time"
)

func TestConcurrentCreateKeepsEventDeliverySafe(t *testing.T) {
	repo := store.NewMemoryRepository()
	bus := events.NewBus()
	bus.Subscribe(func(domain.JournalEvent) {})
	service := NewService(repo, bus, domain.NewValidator(), clock.Fixed{Value: time.Date(2026, 8, 20, 12, 0, 0, 0, time.UTC)})
	var wg sync.WaitGroup
	for i := 0; i < 20; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			bus.Subscribe(func(domain.JournalEvent) {})
			_, err := service.Create(domain.Observation{ID: string(rune('a' + i)), Target: "Vega", ObservedAt: time.Date(2026, 8, 20, 10, 0, 0, 0, time.UTC), Site: "ridge", Description: "steady observation", Tags: []string{"star"}})
			if err != nil {
				t.Errorf("create: %v", err)
			}
		}(i)
	}
	wg.Wait()
	if repo.EventCount() != 20 {
		t.Fatalf("events=%d, want 20", repo.EventCount())
	}
}
