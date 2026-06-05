package models

import (
	"encoding/json"
	"time"
)

const (
	EventStatusNew             = "new"
	EventStatusProcessed       = "processed"
	EventStatusIncidentCreated = "incident_created"
	EventStatusIgnored         = "ignored"

	IncidentStatusOpen       = "open"
	IncidentStatusInProgress = "in_progress"
	IncidentStatusResolved   = "resolved"
	IncidentStatusClosed     = "closed"
)

type IncomingEvent struct {
	Source     string          `json:"source"`
	EventType  string          `json:"event_type"`
	Severity   string          `json:"severity"`
	OccurredAt time.Time       `json:"occurred_at"`
	Payload    json.RawMessage `json:"payload"`
}

type Event struct {
	ID          int64           `json:"id"`
	Source      string          `json:"source"`
	EventType   string          `json:"event_type"`
	Severity    string          `json:"severity"`
	OccurredAt  time.Time       `json:"occurred_at"`
	ReceivedAt  time.Time       `json:"received_at"`
	Payload     json.RawMessage `json:"payload"`
	Status      string          `json:"status"`
	ProcessedAt *time.Time      `json:"processed_at,omitempty"`
}

type RuleCondition struct {
	Field    string      `json:"field"`
	Operator string      `json:"operator"`
	Value    interface{} `json:"value"`
}

type AnalysisRule struct {
	ID               int              `json:"id"`
	Name             string           `json:"name"`
	Description      *string          `json:"description,omitempty"`
	EventType        *string          `json:"event_type,omitempty"`
	Severity         *string          `json:"severity,omitempty"`
	Conditions       []RuleCondition  `json:"conditions"`
	IncidentSeverity string           `json:"incident_severity"`
	IsActive         bool             `json:"is_active"`
	CreatedAt        time.Time        `json:"created_at"`
	UpdatedAt        time.Time        `json:"updated_at"`
}

type Incident struct {
	ID          int64      `json:"id"`
	EventID     *int64     `json:"event_id,omitempty"`
	RuleID      *int       `json:"rule_id,omitempty"`
	Title       string     `json:"title"`
	Description *string    `json:"description,omitempty"`
	Severity    string     `json:"severity"`
	Status      string     `json:"status"`
	Source      *string    `json:"source,omitempty"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
}

type User struct {
	ID           int    `json:"id"`
	Email        string `json:"email"`
	PasswordHash string `json:"-"`
	Role         string `json:"role"`
}

type AuditLogEntry struct {
	ID         int64           `json:"id"`
	UserID     *int            `json:"user_id,omitempty"`
	UserEmail  *string         `json:"user_email,omitempty"`
	Action     string          `json:"action"`
	EntityType *string         `json:"entity_type,omitempty"`
	EntityID   *int64          `json:"entity_id,omitempty"`
	Details    json.RawMessage `json:"details"`
	CreatedAt  time.Time       `json:"created_at"`
}

type DashboardSummary struct {
	EventsTotal      int64            `json:"events_total"`
	EventsToday      int64            `json:"events_today"`
	IncidentsOpen    int64            `json:"incidents_open"`
	IncidentsTotal   int64            `json:"incidents_total"`
	EventsBySeverity map[string]int64 `json:"events_by_severity"`
	IncidentsByStatus map[string]int64 `json:"incidents_by_status"`
	RecentEvents     []Event          `json:"recent_events"`
	RecentIncidents  []Incident       `json:"recent_incidents"`
}

type KafkaEventMessage struct {
	EventID    int64           `json:"event_id"`
	Source     string          `json:"source"`
	EventType  string          `json:"event_type"`
	Severity   string          `json:"severity"`
	OccurredAt time.Time       `json:"occurred_at"`
	Payload    json.RawMessage `json:"payload"`
}
