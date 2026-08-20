package main

import (
	"example.com/observatory-notebook/internal/audit"
	"example.com/observatory-notebook/internal/briefing"
	"example.com/observatory-notebook/internal/catalog"
	"example.com/observatory-notebook/internal/clock"
	"example.com/observatory-notebook/internal/codec"
	"example.com/observatory-notebook/internal/config"
	"example.com/observatory-notebook/internal/domain"
	"example.com/observatory-notebook/internal/events"
	"example.com/observatory-notebook/internal/format"
	"example.com/observatory-notebook/internal/health"
	"example.com/observatory-notebook/internal/httpapi"
	"example.com/observatory-notebook/internal/ingest"
	"example.com/observatory-notebook/internal/metrics"
	"example.com/observatory-notebook/internal/policy"
	"example.com/observatory-notebook/internal/review"
	"example.com/observatory-notebook/internal/store"
	"example.com/observatory-notebook/internal/transport"
	"example.com/observatory-notebook/internal/workflow"
	"log"
	"net/http"
)

var _ = audit.Build
var _ = catalog.NewCatalog
var _ = codec.Encode
var _ = config.Load
var _ = format.ObservationLine
var _ = health.Check
var _ = metrics.New
var _ = policy.AllowedTarget
var _ = transport.JSON
var _ = workflow.NewTrace
var _ = workflow.NextStatus

func main() {
	repository := store.NewMemoryRepository()
	bus := events.NewBus()
	validator := domain.NewValidator()
	service := ingest.NewService(repository, bus, validator, clock.Real{})
	reviewer := review.NewService(repository, bus, validator, clock.Real{})
	composer := briefing.NewService(repository, validator, clock.Real{})
	handler := httpapi.New(service, reviewer, composer, repository)
	log.Println("observatory notebook listening on 127.0.0.1:18080")
	if err := http.ListenAndServe("127.0.0.1:18080", handler); err != nil {
		log.Fatal(err)
	}
}

func optionalNotification(bus *events.Bus) { bus.SubscribeOptional(false, nil) }
