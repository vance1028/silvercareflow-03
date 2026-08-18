package repository

import (
	"context"
	"fmt"
	"time"

	"eldercare-coordination/internal/domain"
)

func (p *Postgres) OpenInterventionCount(ctx context.Context, planID string) (int, error) {
	var count int
	if err := p.pool.QueryRow(ctx, `SELECT count(*) FROM interventions d JOIN care_tasks s ON s.id=d.care_task_id WHERE s.plan_id=$1 AND d.status IN ('open','in_progress')`, planID).Scan(&count); err != nil {
		return 0, fmt.Errorf("open intervention count: %w", err)
	}
	return count, nil
}

func (p *Postgres) ComplianceReport(ctx context.Context, planID string, now time.Time) (domain.ComplianceReport, error) {
	progress, err := p.PlanProgress(ctx, planID)
	if err != nil {
		return domain.ComplianceReport{}, err
	}
	expiring, err := p.ExpiringCareTasksForPlan(ctx, planID, now.Add(48*time.Hour), 100)
	if err != nil {
		return domain.ComplianceReport{}, err
	}
	count, err := p.OpenInterventionCount(ctx, planID)
	if err != nil {
		return domain.ComplianceReport{}, err
	}
	return domain.ComplianceReport{PlanID: planID, GeneratedAt: now.UTC(), Progress: progress, Expiring: expiring, OpenInterventions: count}, nil
}
