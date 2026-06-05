package repository

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/event-monitoring/internal/models"
	"github.com/jackc/pgx/v5/pgxpool"
)

type IncidentRepository struct {
	pool *pgxpool.Pool
}

func NewIncidentRepository(pool *pgxpool.Pool) *IncidentRepository {
	return &IncidentRepository{pool: pool}
}

type CreateIncidentInput struct {
	EventID     int64
	RuleID      int
	Title       string
	Description string
	Severity    string
	Source      string
}

func (r *IncidentRepository) Create(ctx context.Context, in CreateIncidentInput) (int64, error) {
	var id int64
	err := r.pool.QueryRow(ctx, `
		INSERT INTO incidents (event_id, rule_id, title, description, severity, status, source)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		RETURNING id
	`, in.EventID, in.RuleID, in.Title, in.Description, in.Severity, models.IncidentStatusOpen, in.Source).Scan(&id)
	return id, err
}

func (r *IncidentRepository) GetByID(ctx context.Context, id int64) (*models.Incident, error) {
	row := r.pool.QueryRow(ctx, `
		SELECT id, event_id, rule_id, title, description, severity, status, source, created_at, updated_at
		FROM incidents WHERE id = $1
	`, id)
	return scanIncidentRow(row)
}

func (r *IncidentRepository) UpdateStatus(ctx context.Context, id int64, status string) error {
	_, err := r.pool.Exec(ctx, `
		UPDATE incidents SET status = $2, updated_at = NOW() WHERE id = $1
	`, id, status)
	return err
}

type IncidentFilter struct {
	Status   string
	Severity string
	Source   string
	From     *time.Time
	To       *time.Time
	Limit    int
	Offset   int
}

func (r *IncidentRepository) List(ctx context.Context, f IncidentFilter) ([]models.Incident, error) {
	query, args := buildIncidentListQuery(f)
	rows, err := r.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var list []models.Incident
	for rows.Next() {
		inc, err := scanIncidentRow(rows)
		if err != nil {
			return nil, err
		}
		list = append(list, *inc)
	}
	return list, rows.Err()
}

func buildIncidentListQuery(f IncidentFilter) (string, []interface{}) {
	var conds []string
	var args []interface{}
	n := 1
	add := func(sql string, val interface{}) {
		conds = append(conds, fmt.Sprintf(sql, n))
		args = append(args, val)
		n++
	}
	if f.Status != "" {
		add("status = $%d", f.Status)
	}
	if f.Severity != "" {
		add("severity = $%d", f.Severity)
	}
	if f.Source != "" {
		add("source = $%d", f.Source)
	}
	if f.From != nil {
		add("created_at >= $%d", *f.From)
	}
	if f.To != nil {
		add("created_at <= $%d", *f.To)
	}
	limit := f.Limit
	if limit <= 0 {
		limit = 100
	}
	offset := f.Offset
	if offset < 0 {
		offset = 0
	}
	where := ""
	if len(conds) > 0 {
		where = "WHERE " + strings.Join(conds, " AND ")
	}
	query := fmt.Sprintf(`
		SELECT id, event_id, rule_id, title, description, severity, status, source, created_at, updated_at
		FROM incidents %s ORDER BY created_at DESC LIMIT %d OFFSET %d
	`, where, limit, offset)
	return query, args
}
