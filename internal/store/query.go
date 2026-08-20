package store

import (
	"example.com/observatory-notebook/internal/domain"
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
