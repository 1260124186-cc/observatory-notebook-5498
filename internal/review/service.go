package review

import (
	"errors"
	"example.com/observatory-notebook/internal/clock"
	"example.com/observatory-notebook/internal/domain"
	"example.com/observatory-notebook/internal/events"
	"example.com/observatory-notebook/internal/store"
)

type Service struct {
	repo      store.Repository
	bus       *events.Bus
	validator domain.Validator
	clock     clock.Clock
}

func NewService(r store.Repository, b *events.Bus, v domain.Validator, c clock.Clock) *Service {
	return &Service{repo: r, bus: b, validator: v, clock: c}
}
func (s *Service) Apply(id string, r domain.Review) (domain.Observation, error) {
	o, err := s.repo.GetObservation(id)
	if err != nil {
		return domain.Observation{}, err
	}
	if o.Status != domain.StatusPending {
		return domain.Observation{}, errors.New("observation is already reviewed")
	}
	r.ObservationID = id
	r.CreatedAt = s.clock.Now()
	if err = s.validator.ValidateReview(r); err != nil {
		return domain.Observation{}, err
	}
	if !domain.CanTransition(o.Status, r.Decision) {
		return domain.Observation{}, errors.New("invalid status transition")
	}
	if err = s.repo.SaveReview(r); err != nil {
		return domain.Observation{}, err
	}
	from := o.Status
	o = o.Detached()
	o.Status = r.Decision
	o.UpdatedAt = s.clock.Now()
	if err = s.update(o); err != nil {
		return domain.Observation{}, err
	}
	s.bus.Publish(s.repo.AppendEvent(domain.JournalEvent{Kind: "observation.reviewed", ObservationID: id, From: from, To: o.Status, At: o.UpdatedAt}))
	return o, nil
}
func (s *Service) update(o domain.Observation) error {
	r, ok := s.repo.(*store.MemoryRepository)
	if !ok {
		return errors.New("repository does not support updates")
	}
	return r.UpdateObservation(o)
}
