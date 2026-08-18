package repository

import (
	"context"
	"fmt"

	"eldercare-coordination/internal/domain"
)

func (p *Postgres) StartCareRound(ctx context.Context, id string, version int64) error {
	return changeCareRound(ctx, p.pool, id, domain.CareRoundRunning, version)
}
func (p *Postgres) CompleteCareRound(ctx context.Context, id string, version int64) error {
	return changeCareRound(ctx, p.pool, id, domain.CareRoundCompleted, version)
}
func (p *Postgres) CancelCareRound(ctx context.Context, id string, version int64) error {
	return changeCareRound(ctx, p.pool, id, domain.CareRoundCancelled, version)
}
func (t *transaction) StartCareRound(ctx context.Context, id string, version int64) error {
	return changeCareRound(ctx, t.tx, id, domain.CareRoundRunning, version)
}
func (t *transaction) CompleteCareRound(ctx context.Context, id string, version int64) error {
	return changeCareRound(ctx, t.tx, id, domain.CareRoundCompleted, version)
}
func (t *transaction) CancelCareRound(ctx context.Context, id string, version int64) error {
	return changeCareRound(ctx, t.tx, id, domain.CareRoundCancelled, version)
}

func changeCareRound(ctx context.Context, q sqler, id string, status domain.CareRoundStatus, version int64) error {
	if status == domain.CareRoundCancelled {
		var changed int
		err := q.QueryRow(ctx, `WITH changed AS (
			UPDATE care_rounds SET status='cancelled',version=version+1,completed_at=now()
			WHERE id=$1 AND version=$2 AND status IN ('planned','running')
			AND NOT EXISTS (SELECT 1 FROM care_observations WHERE care_round_id=$1)
			RETURNING id
		), restored AS (
			UPDATE care_tasks s SET status='accepted',version=version+1
			FROM care_round_tasks bs, changed
			WHERE bs.care_round_id=changed.id AND s.id=bs.care_task_id AND s.status='in_progress'
			RETURNING s.id
		)
		SELECT count(*) FROM changed`, id, version).Scan(&changed)
		if err != nil {
			return fmt.Errorf("cancel careRound: %w", err)
		}
		if changed != 1 {
			return domain.ErrConflict
		}
		return nil
	}
	allowedFrom := []string{}
	switch status {
	case domain.CareRoundRunning:
		allowedFrom = []string{string(domain.CareRoundPlanned)}
	case domain.CareRoundCompleted:
		allowedFrom = []string{string(domain.CareRoundRunning)}
	default:
		return domain.ErrInvalidTransition
	}
	result, err := q.Exec(ctx, `UPDATE care_rounds SET status=$1,version=version+1,started_at=CASE WHEN $1='running' THEN now() ELSE started_at END,completed_at=CASE WHEN $1='completed' THEN now() ELSE completed_at END
		WHERE id=$2 AND version=$3 AND status=ANY($4)
		AND ($1 <> 'completed' OR NOT EXISTS (
			SELECT 1 FROM care_round_tasks bs
			LEFT JOIN care_observations r ON r.care_round_id=bs.care_round_id AND r.care_task_id=bs.care_task_id
			WHERE bs.care_round_id=$2 AND (r.id IS NULL OR r.status='pending')
		))`, status, id, version, allowedFrom)
	if err != nil {
		return fmt.Errorf("change careRound: %w", err)
	}
	if result.RowsAffected() != 1 {
		return domain.ErrConflict
	}
	return nil
}
