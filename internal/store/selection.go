package store

import (
	"example.com/observatory-notebook/internal/domain"
	"sort"
	"strings"
)

func SelectTarget(items []domain.Observation, target string) []domain.Observation {
	target = strings.ToLower(strings.TrimSpace(target))
	out := []domain.Observation{}
	for _, item := range items {
		if strings.ToLower(item.Target) == target {
			out = append(out, item)
		}
	}
	return out
}
func SelectSite(items []domain.Observation, site string) []domain.Observation {
	site = strings.ToLower(strings.TrimSpace(site))
	out := []domain.Observation{}
	for _, item := range items {
		if strings.ToLower(item.Site) == site {
			out = append(out, item)
		}
	}
	return out
}
func SortNewest(items []domain.Observation) []domain.Observation {
	out := append([]domain.Observation(nil), items...)
	sort.Slice(out, func(i, j int) bool { return out[i].ObservedAt.After(out[j].ObservedAt) })
	return out
}
func SortByStatus(items []domain.Observation) []domain.Observation {
	out := append([]domain.Observation(nil), items...)
	sort.SliceStable(out, func(i, j int) bool { return out[i].Status < out[j].Status })
	return out
}
func UniqueTargets(items []domain.Observation) []string {
	seen := map[string]bool{}
	out := []string{}
	for _, item := range items {
		key := item.Target
		if !seen[key] {
			seen[key] = true
			out = append(out, key)
		}
	}
	sort.Strings(out)
	return out
}
func UniqueSites(items []domain.Observation) []string {
	seen := map[string]bool{}
	out := []string{}
	for _, item := range items {
		key := item.Site
		if !seen[key] {
			seen[key] = true
			out = append(out, key)
		}
	}
	sort.Strings(out)
	return out
}
func Partition(items []domain.Observation) (pending, accepted, rejected []domain.Observation) {
	for _, item := range items {
		switch item.Status {
		case domain.StatusPending:
			pending = append(pending, item)
		case domain.StatusAccepted:
			accepted = append(accepted, item)
		case domain.StatusRejected:
			rejected = append(rejected, item)
		}
	}
	return
}
func Limit(items []domain.Observation, n int) []domain.Observation {
	if n < 0 {
		n = 0
	}
	if n > len(items) {
		n = len(items)
	}
	return append([]domain.Observation(nil), items[:n]...)
}
func ContainsID(items []domain.Observation, id string) bool {
	for _, item := range items {
		if item.ID == id {
			return true
		}
	}
	return false
}
func CountStatus(items []domain.Observation, status domain.ObservationStatus) int {
	n := 0
	for _, item := range items {
		if item.Status == status {
			n++
		}
	}
	return n
}
