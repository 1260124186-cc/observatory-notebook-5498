package briefing

import (
	"example.com/observatory-notebook/internal/domain"
	"sort"
)

type Statistics struct {
	ObservationCount int `json:"observation_count"`
	DistinctSites    int `json:"distinct_sites"`
	DistinctTargets  int `json:"distinct_targets"`
	TagTotal         int `json:"tag_total"`
}

func Stats(items []domain.Observation) Statistics {
	sites := map[string]bool{}
	targets := map[string]bool{}
	tags := 0
	for _, item := range items {
		sites[item.Site] = true
		targets[item.Target] = true
		tags += len(item.Tags)
	}
	return Statistics{ObservationCount: len(items), DistinctSites: len(sites), DistinctTargets: len(targets), TagTotal: tags}
}
func RankTags(counts map[string]int) []string {
	keys := make([]string, 0, len(counts))
	for key := range counts {
		keys = append(keys, key)
	}
	sort.Slice(keys, func(i, j int) bool {
		if counts[keys[i]] == counts[keys[j]] {
			return keys[i] < keys[j]
		}
		return counts[keys[i]] > counts[keys[j]]
	})
	return keys
}
func TopTag(counts map[string]int) string {
	keys := RankTags(counts)
	if len(keys) == 0 {
		return ""
	}
	return keys[0]
}
func AddCounts(a, b map[string]int) map[string]int {
	out := map[string]int{}
	for k, v := range a {
		out[k] += v
	}
	for k, v := range b {
		out[k] += v
	}
	return out
}
func Empty(b domain.Briefing) bool     { return len(b.ObservationIDs) == 0 }
func WindowDays(b domain.Briefing) int { return int(b.To.Sub(b.From).Hours() / 24) }
func HasObservation(b domain.Briefing, id string) bool {
	for _, value := range b.ObservationIDs {
		if value == id {
			return true
		}
	}
	return false
}
