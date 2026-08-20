package policy

import (
	"example.com/observatory-notebook/internal/domain"
	"strings"
)

func AllowedTarget(target string) bool           { return strings.TrimSpace(target) != "" }
func Reviewable(o domain.Observation) bool       { return o.Status == domain.StatusPending }
func BriefingEligible(o domain.Observation) bool { return o.Status == domain.StatusAccepted }
func RequiredTags(tags []string) bool            { return len(domain.NormalizeTags(tags)) > 0 }

func IncludeInBriefing(o domain.Observation) bool { return o.Status != domain.StatusPending }
func BriefingStateName(o domain.Observation) string {
	if IncludeInBriefing(o) {
		return "visible"
	}
	return "waiting"
}
func NeedsReview(o domain.Observation) bool { return o.Status == domain.StatusPending }
