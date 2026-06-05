package handlers

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/event-monitoring/internal/auth"
	"github.com/event-monitoring/internal/httputil"
	"github.com/event-monitoring/internal/repository"
	"github.com/go-chi/chi/v5"
)

type IncidentHandler struct {
	incidents *repository.IncidentRepository
	audit     *repository.AuditRepository
}

func NewIncidentHandler(incidents *repository.IncidentRepository, audit *repository.AuditRepository) *IncidentHandler {
	return &IncidentHandler{incidents: incidents, audit: audit}
}

func (h *IncidentHandler) List(w http.ResponseWriter, r *http.Request) {
	filter := repository.IncidentFilter{
		Status:   r.URL.Query().Get("status"),
		Severity: r.URL.Query().Get("severity"),
		Source:   r.URL.Query().Get("source"),
		From:     parseTimeQuery(r, "from"),
		To:       parseTimeQuery(r, "to"),
		Limit:    parseIntDefault(r.URL.Query().Get("limit"), 100),
		Offset:   parseIntDefault(r.URL.Query().Get("offset"), 0),
	}
	list, err := h.incidents.List(r.Context(), filter)
	if err != nil {
		httputil.Error(w, http.StatusInternalServerError, "failed to list incidents")
		return
	}
	httputil.JSON(w, http.StatusOK, map[string]interface{}{"items": list})
}

func (h *IncidentHandler) Get(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		httputil.Error(w, http.StatusBadRequest, "invalid id")
		return
	}
	inc, err := h.incidents.GetByID(r.Context(), id)
	if err != nil {
		httputil.Error(w, http.StatusNotFound, "incident not found")
		return
	}
	httputil.JSON(w, http.StatusOK, inc)
}

type statusUpdateRequest struct {
	Status  string `json:"status"`
	Comment string `json:"comment"`
}

func (h *IncidentHandler) UpdateStatus(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		httputil.Error(w, http.StatusBadRequest, "invalid id")
		return
	}
	var req statusUpdateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.Status == "" {
		httputil.Error(w, http.StatusBadRequest, "status is required")
		return
	}
	inc, err := h.incidents.GetByID(r.Context(), id)
	if err != nil {
		httputil.Error(w, http.StatusNotFound, "incident not found")
		return
	}
	if err := h.incidents.UpdateStatus(r.Context(), id, req.Status); err != nil {
		httputil.Error(w, http.StatusInternalServerError, "update failed")
		return
	}
	claims, _ := auth.FromContext(r.Context())
	uid := claims.UserID
	_ = h.audit.Create(r.Context(), repository.AuditInput{
		UserID:     &uid,
		UserEmail:  claims.Email,
		Action:     "incident_status_changed",
		EntityType: "incident",
		EntityID:   id,
		Details: map[string]interface{}{
			"old_status": inc.Status,
			"new_status": req.Status,
			"comment":    req.Comment,
		},
	})
	httputil.JSON(w, http.StatusOK, map[string]string{"status": req.Status})
}

func (h *IncidentHandler) AuditHistory(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		httputil.Error(w, http.StatusBadRequest, "invalid id")
		return
	}
	list, err := h.audit.ListByEntity(r.Context(), "incident", id)
	if err != nil {
		httputil.Error(w, http.StatusInternalServerError, "failed to load audit log")
		return
	}
	httputil.JSON(w, http.StatusOK, map[string]interface{}{"items": list})
}
