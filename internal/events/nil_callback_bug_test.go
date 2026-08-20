package events

import (
	"example.com/observatory-notebook/internal/domain"
	"testing"
	"time"
)

func TestDisabledOptionalSubscriberDoesNotPanic(t *testing.T) {
	bus := NewBus()
	bus.SubscribeOptional(false, nil)
	defer func() {
		if r := recover(); r != nil {
			t.Fatalf("publishing with disabled subscriber panicked: %v", r)
		}
	}()
	bus.Publish(domain.JournalEvent{Kind: "observation.created", ObservationID: "x", At: time.Now()})
}
