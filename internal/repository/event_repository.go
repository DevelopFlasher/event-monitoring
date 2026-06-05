package repository

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/event-monitoring/internal/models"
	"github.com/jackc/pgx/v5/pgxpool"
)

type EventRepository struct {
	pool *pgxpool.Pool
}

func NewEventRepository(pool *pgxpool.Pool) *EventRepository {
	return &EventRepository{pool: pool}
}

func (r *EventRepository) Create(ctx context.Context, e models.IncomingEvent) (int64, error) {
	payload := e.Payload
	if len(payload) == 0 {
		payload = json.RawMessage(`{}`)
	}
	var id int64
	err := r.pool.QueryRow(ctx, `
		INSERT INTO events (source, event_type, severity, occurred_at, payload, status)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING id
	`, e.Source, e.EventType, e.Severity, e.OccurredAt, payload, models.EventStatusNew).Scan(&id)
	return id, err
}

func (r *EventRepository) GetByID(ctx context.Context, id int64) (*models.Event, error) {
	return r.scanOne(ctx, `SELECT id, source, event_type, severity, occurred_at, received_at, payload, status, processed_at FROM events WHERE id = $1`, id)
}

func (r *EventRepository) List(ctx context.Context, filter EventFilter) ([]models.Event, error) {
	query, args := buildEventListQuery(filter)
	rows, err := r.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var list []models.Event
	for rows.Next() {
		ev, err := scanEventRow(rows)
		if err != nil {
			return nil, err
		}
		list = append(list, *ev)
	}
	return list, rows.Err()
}

func (r *EventRepository) UpdateStatus(ctx context.Context, id int64, status string) error {
	_, err := r.pool.Exec(ctx, `
		UPDATE events SET status = $2, processed_at = COALESCE(processed_at, NOW()) WHERE id = $1
	`, id, status)
	return err
}

func (r *EventRepository) scanOne(ctx context.Context, query string, id int64) (*models.Event, error) {
	row := r.pool.QueryRow(ctx, query, id)
	return scanEventRow(row)
}

type EventFilter struct {
	Source    string
	EventType string
	Severity  string
	Status    string
	From      *time.Time
	To        *time.Time
	Limit     int
	Offset    int
}

func buildEventListQuery(f EventFilter) (string, []interface{}) {
	var conds []string
	var args []interface{}
	n := 1
	add := func(sql string, val interface{}) {
		conds = append(conds, fmt.Sprintf(sql, n))
		args = append(args, val)
		n++
	}
	if f.Source != "" {
		add("source = $%d", f.Source)
	}
	if f.EventType != "" {
		add("event_type = $%d", f.EventType)
	}
	if f.Severity != "" {
		add("severity = $%d", f.Severity)
	}
	if f.Status != "" {
		add("status = $%d", f.Status)
	}
	if f.From != nil {
		add("occurred_at >= $%d", *f.From)
	}
	if f.To != nil {
		add("occurred_at <= $%d", *f.To)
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
		SELECT id, source, event_type, severity, occurred_at, received_at, payload, status, processed_at
		FROM events %s ORDER BY occurred_at DESC LIMIT %d OFFSET %d
	`, where, limit, offset)
	return query, args
}
