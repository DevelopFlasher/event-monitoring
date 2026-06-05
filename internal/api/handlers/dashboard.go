package handlers

import (
	"net/http"

	"github.com/event-monitoring/internal/httputil"
	"github.com/event-monitoring/internal/repository"
)

type DashboardHandler struct {
	dashboard *repository.DashboardRepository
	audit     *repository.AuditRepository
}

func NewDashboardHandler(dashboard *repository.DashboardRepository, audit *repository.AuditRepository) *DashboardHandler {
	return &DashboardHandler{dashboard: dashboard, audit: audit}
}

func (h *DashboardHandler) Summary(w http.ResponseWriter, r *http.Request) {
	summary, err := h.dashboard.Summary(r.Context())
	if err != nil {
		httputil.Error(w, http.StatusInternalServerError, "failed to load dashboard")
		return
	}
	httputil.JSON(w, http.StatusOK, summary)
}

func (h *DashboardHandler) AuditLog(w http.ResponseWriter, r *http.Request) {
	list, err := h.audit.ListRecent(r.Context(), 100)
	if err != nil {
		httputil.Error(w, http.StatusInternalServerError, "failed to load audit log")
		return
	}
	httputil.JSON(w, http.StatusOK, map[string]interface{}{"items": list})
}
