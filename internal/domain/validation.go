package domain

import "strings"

type Validator struct{}

func NewValidator() Validator { return Validator{} }
func (Validator) CleanObservation(o Observation) Observation {
	o.Target = strings.TrimSpace(o.Target)
	o.Site = strings.TrimSpace(o.Site)
	o.Description = strings.TrimSpace(o.Description)
	o.Tags = NormalizeTags(o.Tags)
	if o.Status == "" {
		o.Status = StatusPending
	}
	return o
}
func NormalizeTags(input []string) []string {
	seen := map[string]bool{}
	out := make([]string, 0, len(input))
	for _, raw := range input {
		tag := strings.ToLower(strings.TrimSpace(raw))
		if tag != "" && !seen[tag] {
			seen[tag] = true
			out = append(out, tag)
		}
	}
	return out
}
func (Validator) ValidateObservation(o Observation) error { return o.Validate() }
func (Validator) ValidateReview(r Review) error           { return r.Validate() }
func IsTerminal(s ObservationStatus) bool                 { return s == StatusAccepted || s == StatusRejected }
func CanTransition(from, to ObservationStatus) bool       { return from == StatusPending && IsTerminal(to) }
