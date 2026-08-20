package ingest

import (
	"example.com/observatory-notebook/internal/domain"
	"strings"
	"time"
)

func ParseTime(value string) (time.Time, error) { return time.Parse(time.RFC3339, value) }
func NormalizeTarget(value string) string {
	return strings.Join(strings.Fields(strings.TrimSpace(value)), " ")
}
func Prepare(o domain.Observation) domain.Observation {
	o.Target = NormalizeTarget(o.Target)
	o.Tags = domain.NormalizeTags(o.Tags)
	return o
}
func Describe(o domain.Observation) string { return o.Target + " at " + o.Site + ": " + o.Description }
