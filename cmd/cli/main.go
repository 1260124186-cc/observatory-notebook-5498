package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"time"

	"example.com/observatory-notebook/internal/briefing"
	"example.com/observatory-notebook/internal/clock"
	"example.com/observatory-notebook/internal/domain"
	"example.com/observatory-notebook/internal/events"
	"example.com/observatory-notebook/internal/ingest"
	"example.com/observatory-notebook/internal/review"
	"example.com/observatory-notebook/internal/store"
)

type runtimeServices struct {
	ingest   *ingest.Service
	review   *review.Service
	briefing *briefing.Service
}

func main() {
	workflowName := flag.String("workflow", "record", "record, review, or briefing")
	flag.Parse()
	result, err := run(*workflowName)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	_ = enc.Encode(result)
}

func newServices() runtimeServices {
	repository := store.NewMemoryRepository()
	bus := events.NewBus()
	validator := domain.NewValidator()
	fixed := clock.Fixed{Value: time.Date(2026, 8, 20, 12, 0, 0, 0, time.UTC)}
	return runtimeServices{ingest: ingest.NewService(repository, bus, validator, fixed), review: review.NewService(repository, bus, validator, fixed), briefing: briefing.NewService(repository, validator, fixed)}
}

func run(name string) (any, error) {
	s := newServices()
	o, err := s.ingest.Create(domain.Observation{ID: "cli-sirius", Target: "Sirius", ObservedAt: time.Date(2026, 8, 20, 10, 0, 0, 0, time.UTC), Site: "ridge-1", Description: "bright point", Tags: []string{"Star", "bright"}})
	if err != nil {
		return nil, err
	}
	switch name {
	case "record":
		return map[string]any{"workflow": "record-observation", "id": o.ID, "status": o.Status, "target": o.Target}, nil
	case "review":
		updated, reviewErr := s.review.Apply(o.ID, domain.Review{Decision: domain.StatusAccepted, Reviewer: "cli-auditor", Note: "clear evidence"})
		if reviewErr != nil {
			return nil, reviewErr
		}
		return map[string]any{"workflow": "review-observation", "id": updated.ID, "status": updated.Status}, nil
	case "briefing":
		if _, reviewErr := s.review.Apply(o.ID, domain.Review{Decision: domain.StatusAccepted, Reviewer: "cli-auditor", Note: "clear evidence"}); reviewErr != nil {
			return nil, reviewErr
		}
		b, briefingErr := s.briefing.Compose(time.Date(2026, 8, 20, 0, 0, 0, 0, time.UTC), time.Date(2026, 8, 21, 0, 0, 0, 0, time.UTC))
		if briefingErr != nil {
			return nil, briefingErr
		}
		return map[string]any{"workflow": "compose-briefing", "id": b.ID, "observations": b.ObservationIDs, "tags": b.TagCounts, "top_tag": briefing.TopTag(b.TagCounts)}, nil
	default:
		return nil, fmt.Errorf("unknown workflow %q", name)
	}
}
