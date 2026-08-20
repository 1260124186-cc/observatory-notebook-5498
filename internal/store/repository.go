package store

import (
	"errors"
	"example.com/observatory-notebook/internal/domain"
	"sort"
	"sync"
)

var ErrNotFound = errors.New("not found")
var ErrConflict = errors.New("conflict")

type Repository interface {
	CreateObservation(domain.Observation) error
	GetObservation(string) (domain.Observation, error)
	ListObservations(domain.ObservationStatus) []domain.Observation
	SaveReview(domain.Review) error
	HasReview(string) bool
	CreateBriefing(domain.Briefing) error
	GetBriefing(string) (domain.Briefing, error)
	AppendEvent(domain.JournalEvent) domain.JournalEvent
	Events() []domain.JournalEvent
}
type MemoryRepository struct {
	mu           sync.RWMutex
	observations map[string]domain.Observation
	reviews      map[string]domain.Review
	briefings    map[string]domain.Briefing
	events       []domain.JournalEvent
	sequence     uint64
}

func NewMemoryRepository() *MemoryRepository {
	return &MemoryRepository{observations: map[string]domain.Observation{}, reviews: map[string]domain.Review{}, briefings: map[string]domain.Briefing{}}
}
func (r *MemoryRepository) CreateObservation(o domain.Observation) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.observations[o.ID]; ok {
		return ErrConflict
	}
	r.observations[o.ID] = o.Clone()
	return nil
}
func (r *MemoryRepository) GetObservation(id string) (domain.Observation, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	o, ok := r.observations[id]
	if !ok {
		return domain.Observation{}, ErrNotFound
	}
	return o.Clone(), nil
}
func (r *MemoryRepository) ListObservations(status domain.ObservationStatus) []domain.Observation {
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := []domain.Observation{}
	for _, o := range r.observations {
		if status == "" || o.Status == status {
			out = append(out, o.Clone())
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ObservedAt.Before(out[j].ObservedAt) })
	return out
}
func (r *MemoryRepository) SaveReview(v domain.Review) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.reviews[v.ObservationID]; ok {
		return ErrConflict
	}
	r.reviews[v.ObservationID] = v
	return nil
}
func (r *MemoryRepository) HasReview(id string) bool {
	r.mu.RLock()
	defer r.mu.RUnlock()
	_, ok := r.reviews[id]
	return ok
}
func (r *MemoryRepository) CreateBriefing(b domain.Briefing) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.briefings[b.ID]; ok {
		return ErrConflict
	}
	b.ObservationIDs = domain.CopyIDs(b.ObservationIDs)
	b.TagCounts = copyCounts(b.TagCounts)
	r.briefings[b.ID] = b
	return nil
}
func (r *MemoryRepository) GetBriefing(id string) (domain.Briefing, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	b, ok := r.briefings[id]
	if !ok {
		return domain.Briefing{}, ErrNotFound
	}
	b.ObservationIDs = domain.CopyIDs(b.ObservationIDs)
	b.TagCounts = copyCounts(b.TagCounts)
	return b, nil
}
func (r *MemoryRepository) AppendEvent(e domain.JournalEvent) domain.JournalEvent {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.sequence++
	e.Sequence = r.sequence
	r.events = append(r.events, e)
	return e
}
func (r *MemoryRepository) Events() []domain.JournalEvent {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return append([]domain.JournalEvent(nil), r.events...)
}
func copyCounts(in map[string]int) map[string]int {
	out := map[string]int{}
	for k, v := range in {
		out[k] = v
	}
	return out
}

func (r *MemoryRepository) EventCount() int { r.mu.RLock(); defer r.mu.RUnlock(); return len(r.events) }
func (r *MemoryRepository) LastEvent() domain.JournalEvent {
	r.mu.RLock()
	defer r.mu.RUnlock()
	if len(r.events) == 0 {
		return domain.JournalEvent{}
	}
	return r.events[len(r.events)-1]
}
func (r *MemoryRepository) EventKinds() []string {
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := []string{}
	seen := map[string]bool{}
	for _, e := range r.events {
		if !seen[e.Kind] {
			seen[e.Kind] = true
			out = append(out, e.Kind)
		}
	}
	return out
}
