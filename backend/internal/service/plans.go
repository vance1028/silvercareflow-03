package service

import (
	"context"
	"fmt"

	"eldercare-coordination/internal/domain"
	"eldercare-coordination/internal/repository"
)

func (s *Service) ListPlans(ctx context.Context, filter repository.PlanFilter) ([]domain.Plan, int, error) {
	repo, ok := s.repo.(interface {
		ListPlans(context.Context, repository.PlanFilter) ([]domain.Plan, int, error)
	})
	if !ok {
		return nil, 0, fmt.Errorf("plan query repository unavailable")
	}
	items, total, err := repo.ListPlans(ctx, filter)
	if err != nil {
		return nil, 0, err
	}
	return append([]domain.Plan(nil), items...), total, nil
}

func (s *Service) ListPlanResidents(ctx context.Context, planID string) ([]domain.Resident, error) {
	repo, ok := s.repo.(interface {
		ListPlanResidents(context.Context, string) ([]domain.Resident, error)
	})
	if !ok {
		return nil, fmt.Errorf("resident query repository unavailable")
	}
	items, err := repo.ListPlanResidents(ctx, planID)
	if err != nil {
		return nil, err
	}
	return append([]domain.Resident(nil), items...), nil
}
