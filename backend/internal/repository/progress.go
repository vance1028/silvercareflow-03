package repository

import (
	"context"
	"fmt"

	"eldercare-coordination/internal/domain"
)

func (p *Postgres) PlanProgress(ctx context.Context, planID string) (domain.PlanProgress, error) {
	return planProgress(ctx, p.pool, planID)
}

func planProgress(ctx context.Context, q sqler, planID string) (domain.PlanProgress, error) {
	var progress domain.PlanProgress
	progress.PlanID = planID
	err := q.QueryRow(ctx, `SELECT
		(SELECT count(*) FROM plan_residents WHERE plan_id=$1),
		COALESCE((SELECT sum(required_tasks) FROM plan_residents WHERE plan_id=$1),0),
		count(*) FILTER (WHERE status='completed'),
		count(*) FILTER (WHERE status='accepted'),
		count(*) FILTER (WHERE status='in_progress'),
		count(*) FILTER (WHERE status='verified'),
		count(*) FILTER (WHERE status='rejected'),
		count(*) FILTER (WHERE status='archived')
		FROM care_tasks WHERE plan_id=$1`, planID).Scan(&progress.Residents, &progress.Required, &progress.Completed, &progress.Accepted, &progress.InProgress, &progress.Verified, &progress.Rejected, &progress.Archived)
	if err != nil {
		return domain.PlanProgress{}, fmt.Errorf("plan progress: %w", err)
	}
	return progress, nil
}
