package handlers

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/event-monitoring/internal/auth"
	"github.com/event-monitoring/internal/httputil"
	"github.com/event-monitoring/internal/models"
	"github.com/event-monitoring/internal/repository"
	"github.com/go-chi/chi/v5"
)

type RuleHandler struct {
	rules *repository.RuleRepository
	audit *repository.AuditRepository
}

func NewRuleHandler(rules *repository.RuleRepository, audit *repository.AuditRepository) *RuleHandler {
	return &RuleHandler{rules: rules, audit: audit}
}

func (h *RuleHandler) List(w http.ResponseWriter, r *http.Request) {
	list, err := h.rules.ListAll(r.Context())
	if err != nil {
		httputil.Error(w, http.StatusInternalServerError, "failed to list rules")
		return
	}
	httputil.JSON(w, http.StatusOK, map[string]interface{}{"items": list})
}

func (h *RuleHandler) Get(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(chi.URLParam(r, "id"))
	if err != nil {
		httputil.Error(w, http.StatusBadRequest, "invalid id")
		return
	}
	rule, err := h.rules.GetByID(r.Context(), id)
	if err != nil {
		httputil.Error(w, http.StatusNotFound, "rule not found")
		return
	}
	httputil.JSON(w, http.StatusOK, rule)
}

type ruleRequest struct {
	Name             string                 `json:"name"`
	Description      string                 `json:"description"`
	EventType        *string                `json:"event_type"`
	Severity         *string                `json:"severity"`
	Conditions       []models.RuleCondition `json:"conditions"`
	IncidentSeverity string                 `json:"incident_severity"`
	IsActive         bool                   `json:"is_active"`
}

func (h *RuleHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req ruleRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.Name == "" {
		httputil.Error(w, http.StatusBadRequest, "invalid rule data")
		return
	}
	if req.IncidentSeverity == "" {
		req.IncidentSeverity = "high"
	}
	if !isIncidentSeverityAllowed(req.IncidentSeverity) {
		httputil.Error(w, http.StatusBadRequest, "incident_severity must be high or critical")
		return
	}
	in := repository.RuleUpsertInput{
		Name:             req.Name,
		Description:      req.Description,
		EventType:        req.EventType,
		Severity:         req.Severity,
		Conditions:       req.Conditions,
		IncidentSeverity: req.IncidentSeverity,
		IsActive:         req.IsActive,
	}
	id, err := h.rules.Create(r.Context(), in)
	if err != nil {
		httputil.Error(w, http.StatusInternalServerError, "create failed")
		return
	}
	h.logRuleAction(r, "rule_created", int64(id), req.Name)
	httputil.JSON(w, http.StatusCreated, map[string]int{"id": id})
}

func (h *RuleHandler) Update(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(chi.URLParam(r, "id"))
	if err != nil {
		httputil.Error(w, http.StatusBadRequest, "invalid id")
		return
	}
	var req ruleRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.Name == "" {
		httputil.Error(w, http.StatusBadRequest, "invalid rule data")
		return
	}
	if req.IncidentSeverity == "" {
		req.IncidentSeverity = "high"
	}
	if !isIncidentSeverityAllowed(req.IncidentSeverity) {
		httputil.Error(w, http.StatusBadRequest, "incident_severity must be high or critical")
		return
	}
	in := repository.RuleUpsertInput{
		Name:             req.Name,
		Description:      req.Description,
		EventType:        req.EventType,
		Severity:         req.Severity,
		Conditions:       req.Conditions,
		IncidentSeverity: req.IncidentSeverity,
		IsActive:         req.IsActive,
	}
	if err := h.rules.Update(r.Context(), id, in); err != nil {
		httputil.Error(w, http.StatusInternalServerError, "update failed")
		return
	}
	h.logRuleAction(r, "rule_updated", int64(id), req.Name)
	httputil.JSON(w, http.StatusOK, map[string]string{"status": "updated"})
}

func isIncidentSeverityAllowed(severity string) bool {
	return severity == "high" || severity == "critical"
}

func (h *RuleHandler) logRuleAction(r *http.Request, action string, id int64, name string) {
	claims, ok := auth.FromContext(r.Context())
	if !ok {
		return
	}
	uid := claims.UserID
	_ = h.audit.Create(r.Context(), repository.AuditInput{
		UserID:     &uid,
		UserEmail:  claims.Email,
		Action:     action,
		EntityType: "analysis_rule",
		EntityID:   id,
		Details:    map[string]interface{}{"name": name},
	})
}
