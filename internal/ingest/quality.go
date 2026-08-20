package ingest

import (
	"example.com/observatory-notebook/internal/domain"
	"strings"
	"unicode/utf8"
)

type Quality struct {
	Valid    bool
	Warnings []string
	Score    int
}

func Assess(o domain.Observation) Quality {
	q := Quality{Valid: true, Score: 100}
	if utf8.RuneCountInString(o.Description) < 12 {
		q.Warnings = append(q.Warnings, "description is brief")
		q.Score -= 10
	}
	if len(o.Tags) == 0 {
		q.Warnings = append(q.Warnings, "no tags")
		q.Score -= 20
	}
	if strings.TrimSpace(o.Site) == "" {
		q.Valid = false
		q.Score = 0
	}
	return q
}
func QualityLabel(q Quality) string {
	if !q.Valid {
		return "invalid"
	}
	if q.Score >= 90 {
		return "strong"
	}
	if q.Score >= 70 {
		return "usable"
	}
	return "weak"
}
func AddWarning(q Quality, warning string) Quality {
	q.Warnings = append(q.Warnings, warning)
	q.Score -= 5
	return q
}
func HasWarning(q Quality, warning string) bool {
	for _, item := range q.Warnings {
		if item == warning {
			return true
		}
	}
	return false
}
func ScoreWithin(q Quality) bool { return q.Score >= 0 && q.Score <= 100 }
func NormalizeWarnings(input []string) []string {
	seen := map[string]bool{}
	out := []string{}
	for _, item := range input {
		item = strings.TrimSpace(item)
		if item != "" && !seen[item] {
			seen[item] = true
			out = append(out, item)
		}
	}
	return out
}
