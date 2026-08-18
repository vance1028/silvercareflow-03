package repository

import (
	"context"
	"fmt"

	"eldercare-coordination/internal/domain"
	"github.com/jackc/pgx/v5"
)

func (p *Postgres) ValidatePlanResident(ctx context.Context, planID, residentID string) error {
	return validatePlanResident(ctx, p.pool, planID, residentID)
}

func (t *transaction) ValidatePlanResident(ctx context.Context, planID, residentID string) error {
	return validatePlanResident(ctx, t.tx, planID, residentID)
}

func validatePlanResident(ctx context.Context, q sqler, planID, residentID string) error {
	var exists bool
	if err := q.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM plan_residents WHERE id=$1 AND plan_id=$2)`, residentID, planID).Scan(&exists); err != nil {
		return fmt.Errorf("validate plan resident: %w", err)
	}
	if !exists {
		return fmt.Errorf("resident does not belong to plan: %w", domain.ErrConflict)
	}
	return nil
}

func (p *Postgres) ValidateObservationTarget(ctx context.Context, taskID, careRoundID string) error {
	return validateObservationTarget(ctx, p.pool, taskID, careRoundID)
}

func (t *transaction) ValidateObservationTarget(ctx context.Context, taskID, careRoundID string) error {
	return validateObservationTarget(ctx, t.tx, taskID, careRoundID)
}

func validateObservationTarget(ctx context.Context, q sqler, taskID, careRoundID string) error {
	var taskStatus, careRoundStatus string
	err := q.QueryRow(ctx, `SELECT s.status,b.status FROM care_round_tasks bs JOIN care_tasks s ON s.id=bs.care_task_id JOIN care_rounds b ON b.id=bs.care_round_id WHERE bs.care_task_id=$1 AND bs.care_round_id=$2`, taskID, careRoundID).Scan(&taskStatus, &careRoundStatus)
	if err == pgx.ErrNoRows {
		return fmt.Errorf("task is not attached to careRound: %w", domain.ErrConflict)
	}
	if err != nil {
		return fmt.Errorf("validate observation target: %w", err)
	}
	if taskStatus != string(domain.CareTaskInProgress) || careRoundStatus != string(domain.CareRoundRunning) {
		return fmt.Errorf("task and care round are not ready for an observation: %w", domain.ErrInvalidTransition)
	}
	return nil
}

func (p *Postgres) ObservationTaskID(ctx context.Context, observationID string) (string, error) {
	return observationCareTaskID(ctx, p.pool, observationID)
}

func (t *transaction) ObservationTaskID(ctx context.Context, observationID string) (string, error) {
	return observationCareTaskID(ctx, t.tx, observationID)
}

func observationCareTaskID(ctx context.Context, q sqler, observationID string) (string, error) {
	var taskID string
	if err := q.QueryRow(ctx, `SELECT care_task_id FROM care_observations WHERE id=$1`, observationID).Scan(&taskID); err == pgx.ErrNoRows {
		return "", domain.ErrNotFound
	} else if err != nil {
		return "", fmt.Errorf("get observation task: %w", err)
	}
	return taskID, nil
}
