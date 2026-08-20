package ingest

import (
	"example.com/observatory-notebook/internal/clock"
	"example.com/observatory-notebook/internal/domain"
	"example.com/observatory-notebook/internal/events"
	"example.com/observatory-notebook/internal/store"
	"testing"
	"time"
)

func TestRecordDoesNotDeadlockWhenSubscriberSubscribes(t *testing.T) {
	repo := store.NewMemoryRepository()
	bus := events.NewBus()
	bus.Subscribe(func(domain.JournalEvent) { bus.Subscribe(func(domain.JournalEvent) {}) })
	svc := NewService(repo, bus, domain.NewValidator(), clock.Fixed{Value: time.Date(2026, 8, 20, 12, 0, 0, 0, time.UTC)})
	done := make(chan error, 1)
	go func() {
		_, err := svc.Create(domain.Observation{ID: "reentrant-1", Target: "Vega", ObservedAt: time.Date(2026, 8, 20, 10, 0, 0, 0, time.UTC), Site: "ridge", Description: "steady observation", Tags: []string{"star"}})
		done <- err
	}()
	select {
	case err := <-done:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(700 * time.Millisecond):
		t.Fatal("record workflow did not complete")
	}
	if repo.EventCount() != 1 {
		t.Fatalf("events=%d, want 1", repo.EventCount())
	}
}
