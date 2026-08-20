package store

import "example.com/observatory-notebook/internal/domain"

func (r *MemoryRepository) UpdateObservation(o domain.Observation) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.observations[o.ID]; !ok {
		return ErrNotFound
	}
	r.observations[o.ID] = o.Clone()
	return nil
}
