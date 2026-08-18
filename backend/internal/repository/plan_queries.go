package repository

import (
	"context"
	"fmt"

	"eldercare-coordination/internal/domain"
)

type PlanFilter struct {
	Status domain.PlanStatus
	Search string
	Limit  int
	Offset int
}

func (p *Postgres) ListPlans(ctx context.Context, filter PlanFilter) ([]domain.Plan, int, error) {
	if filter.Limit < 1 || filter.Limit > 100 {
		filter.Limit = 50
	}
	if filter.Offset < 0 {
		filter.Offset = 0
	}
	where := "WHERE TRUE"
	args := []any{filter.Limit, filter.Offset}
	if filter.Status != "" {
		args = append(args, filter.Status)
		where += fmt.Sprintf(" AND status=$%d", len(args))
	}
	if filter.Search != "" {
		args = append(args, "%"+filter.Search+"%")
		where += fmt.Sprintf(" AND (code ILIKE $%d OR name ILIKE $%d)", len(args), len(args))
	}
	rows, err := p.pool.Query(ctx, fmt.Sprintf(`SELECT id,code,name,status,timezone,starts_at,ends_at,version,created_by FROM care_plans %s ORDER BY starts_at DESC LIMIT $1 OFFSET $2`, where), args...)
	if err != nil {
		return nil, 0, fmt.Errorf("list plans: %w", err)
	}
	defer rows.Close()
	items := make([]domain.Plan, 0)
	for rows.Next() {
		var item domain.Plan
		if err := rows.Scan(&item.ID, &item.Code, &item.Name, &item.Status, &item.Timezone, &item.StartsAt, &item.EndsAt, &item.Version, &item.CreatedBy); err != nil {
			return nil, 0, fmt.Errorf("scan plan: %w", err)
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, err
	}
	countArgs := args[2:]
	countWhere := "WHERE TRUE"
	if filter.Status != "" {
		countWhere += " AND status=$1"
	}
	if filter.Search != "" {
		index := 1
		if filter.Status != "" {
			index = 2
		}
		countWhere += fmt.Sprintf(" AND (code ILIKE $%d OR name ILIKE $%d)", index, index)
	}
	var total int
	if err := p.pool.QueryRow(ctx, "SELECT count(*) FROM care_plans "+countWhere, countArgs...).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("count plans: %w", err)
	}
	return items, total, nil
}

func (p *Postgres) ListPlanResidents(ctx context.Context, planID string) ([]domain.Resident, error) {
	rows, err := p.pool.Query(ctx, `SELECT id,plan_id,code,room_label,required_tasks,completed_tasks FROM plan_residents WHERE plan_id=$1 ORDER BY code`, planID)
	if err != nil {
		return nil, fmt.Errorf("list plan residents: %w", err)
	}
	defer rows.Close()
	items := make([]domain.Resident, 0)
	for rows.Next() {
		var item domain.Resident
		if err := rows.Scan(&item.ID, &item.PlanID, &item.Code, &item.RoomLabel, &item.RequiredTasks, &item.Completed); err != nil {
			return nil, fmt.Errorf("scan resident: %w", err)
		}
		items = append(items, item)
	}
	return items, rows.Err()
}
