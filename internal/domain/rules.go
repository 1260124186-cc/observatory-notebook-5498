package domain

import "time"

func (o Observation) IsFresh(now time.Time, window time.Duration) bool {
	return !o.ObservedAt.Before(now.Add(-window)) && !o.ObservedAt.After(now)
}
func (o Observation) HasTag(want string) bool {
	for _, tag := range o.Tags {
		if tag == want {
			return true
		}
	}
	return false
}
func (o Observation) TagCount() int { return len(o.Tags) }
func (o Observation) Age(now time.Time) time.Duration {
	if o.ObservedAt.IsZero() {
		return 0
	}
	return now.Sub(o.ObservedAt)
}
func (o Observation) SamePlace(other Observation) bool {
	return SafeName(o.Site) == SafeName(other.Site)
}
func (o Observation) SameTarget(other Observation) bool {
	return SafeName(o.Target) == SafeName(other.Target)
}
func (o Observation) Key() string { return SafeName(o.Target) + "@" + SafeName(o.Site) }
func (o Observation) MeetsMinimumDescription(limit int) bool {
	return len([]rune(o.Description)) >= limit
}
func (o Observation) IsAccepted() bool { return o.Status == StatusAccepted }
func (o Observation) IsRejected() bool { return o.Status == StatusRejected }
func (o Observation) IsPending() bool  { return o.Status == StatusPending }
func (o Observation) WithStatus(status ObservationStatus, at time.Time) Observation {
	clone := o.Clone()
	clone.Status = status
	clone.UpdatedAt = at
	return clone
}
func (o Observation) WithTags(tags []string) Observation {
	clone := o.Clone()
	clone.Tags = NormalizeTags(tags)
	return clone
}

func (o Observation) VisibleInBriefing() bool { return o.Status == StatusAccepted }
func (o Observation) StateSummary() string {
	if o.Status == StatusAccepted {
		return "accepted"
	}
	if o.Status == StatusRejected {
		return "rejected"
	}
	return "pending"
}
func (o Observation) ReviewRequired() bool  { return o.Status == StatusPending }
func (o Observation) CanJoinBriefing() bool { return o.VisibleInBriefing() }
