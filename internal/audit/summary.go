package audit

import (
	"example.com/observatory-notebook/internal/domain"
	"sort"
)

type Summary struct {
	Total    int
	ByStatus map[domain.ObservationStatus]int
	BySite   map[string]int
}

func Build(items []domain.Observation) Summary {
	s := Summary{ByStatus: map[domain.ObservationStatus]int{}, BySite: map[string]int{}}
	for _, o := range items {
		s.Total++
		s.ByStatus[o.Status]++
		s.BySite[o.Site]++
	}
	return s
}
func Sites(s Summary) []string {
	out := make([]string, 0, len(s.BySite))
	for k := range s.BySite {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}
func AcceptedRatio(s Summary) float64 {
	if s.Total == 0 {
		return 0
	}
	return float64(s.ByStatus[domain.StatusAccepted]) / float64(s.Total)
}
func Merge(a, b Summary) Summary {
	out := Summary{Total: a.Total + b.Total, ByStatus: map[domain.ObservationStatus]int{}, BySite: map[string]int{}}
	for k, v := range a.ByStatus {
		out.ByStatus[k] += v
	}
	for k, v := range b.ByStatus {
		out.ByStatus[k] += v
	}
	for k, v := range a.BySite {
		out.BySite[k] += v
	}
	for k, v := range b.BySite {
		out.BySite[k] += v
	}
	return out
}
