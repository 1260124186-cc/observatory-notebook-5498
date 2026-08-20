package domain

import (
	"errors"
	"strings"
	"time"
)

type ObservationStatus string

const (
	StatusPending  ObservationStatus = "pending"
	StatusAccepted ObservationStatus = "accepted"
	StatusRejected ObservationStatus = "rejected"
)

type Observation struct {
	ID          string            `json:"id"`
	Target      string            `json:"target"`
	ObservedAt  time.Time         `json:"observed_at"`
	Site        string            `json:"site"`
	Description string            `json:"description"`
	Tags        []string          `json:"tags"`
	Status      ObservationStatus `json:"status"`
	CreatedAt   time.Time         `json:"created_at"`
	UpdatedAt   time.Time         `json:"updated_at"`
}

type Review struct {
	ID            string            `json:"id"`
	ObservationID string            `json:"observation_id"`
	Decision      ObservationStatus `json:"decision"`
	Reviewer      string            `json:"reviewer"`
	Note          string            `json:"note"`
	CreatedAt     time.Time         `json:"created_at"`
}
type Briefing struct {
	ID             string         `json:"id"`
	From           time.Time      `json:"from"`
	To             time.Time      `json:"to"`
	ObservationIDs []string       `json:"observation_ids"`
	TagCounts      map[string]int `json:"tag_counts"`
	CreatedAt      time.Time      `json:"created_at"`
}
type JournalEvent struct {
	Sequence      uint64            `json:"sequence"`
	Kind          string            `json:"kind"`
	ObservationID string            `json:"observation_id"`
	From          ObservationStatus `json:"from"`
	To            ObservationStatus `json:"to"`
	At            time.Time         `json:"at"`
}

func (o Observation) Validate() error {
	if strings.TrimSpace(o.Target) == "" {
		return errors.New("target is required")
	}
	if o.ObservedAt.IsZero() {
		return errors.New("observed_at is required")
	}
	if strings.TrimSpace(o.Site) == "" {
		return errors.New("site is required")
	}
	if strings.TrimSpace(o.Description) == "" {
		return errors.New("description is required")
	}
	if o.Status != "" && o.Status != StatusPending && o.Status != StatusAccepted && o.Status != StatusRejected {
		return errors.New("invalid status")
	}
	return nil
}
func (o Observation) Clone() Observation { o.Tags = append([]string(nil), o.Tags...); return o }
func (r Review) Validate() error {
	if r.Decision != StatusAccepted && r.Decision != StatusRejected {
		return errors.New("decision must be accepted or rejected")
	}
	if strings.TrimSpace(r.Reviewer) == "" {
		return errors.New("reviewer is required")
	}
	return nil
}

func (e JournalEvent) IsCreation() bool    { return e.Kind == "observation.created" }
func (e JournalEvent) IsReview() bool      { return e.Kind == "observation.reviewed" }
func (e JournalEvent) Transitioned() bool  { return e.From != e.To }
func (e JournalEvent) Subject() string     { return e.ObservationID }
func (e JournalEvent) SequenceKey() string { return e.Kind + ":" + e.ObservationID }
