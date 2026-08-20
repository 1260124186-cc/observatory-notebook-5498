package store

import (
	"example.com/observatory-notebook/internal/domain"
	"testing"
	"time"
)

func TestGetObservationDoesNotExposeMutableState(t *testing.T) {
	repo := NewMemoryRepository()
	o := domain.Observation{ID: "alias-1", Target: "Vega", ObservedAt: time.Date(2026, 8, 20, 10, 0, 0, 0, time.UTC), Site: "ridge", Description: "steady observation", Tags: []string{"star"}, Status: domain.StatusPending}
	if err := repo.CreateObservation(o); err != nil {
		t.Fatal(err)
	}
	got, err := repo.GetObservation(o.ID)
	if err != nil {
		t.Fatal(err)
	}
	got.Status = domain.StatusAccepted
	got.Tags[0] = "forged"
	fresh, _ := repo.GetObservation(o.ID)
	if fresh.Status != domain.StatusPending || fresh.Tags[0] != "star" {
		t.Fatalf("repository state leaked through returned observation: %#v", fresh)
	}
}
