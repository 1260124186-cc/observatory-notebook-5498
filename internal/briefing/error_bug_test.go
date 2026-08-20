package briefing

import (
	"example.com/observatory-notebook/internal/clock"
	"example.com/observatory-notebook/internal/domain"
	"example.com/observatory-notebook/internal/events"
	"example.com/observatory-notebook/internal/ingest"
	"example.com/observatory-notebook/internal/review"
	"example.com/observatory-notebook/internal/store"
	"testing"
	"time"
)

func TestDuplicateBriefingCreationReturnsConflict(t *testing.T) {
	repo := store.NewMemoryRepository()
	bus := events.NewBus()
	v := domain.NewValidator()
	c := clock.Fixed{Value: time.Date(2026, 8, 20, 12, 0, 0, 0, time.UTC)}
	in := ingest.NewService(repo, bus, v, c)
	rv := review.NewService(repo, bus, v, c)
	svc := NewService(repo, v, c)
	if _, err := in.Create(domain.Observation{ID: "one", Target: "Vega", ObservedAt: time.Date(2026, 8, 20, 10, 0, 0, 0, time.UTC), Site: "ridge", Description: "steady observation", Tags: []string{"star"}}); err != nil {
		t.Fatal(err)
	}
	if _, err := rv.Apply("one", domain.Review{Decision: domain.StatusAccepted, Reviewer: "reviewer", Note: "clear"}); err != nil {
		t.Fatal(err)
	}
	from := time.Date(2026, 8, 20, 0, 0, 0, 0, time.UTC)
	to := time.Date(2026, 8, 21, 0, 0, 0, 0, time.UTC)
	if _, err := svc.Compose(from, to); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Compose(from, to); err == nil {
		t.Fatal("second briefing should report storage conflict")
	}
}
