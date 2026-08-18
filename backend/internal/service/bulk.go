package service

import (
	"context"
	"fmt"

	"eldercare-coordination/internal/domain"
	"eldercare-coordination/internal/repository"
)

func (s *Service) CreateCareTasksBulk(ctx context.Context, meta RequestMeta, requests []domain.CareTaskRequest) ([]domain.BulkItemResult, error) {
	now := s.now()
	if len(requests) == 0 {
		return nil, fmt.Errorf("at least one task is required: %w", domain.ErrConflict)
	}
	if err := domain.ValidateBulkRequests(requests, now); err != nil {
		return nil, err
	}
	inputs := make([]repository.CareTaskInput, len(requests))
	for i, request := range requests {
		inputs[i] = repository.CareTaskInput{PlanID: request.PlanID, ResidentID: request.ResidentID, TaskCode: request.TaskCode, ExpiresAt: request.ExpiresAt}
	}
	var care_tasks []domain.CareTask
	err := s.repo.InTx(ctx, func(tx repository.Repository) error {
		for _, input := range inputs {
			placement, ok := tx.(interface {
				ValidatePlanResident(context.Context, string, string) error
			})
			if !ok {
				return fmt.Errorf("task placement repository unavailable")
			}
			if err := placement.ValidatePlanResident(ctx, input.PlanID, input.ResidentID); err != nil {
				return err
			}
			task, err := tx.CreateCareTask(ctx, input)
			if err != nil {
				return err
			}
			care_tasks = append(care_tasks, task)
		}
		return tx.WriteAudit(ctx, audit(meta, "task_careRound", requests[0].PlanID, "create_bulk", "success", nil))
	})
	if err != nil {
		return nil, err
	}
	result := make([]domain.BulkItemResult, len(care_tasks))
	for i, task := range care_tasks {
		result[i] = domain.BulkItemResult{Index: i, TaskCode: task.TaskCode, CareTaskID: task.ID}
	}
	return result, nil
}

func (s *Service) ValidateBulkForResident(requests []domain.CareTaskRequest, residentID string) error {
	if err := domain.ValidateBulkRequests(requests, s.now()); err != nil {
		return err
	}
	for _, request := range requests {
		if request.ResidentID != residentID {
			return fmt.Errorf("task resident differs from careRound resident: %w", domain.ErrConflict)
		}
	}
	return nil
}
