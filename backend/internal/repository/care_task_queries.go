package repository

import (
	"context"
	"fmt"
	"time"

	"eldercare-coordination/internal/domain"
)

type CareTaskCounts struct {
	Planned    int
	Completed  int
	Transit    int
	Accepted   int
	InProgress int
	Verified   int
	Rejected   int
	Archived   int
}

func (p *Postgres) CareTaskCounts(ctx context.Context, planID string) (CareTaskCounts, error) {
	var counts CareTaskCounts
	err := p.pool.QueryRow(ctx, `SELECT count(*) FILTER (WHERE status='planned'),count(*) FILTER (WHERE status='completed'),count(*) FILTER (WHERE status='handoff_pending'),count(*) FILTER (WHERE status='accepted'),count(*) FILTER (WHERE status='in_progress'),count(*) FILTER (WHERE status='verified'),count(*) FILTER (WHERE status='rejected'),count(*) FILTER (WHERE status='archived') FROM care_tasks WHERE plan_id=$1`, planID).Scan(&counts.Planned, &counts.Completed, &counts.Transit, &counts.Accepted, &counts.InProgress, &counts.Verified, &counts.Rejected, &counts.Archived)
	if err != nil {
		return CareTaskCounts{}, fmt.Errorf("task counts: %w", err)
	}
	return counts, nil
}

func (p *Postgres) ExpiringCareTasks(ctx context.Context, before time.Time, limit int) ([]domain.CareTask, error) {
	return p.expiringCareTasks(ctx, "", before, limit)
}

func (p *Postgres) ExpiringCareTasksForPlan(ctx context.Context, planID string, before time.Time, limit int) ([]domain.CareTask, error) {
	return p.expiringCareTasks(ctx, planID, before, limit)
}

func (p *Postgres) expiringCareTasks(ctx context.Context, planID string, before time.Time, limit int) ([]domain.CareTask, error) {
	if limit < 1 || limit > 1000 {
		limit = 100
	}
	query := `SELECT id,plan_id,resident_id,task_code,status,completed_at,accepted_at,expires_at,version FROM care_tasks WHERE status NOT IN ('verified','archived') AND expires_at <= $1`
	args := []any{before, limit}
	if planID != "" {
		query += " AND plan_id=$3"
		args = append(args, planID)
	}
	query += " ORDER BY expires_at LIMIT $2"
	rows, err := p.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("expiring care_tasks: %w", err)
	}
	defer rows.Close()
	items := make([]domain.CareTask, 0)
	for rows.Next() {
		var task domain.CareTask
		if err := rows.Scan(&task.ID, &task.PlanID, &task.ResidentID, &task.TaskCode, &task.Status, &task.CompletedAt, &task.AcceptedAt, &task.ExpiresAt, &task.Version); err != nil {
			return nil, fmt.Errorf("scan expiring task: %w", err)
		}
		items = append(items, task)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("read expiring care_tasks: %w", err)
	}
	return items, nil
}
