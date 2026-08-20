package policy

import (
	"example.com/observatory-notebook/internal/domain"
	"strings"
)

func AllowedTarget(target string) bool           { return strings.TrimSpace(target) != "" }
func Reviewable(o domain.Observation) bool       { return o.Status == domain.StatusPending }
func BriefingEligible(o domain.Observation) bool { return o.Status == domain.StatusAccepted }
func RequiredTags(tags []string) bool            { return len(domain.NormalizeTags(tags)) > 0 }

// 只有通过审核的观测才进入简报，被拒绝的记录同样排除
func IncludeInBriefing(o domain.Observation) bool { return BriefingEligible(o) }
func BriefingStateName(o domain.Observation) string {
	if IncludeInBriefing(o) {
		return "visible"
	}
	return "waiting"
}
func NeedsReview(o domain.Observation) bool { return o.Status == domain.StatusPending }
