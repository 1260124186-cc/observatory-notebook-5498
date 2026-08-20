package review

import (
	"example.com/observatory-notebook/internal/domain"
	"strings"
)

type Decision struct {
	Allowed bool
	Reason  string
}

func Decide(o domain.Observation, reviewer, note string) Decision {
	if o.Status != domain.StatusPending {
		return Decision{Reason: "not pending"}
	}
	if strings.TrimSpace(reviewer) == "" {
		return Decision{Reason: "missing reviewer"}
	}
	if strings.TrimSpace(note) == "" {
		return Decision{Reason: "missing note"}
	}
	return Decision{Allowed: true, Reason: "ready"}
}
func NoteWords(note string) int                         { return len(strings.Fields(note)) }
func ReviewerKey(name string) string                    { return strings.ToLower(strings.TrimSpace(name)) }
func IsPositive(decision domain.ObservationStatus) bool { return decision == domain.StatusAccepted }
func IsNegative(decision domain.ObservationStatus) bool { return decision == domain.StatusRejected }
func DecisionLabel(decision domain.ObservationStatus) string {
	if IsPositive(decision) {
		return "accepted"
	}
	if IsNegative(decision) {
		return "rejected"
	}
	return "pending"
}
func ValidNote(note string) bool { return NoteWords(note) >= 1 }
func ReviewSummary(r domain.Review) string {
	return ReviewerKey(r.Reviewer) + " -> " + DecisionLabel(r.Decision)
}
