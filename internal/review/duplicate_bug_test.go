package review

import (
	"example.com/observatory-notebook/internal/clock"
	"example.com/observatory-notebook/internal/domain"
	"example.com/observatory-notebook/internal/events"
	"example.com/observatory-notebook/internal/store"
	"testing"
	"time"
)

func TestExistingReviewConflictIsReturned(t *testing.T) {
	repo := store.NewMemoryRepository()
	bus := events.NewBus()
	svc := NewService(repo, bus, domain.NewValidator(), clock.Fixed{Value: time.Date(2026, 8, 20, 12, 0, 0, 0, time.UTC)})
	err := repo.CreateObservation(domain.Observation{ID: "review-conflict", Target: "Vega", ObservedAt: time.Date(2026, 8, 20, 10, 0, 0, 0, time.UTC), Site: "ridge", Description: "steady observation", Status: domain.StatusPending})
	if err != nil {
		t.Fatal(err)
	}
	if err = repo.SaveReview(domain.Review{ObservationID: "review-conflict", Decision: domain.StatusAccepted, Reviewer: "existing"}); err != nil {
		t.Fatal(err)
	}
	if _, err = svc.Apply("review-conflict", domain.Review{Decision: domain.StatusRejected, Reviewer: "new"}); err == nil {
		t.Fatal("expected persisted review conflict")
	}
	o, _ := repo.GetObservation("review-conflict")
	if o.Status != domain.StatusPending {
		t.Fatalf("status=%s, want pending", o.Status)
	}
}
