package repository

import (
	"context"

	"github.com/event-monitoring/internal/models"
	"github.com/jackc/pgx/v5/pgxpool"
)

type DashboardRepository struct {
	pool *pgxpool.Pool
	events   *EventRepository
	incidents *IncidentRepository
}

func NewDashboardRepository(pool *pgxpool.Pool) *DashboardRepository {
	return &DashboardRepository{
		pool:      pool,
		events:    NewEventRepository(pool),
		incidents: NewIncidentRepository(pool),
	}
}

func (r *DashboardRepository) Summary(ctx context.Context) (*models.DashboardSummary, error) {
	s := &models.DashboardSummary{
		EventsBySeverity:  make(map[string]int64),
		IncidentsByStatus: make(map[string]int64),
	}
	_ = r.pool.QueryRow(ctx, `SELECT COUNT(*) FROM events`).Scan(&s.EventsTotal)
	_ = r.pool.QueryRow(ctx, `SELECT COUNT(*) FROM events WHERE received_at >= CURRENT_DATE`).Scan(&s.EventsToday)
	_ = r.pool.QueryRow(ctx, `SELECT COUNT(*) FROM incidents WHERE status IN ('open', 'in_progress')`).Scan(&s.IncidentsOpen)
	_ = r.pool.QueryRow(ctx, `SELECT COUNT(*) FROM incidents`).Scan(&s.IncidentsTotal)

	rows, err := r.pool.Query(ctx, `SELECT severity, COUNT(*) FROM events GROUP BY severity`)
	if err == nil {
		defer rows.Close()
		for rows.Next() {
			var sev string
			var cnt int64
			if rows.Scan(&sev, &cnt) == nil {
				s.EventsBySeverity[sev] = cnt
			}
		}
	}

	rows2, err := r.pool.Query(ctx, `SELECT status, COUNT(*) FROM incidents GROUP BY status`)
	if err == nil {
		defer rows2.Close()
		for rows2.Next() {
			var st string
			var cnt int64
			if rows2.Scan(&st, &cnt) == nil {
				s.IncidentsByStatus[st] = cnt
			}
		}
	}

	recentEvents, _ := r.events.List(ctx, EventFilter{Limit: 5})
	recentIncidents, _ := r.incidents.List(ctx, IncidentFilter{Limit: 5})
	s.RecentEvents = recentEvents
	s.RecentIncidents = recentIncidents
	return s, nil
}
