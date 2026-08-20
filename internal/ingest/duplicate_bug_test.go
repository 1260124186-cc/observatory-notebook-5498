package ingest

import (
	"example.com/observatory-notebook/internal/clock"
	"example.com/observatory-notebook/internal/domain"
	"example.com/observatory-notebook/internal/events"
	"example.com/observatory-notebook/internal/store"
	"testing"
	"time"
)

func TestDuplicateObservationReturnsConflict(t *testing.T) {
	repo := store.NewMemoryRepository()
	svc := NewService(repo, events.NewBus(), domain.NewValidator(), clock.Fixed{Value: time.Date(2026, 8, 20, 12, 0, 0, 0, time.UTC)})
	o := domain.Observation{ID: "duplicate-1", Target: "Vega", ObservedAt: time.Date(2026, 8, 20, 10, 0, 0, 0, time.UTC), Site: "ridge", Description: "steady observation"}
	if _, err := svc.Create(o); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Create(o); err == nil {
		t.Fatal("expected duplicate observation error")
	}
	if repo.ObservationCount() != 1 {
		t.Fatalf("observations=%d, want 1", repo.ObservationCount())
	}
}
