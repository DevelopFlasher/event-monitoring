package repository

import (
	"context"
	"encoding/json"

	"github.com/event-monitoring/internal/models"
	"github.com/jackc/pgx/v5/pgxpool"
)

type AuditRepository struct {
	pool *pgxpool.Pool
}

func NewAuditRepository(pool *pgxpool.Pool) *AuditRepository {
	return &AuditRepository{pool: pool}
}

type AuditInput struct {
	UserID     *int
	UserEmail  string
	Action     string
	EntityType string
	EntityID   int64
	Details    map[string]interface{}
}

func (r *AuditRepository) Create(ctx context.Context, in AuditInput) error {
	detailsJSON, err := json.Marshal(in.Details)
	if err != nil {
		detailsJSON = []byte("{}")
	}
	var entityType *string
	if in.EntityType != "" {
		entityType = &in.EntityType
	}
	var entityID *int64
	if in.EntityID > 0 {
		entityID = &in.EntityID
	}
	var userID *int
	if in.UserID != nil {
		userID = in.UserID
	}
	_, err = r.pool.Exec(ctx, `
		INSERT INTO audit_log (user_id, user_email, action, entity_type, entity_id, details)
		VALUES ($1, $2, $3, $4, $5, $6)
	`, userID, in.UserEmail, in.Action, entityType, entityID, detailsJSON)
	return err
}

func (r *AuditRepository) ListByEntity(ctx context.Context, entityType string, entityID int64) ([]models.AuditLogEntry, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT id, user_id, user_email, action, entity_type, entity_id, details, created_at
		FROM audit_log
		WHERE entity_type = $1 AND entity_id = $2
		ORDER BY created_at DESC
	`, entityType, entityID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var list []models.AuditLogEntry
	for rows.Next() {
		a, err := scanAuditRow(rows)
		if err != nil {
			return nil, err
		}
		list = append(list, *a)
	}
	return list, rows.Err()
}

func (r *AuditRepository) ListRecent(ctx context.Context, limit int) ([]models.AuditLogEntry, error) {
	if limit <= 0 {
		limit = 50
	}
	rows, err := r.pool.Query(ctx, `
		SELECT id, user_id, user_email, action, entity_type, entity_id, details, created_at
		FROM audit_log ORDER BY created_at DESC LIMIT $1
	`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var list []models.AuditLogEntry
	for rows.Next() {
		a, err := scanAuditRow(rows)
		if err != nil {
			return nil, err
		}
		list = append(list, *a)
	}
	return list, rows.Err()
}
