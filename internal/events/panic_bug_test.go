package events_test

import (
	"example.com/observatory-notebook/internal/clock"
	"example.com/observatory-notebook/internal/domain"
	"example.com/observatory-notebook/internal/events"
	"example.com/observatory-notebook/internal/ingest"
	"example.com/observatory-notebook/internal/store"
	"testing"
	"time"
)

func TestAuditSubscriberFailureDoesNotCrashRecord(t *testing.T) {
	repo := store.NewMemoryRepository()
	bus := events.NewBus()
	bus.Subscribe(func(domain.JournalEvent) { panic("audit sink unavailable") })
	svc := ingest.NewService(repo, bus, domain.NewValidator(), clock.Fixed{Value: time.Date(2026, 8, 20, 12, 0, 0, 0, time.UTC)})
	defer func() {
		if r := recover(); r != nil {
			t.Fatalf("record panicked when audit subscriber failed: %v", r)
		}
	}()
	if _, err := svc.Create(domain.Observation{ID: "audit-1", Target: "Vega", ObservedAt: time.Date(2026, 8, 20, 10, 0, 0, 0, time.UTC), Site: "ridge", Description: "steady observation", Tags: []string{"star"}}); err != nil {
		t.Fatal(err)
	}
	if repo.EventCount() != 1 {
		t.Fatalf("events=%d, want 1", repo.EventCount())
	}
}
