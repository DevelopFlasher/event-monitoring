package repository

import (
	"encoding/json"

	"github.com/event-monitoring/internal/models"
	"github.com/jackc/pgx/v5/pgtype"
)

type scannable interface {
	Scan(dest ...any) error
}

func scanEventRow(row scannable) (*models.Event, error) {
	var e models.Event
	var processedAt pgtype.Timestamptz
	err := row.Scan(
		&e.ID, &e.Source, &e.EventType, &e.Severity,
		&e.OccurredAt, &e.ReceivedAt, &e.Payload, &e.Status, &processedAt,
	)
	if err != nil {
		return nil, err
	}
	if processedAt.Valid {
		e.ProcessedAt = &processedAt.Time
	}
	if len(e.Payload) == 0 {
		e.Payload = json.RawMessage(`{}`)
	}
	return &e, nil
}

func scanIncidentRow(row scannable) (*models.Incident, error) {
	var inc models.Incident
	var eventID pgtype.Int8
	var ruleID pgtype.Int4
	var desc pgtype.Text
	var source pgtype.Text
	err := row.Scan(
		&inc.ID, &eventID, &ruleID, &inc.Title, &desc,
		&inc.Severity, &inc.Status, &source, &inc.CreatedAt, &inc.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	if eventID.Valid {
		inc.EventID = &eventID.Int64
	}
	if ruleID.Valid {
		rid := int(ruleID.Int32)
		inc.RuleID = &rid
	}
	if desc.Valid {
		inc.Description = &desc.String
	}
	if source.Valid {
		s := source.String
		inc.Source = &s
	}
	return &inc, nil
}

func scanRuleRow(row scannable) (*models.AnalysisRule, error) {
	var rule models.AnalysisRule
	var desc pgtype.Text
	var eventType pgtype.Text
	var severity pgtype.Text
	var condJSON []byte
	err := row.Scan(
		&rule.ID, &rule.Name, &desc, &eventType, &severity,
		&condJSON, &rule.IncidentSeverity, &rule.IsActive, &rule.CreatedAt, &rule.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	if desc.Valid {
		rule.Description = &desc.String
	}
	if eventType.Valid {
		rule.EventType = &eventType.String
	}
	if severity.Valid {
		rule.Severity = &severity.String
	}
	if err := json.Unmarshal(condJSON, &rule.Conditions); err != nil {
		rule.Conditions = []models.RuleCondition{}
	}
	return &rule, nil
}

func scanAuditRow(row scannable) (*models.AuditLogEntry, error) {
	var a models.AuditLogEntry
	var userID pgtype.Int4
	var email pgtype.Text
	var entityType pgtype.Text
	var entityID pgtype.Int8
	err := row.Scan(
		&a.ID, &userID, &email, &a.Action, &entityType, &entityID, &a.Details, &a.CreatedAt,
	)
	if err != nil {
		return nil, err
	}
	if userID.Valid {
		uid := int(userID.Int32)
		a.UserID = &uid
	}
	if email.Valid {
		a.UserEmail = &email.String
	}
	if entityType.Valid {
		a.EntityType = &entityType.String
	}
	if entityID.Valid {
		a.EntityID = &entityID.Int64
	}
	return &a, nil
}
