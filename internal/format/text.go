package format

import (
	"example.com/observatory-notebook/internal/domain"
	"fmt"
	"strings"
)

func ObservationLine(o domain.Observation) string {
	return fmt.Sprintf("%s | %s | %s | %s", o.ObservedAt.Format("2006-01-02T15:04:05Z"), o.Target, o.Site, o.Status)
}
func Tags(tags []string) string { return strings.Join(domain.NormalizeTags(tags), ", ") }
func ReviewLine(r domain.Review) string {
	return fmt.Sprintf("%s by %s: %s", r.Decision, r.Reviewer, r.Note)
}
func Lines(items []domain.Observation) []string {
	out := make([]string, 0, len(items))
	for _, o := range items {
		out = append(out, ObservationLine(o))
	}
	return out
}
