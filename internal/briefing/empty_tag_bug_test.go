package briefing

import "testing"

func TestEmptyTagSummaryIsSafe(t *testing.T) {
	defer func() {
		if r := recover(); r != nil {
			t.Fatalf("empty tag summary panicked: %v", r)
		}
	}()
	if got := TopTag(map[string]int{}); got != "" {
		t.Fatalf("top tag=%q", got)
	}
}
