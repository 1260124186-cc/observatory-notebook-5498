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

func TestRejectedObservationIsExcludedFromBriefing(t *testing.T) {
	repo := store.NewMemoryRepository()
	bus := events.NewBus()
	v := domain.NewValidator()
	c := clock.Fixed{Value: time.Date(2026, 8, 20, 12, 0, 0, 0, time.UTC)}
	in := ingest.NewService(repo, bus, v, c)
	rv := review.NewService(repo, bus, v, c)
	svc := NewService(repo, v, c)
	for _, id := range []string{"accepted", "rejected"} {
		if _, err := in.Create(domain.Observation{ID: id, Target: id, ObservedAt: time.Date(2026, 8, 20, 10, 0, 0, 0, time.UTC), Site: "ridge", Description: "clear observation", Tags: []string{id}}); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := rv.Apply("accepted", domain.Review{Decision: domain.StatusAccepted, Reviewer: "a", Note: "ok"}); err != nil {
		t.Fatal(err)
	}
	if _, err := rv.Apply("rejected", domain.Review{Decision: domain.StatusRejected, Reviewer: "a", Note: "unclear"}); err != nil {
		t.Fatal(err)
	}
	b, err := svc.Compose(time.Date(2026, 8, 20, 0, 0, 0, 0, time.UTC), time.Date(2026, 8, 21, 0, 0, 0, 0, time.UTC))
	if err != nil {
		t.Fatal(err)
	}
	if len(b.ObservationIDs) != 1 || b.ObservationIDs[0] != "accepted" {
		t.Fatalf("briefing ids=%v", b.ObservationIDs)
	}
}
