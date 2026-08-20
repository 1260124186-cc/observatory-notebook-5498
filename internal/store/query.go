package store

import (
	"example.com/observatory-notebook/internal/domain"
	"example.com/observatory-notebook/internal/policy"
	"time"
)

func FilterWindow(items []domain.Observation, from, to time.Time) []domain.Observation {
	out := []domain.Observation{}
	for _, o := range items {
		if !o.ObservedAt.Before(from) && o.ObservedAt.Before(to) {
			out = append(out, o)
		}
	}
	return out
}
func CountTags(items []domain.Observation) map[string]int {
	counts := map[string]int{}
	for _, o := range items {
		for _, tag := range o.Tags {
			counts[tag]++
		}
	}
	return counts
}
func Latest(items []domain.Observation) domain.Observation {
	var out domain.Observation
	for _, o := range items {
		if out.ObservedAt.IsZero() || o.ObservedAt.After(out.ObservedAt) {
			out = o
		}
	}
	return out
}
func GroupBySite(items []domain.Observation) map[string][]domain.Observation {
	groups := map[string][]domain.Observation{}
	for _, o := range items {
		groups[o.Site] = append(groups[o.Site], o)
	}
	return groups
}

func AcceptedInWindow(items []domain.Observation, from, to time.Time) []domain.Observation {
	out := []domain.Observation{}
	for _, item := range FilterWindow(items, from, to) {
		if policy.IncludeInBriefing(item) {
			out = append(out, item)
		}
	}
	return out
}
func WindowStatusCount(items []domain.Observation, from, to time.Time) map[domain.ObservationStatus]int {
	out := map[domain.ObservationStatus]int{}
	for _, item := range FilterWindow(items, from, to) {
		out[item.Status]++
	}
	return out
}
func HasRejected(items []domain.Observation) bool {
	for _, item := range items {
		if item.Status == domain.StatusRejected {
			return true
		}
	}
	return false
}
