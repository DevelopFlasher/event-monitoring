package repository

import (
	"context"
	"encoding/json"

	"github.com/event-monitoring/internal/models"
	"github.com/jackc/pgx/v5/pgxpool"
)

type RuleRepository struct {
	pool *pgxpool.Pool
}

func NewRuleRepository(pool *pgxpool.Pool) *RuleRepository {
	return &RuleRepository{pool: pool}
}

func (r *RuleRepository) ListActive(ctx context.Context) ([]models.AnalysisRule, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT id, name, description, event_type, severity, conditions, incident_severity, is_active, created_at, updated_at
		FROM analysis_rules WHERE is_active = true ORDER BY id
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var list []models.AnalysisRule
	for rows.Next() {
		rule, err := scanRuleRow(rows)
		if err != nil {
			return nil, err
		}
		list = append(list, *rule)
	}
	return list, rows.Err()
}

func (r *RuleRepository) ListAll(ctx context.Context) ([]models.AnalysisRule, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT id, name, description, event_type, severity, conditions, incident_severity, is_active, created_at, updated_at
		FROM analysis_rules ORDER BY id
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var list []models.AnalysisRule
	for rows.Next() {
		rule, err := scanRuleRow(rows)
		if err != nil {
			return nil, err
		}
		list = append(list, *rule)
	}
	return list, rows.Err()
}

func (r *RuleRepository) GetByID(ctx context.Context, id int) (*models.AnalysisRule, error) {
	row := r.pool.QueryRow(ctx, `
		SELECT id, name, description, event_type, severity, conditions, incident_severity, is_active, created_at, updated_at
		FROM analysis_rules WHERE id = $1
	`, id)
	return scanRuleRow(row)
}

type RuleUpsertInput struct {
	Name             string
	Description      string
	EventType        *string
	Severity         *string
	Conditions       []models.RuleCondition
	IncidentSeverity string
	IsActive         bool
}

func (r *RuleRepository) Create(ctx context.Context, in RuleUpsertInput) (int, error) {
	condJSON, err := json.Marshal(in.Conditions)
	if err != nil {
		return 0, err
	}
	var id int
	err = r.pool.QueryRow(ctx, `
		INSERT INTO analysis_rules (name, description, event_type, severity, conditions, incident_severity, is_active)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		RETURNING id
	`, in.Name, nullIfEmpty(in.Description), in.EventType, in.Severity, condJSON, in.IncidentSeverity, in.IsActive).Scan(&id)
	return id, err
}

func (r *RuleRepository) Update(ctx context.Context, id int, in RuleUpsertInput) error {
	condJSON, err := json.Marshal(in.Conditions)
	if err != nil {
		return err
	}
	_, err = r.pool.Exec(ctx, `
		UPDATE analysis_rules
		SET name = $2, description = $3, event_type = $4, severity = $5,
		    conditions = $6, incident_severity = $7, is_active = $8, updated_at = NOW()
		WHERE id = $1
	`, id, in.Name, nullIfEmpty(in.Description), in.EventType, in.Severity, condJSON, in.IncidentSeverity, in.IsActive)
	return err
}

func nullIfEmpty(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}
