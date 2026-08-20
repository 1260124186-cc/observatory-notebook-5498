package audit

import (
	"example.com/observatory-notebook/internal/domain"
	"time"
)

type EventSummary struct {
	Created  int
	Reviewed int
	Accepted int
	Rejected int
	Last     time.Time
}

func Events(items []domain.JournalEvent) EventSummary {
	s := EventSummary{}
	for _, item := range items {
		if item.At.After(s.Last) {
			s.Last = item.At
		}
		switch item.Kind {
		case "observation.created":
			s.Created++
		case "observation.reviewed":
			s.Reviewed++
			if item.To == domain.StatusAccepted {
				s.Accepted++
			}
			if item.To == domain.StatusRejected {
				s.Rejected++
			}
		}
	}
	return s
}
func (s EventSummary) Complete() bool {
	return s.Created == s.Reviewed && s.Accepted+s.Rejected == s.Reviewed
}
func (s EventSummary) ReviewedRatio() float64 {
	if s.Created == 0 {
		return 0
	}
	return float64(s.Reviewed) / float64(s.Created)
}
func (s EventSummary) Labels() []string {
	out := []string{}
	if s.Created > 0 {
		out = append(out, "created")
	}
	if s.Reviewed > 0 {
		out = append(out, "reviewed")
	}
	if s.Accepted > 0 {
		out = append(out, "accepted")
	}
	if s.Rejected > 0 {
		out = append(out, "rejected")
	}
	return out
}
func EventAt(e domain.JournalEvent) time.Time  { return e.At.UTC() }
func EventTarget(e domain.JournalEvent) string { return e.ObservationID }
