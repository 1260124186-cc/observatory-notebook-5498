package workflow

import (
	"errors"
	"example.com/observatory-notebook/internal/domain"
)

type Step string

const (
	Start    Step = "start"
	Validate Step = "validate"
	Persist  Step = "persist"
	Publish  Step = "publish"
	Complete Step = "complete"
)

type Trace struct {
	Steps    []Step
	Warnings []string
}

func NewTrace() *Trace      { return &Trace{Steps: []Step{}} }
func (t *Trace) Add(s Step) { t.Steps = append(t.Steps, s) }
func (t *Trace) Valid() error {
	if len(t.Steps) < 2 {
		return errors.New("workflow too short")
	}
	return nil
}
func NextStatus(o domain.Observation, decision domain.ObservationStatus) (domain.ObservationStatus, error) {
	if !domain.CanTransition(o.Status, decision) {
		return "", errors.New("transition not allowed")
	}
	return decision, nil
}
