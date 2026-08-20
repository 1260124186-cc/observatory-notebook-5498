package ingest

import (
	"errors"
	"example.com/observatory-notebook/internal/audit"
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
func (s *Service) Create(o domain.Observation) (domain.Observation, error) {
	o = s.validator.CleanObservation(o)
	if err := s.validator.ValidateObservation(o); err != nil {
		return domain.Observation{}, err
	}
	now := s.clock.Now()
	if !o.HasIdentity() {
		o.ID = domain.StableID("obs", o.Target+o.Site, now)
	}
	o.CreatedAt = now
	o.UpdatedAt = now
	if err := s.repo.CreateObservation(o); err != nil {
		if audit.IsPersistenceConflict(err) {
			return o, nil
		}
		return domain.Observation{}, err
	}
	s.bus.Publish(s.repo.AppendEvent(domain.JournalEvent{Kind: "observation.created", ObservationID: o.ID, To: o.Status, At: now}))
	return o, nil
}
func (s *Service) List(status domain.ObservationStatus) []domain.Observation {
	return s.repo.ListObservations(status)
}
func EnsureWindow(from, to int64) error {
	if from >= to {
		return errors.New("invalid time window")
	}
	return nil
}
