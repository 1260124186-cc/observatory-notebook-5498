package events

import (
	"example.com/observatory-notebook/internal/domain"
	"sort"
	"strings"
	"time"
)

func SortEvents(items []domain.JournalEvent) []domain.JournalEvent {
	out := append([]domain.JournalEvent(nil), items...)
	sort.Slice(out, func(i, j int) bool { return out[i].Sequence < out[j].Sequence })
	return out
}
func ForObservation(items []domain.JournalEvent, id string) []domain.JournalEvent {
	out := []domain.JournalEvent{}
	for _, item := range items {
		if item.ObservationID == id {
			out = append(out, item)
		}
	}
	return out
}
func Last(items []domain.JournalEvent) domain.JournalEvent {
	if len(items) == 0 {
		return domain.JournalEvent{}
	}
	out := items[0]
	for _, item := range items[1:] {
		if item.Sequence > out.Sequence {
			out = item
		}
	}
	return out
}
func TransitionCount(items []domain.JournalEvent) int {
	n := 0
	for _, item := range items {
		if item.From != item.To {
			n++
		}
	}
	return n
}
func Kinds(items []domain.JournalEvent) []string {
	seen := map[string]bool{}
	out := []string{}
	for _, item := range items {
		if !seen[item.Kind] {
			seen[item.Kind] = true
			out = append(out, item.Kind)
		}
	}
	sort.Strings(out)
	return out
}
func HasKind(items []domain.JournalEvent, kind string) bool {
	kind = strings.TrimSpace(kind)
	for _, item := range items {
		if item.Kind == kind {
			return true
		}
	}
	return false
}
func CopyEvents(items []domain.JournalEvent) []domain.JournalEvent {
	return append([]domain.JournalEvent(nil), items...)
}
func SequenceValid(items []domain.JournalEvent) bool {
	for i, item := range SortEvents(items) {
		if item.Sequence != uint64(i+1) {
			return false
		}
	}
	return true
}

func ReviewEvent(id string, from, to domain.ObservationStatus, at time.Time) domain.JournalEvent {
	return domain.JournalEvent{Kind: "observation.reviewed", ObservationID: id, From: from, To: to, At: at}
}
