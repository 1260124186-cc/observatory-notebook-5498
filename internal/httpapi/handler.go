package httpapi

import (
	"encoding/json"
	"example.com/observatory-notebook/internal/briefing"
	"example.com/observatory-notebook/internal/domain"
	"example.com/observatory-notebook/internal/ingest"
	"example.com/observatory-notebook/internal/review"
	"example.com/observatory-notebook/internal/store"
	"net/http"
	"strings"
	"time"
)

type Handler struct {
	ingest   *ingest.Service
	review   *review.Service
	briefing *briefing.Service
	repo     store.Repository
}

func New(i *ingest.Service, r *review.Service, b *briefing.Service, repo store.Repository) http.Handler {
	return &Handler{ingest: i, review: r, briefing: b, repo: repo}
}
func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	switch {
	case r.URL.Path == "/healthz":
		write(w, 200, map[string]string{"status": "ok"})
	case r.URL.Path == "/observations" && r.Method == http.MethodPost:
		h.createObservation(w, r)
	case r.URL.Path == "/observations" && r.Method == http.MethodGet:
		h.listObservations(w, r)
	case strings.HasPrefix(r.URL.Path, "/observations/") && strings.HasSuffix(r.URL.Path, "/review") && r.Method == http.MethodPost:
		h.createReview(w, r)
	case r.URL.Path == "/briefings" && r.Method == http.MethodPost:
		h.createBriefing(w, r)
	case strings.HasPrefix(r.URL.Path, "/briefings/") && r.Method == http.MethodGet:
		h.getBriefing(w, r)
	default:
		write(w, 404, map[string]string{"error": "not found"})
	}
}
func decode(r *http.Request, v any) error { return json.NewDecoder(r.Body).Decode(v) }
func write(w http.ResponseWriter, status int, v any) {
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}
func (h *Handler) createObservation(w http.ResponseWriter, r *http.Request) {
	var o domain.Observation
	if err := decode(r, &o); err != nil {
		write(w, 400, map[string]string{"error": err.Error()})
		return
	}
	o = ingest.Prepare(o)
	saved, err := h.ingest.Create(o)
	if err != nil {
		write(w, 400, map[string]string{"error": err.Error()})
		return
	}
	write(w, 201, saved)
}
func (h *Handler) listObservations(w http.ResponseWriter, r *http.Request) {
	status := domain.ObservationStatus(r.URL.Query().Get("status"))
	write(w, 200, h.ingest.List(status))
}
func (h *Handler) createReview(w http.ResponseWriter, r *http.Request) {
	id := reviewID(r.URL.Path)
	var v domain.Review
	if err := decode(r, &v); err != nil {
		write(w, 400, map[string]string{"error": err.Error()})
		return
	}
	saved, err := h.review.Apply(id, v)
	if err != nil {
		write(w, 400, map[string]string{"error": err.Error()})
		return
	}
	write(w, 200, saved)
}
func reviewID(path string) string {
	return strings.TrimSuffix(strings.TrimPrefix(path, "/observations/"), "/review")
}
func (h *Handler) createBriefing(w http.ResponseWriter, r *http.Request) {
	var req struct {
		From time.Time `json:"from"`
		To   time.Time `json:"to"`
	}
	if err := decode(r, &req); err != nil {
		write(w, 400, map[string]string{"error": err.Error()})
		return
	}
	b, err := h.briefing.Compose(req.From, req.To)
	if err != nil {
		write(w, 400, map[string]string{"error": err.Error()})
		return
	}
	write(w, 201, b)
}
func (h *Handler) getBriefing(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimPrefix(r.URL.Path, "/briefings/")
	b, err := h.briefing.Get(id)
	if err != nil {
		write(w, 404, map[string]string{"error": err.Error()})
		return
	}
	write(w, 200, b)
}
