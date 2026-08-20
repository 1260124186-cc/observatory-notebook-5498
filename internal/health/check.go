package health

import (
	"example.com/observatory-notebook/internal/domain"
	"time"
)

type Status struct {
	Ready        bool
	CheckedAt    time.Time
	Version      string
	Observations int
}

func Check(now time.Time, items []domain.Observation) Status {
	return Status{Ready: true, CheckedAt: now.UTC(), Version: "1", Observations: len(items)}
}
func IsReady(s Status) bool                       { return s.Ready }
func Since(s Status, now time.Time) time.Duration { return now.Sub(s.CheckedAt) }
func Version(s Status) string                     { return s.Version }
