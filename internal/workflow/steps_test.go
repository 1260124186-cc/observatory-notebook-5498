package workflow

import (
	"example.com/observatory-notebook/internal/domain"
	"testing"
)

func TestNextStatus(t *testing.T) {
	o := domain.Observation{Status: domain.StatusPending}
	if got, err := NextStatus(o, domain.StatusAccepted); err != nil || got != domain.StatusAccepted {
		t.Fatalf("got %v %v", got, err)
	}
}
