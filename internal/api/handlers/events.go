package handlers

import (
	"net/http"
	"strconv"
	"time"

	"github.com/event-monitoring/internal/httputil"
	"github.com/event-monitoring/internal/repository"
	"github.com/go-chi/chi/v5"
)

type EventHandler struct {
	events *repository.EventRepository
}

func NewEventHandler(events *repository.EventRepository) *EventHandler {
	return &EventHandler{events: events}
}

func (h *EventHandler) List(w http.ResponseWriter, r *http.Request) {
	filter := repository.EventFilter{
		Source:    r.URL.Query().Get("source"),
		EventType: r.URL.Query().Get("event_type"),
		Severity:  r.URL.Query().Get("severity"),
		Status:    r.URL.Query().Get("status"),
		From:      parseTimeQuery(r, "from"),
		To:        parseTimeQuery(r, "to"),
		Limit:     parseIntDefault(r.URL.Query().Get("limit"), 100),
		Offset:    parseIntDefault(r.URL.Query().Get("offset"), 0),
	}
	list, err := h.events.List(r.Context(), filter)
	if err != nil {
		httputil.Error(w, http.StatusInternalServerError, "failed to list events")
		return
	}
	httputil.JSON(w, http.StatusOK, map[string]interface{}{"items": list})
}

func (h *EventHandler) Get(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		httputil.Error(w, http.StatusBadRequest, "invalid id")
		return
	}
	ev, err := h.events.GetByID(r.Context(), id)
	if err != nil {
		httputil.Error(w, http.StatusNotFound, "event not found")
		return
	}
	httputil.JSON(w, http.StatusOK, ev)
}

func parseTimeQuery(r *http.Request, key string) *time.Time {
	v := r.URL.Query().Get(key)
	if v == "" {
		return nil
	}
	t, err := time.Parse(time.RFC3339, v)
	if err != nil {
		return nil
	}
	return &t
}

func parseIntDefault(s string, def int) int {
	if s == "" {
		return def
	}
	n, err := strconv.Atoi(s)
	if err != nil {
		return def
	}
	return n
}
