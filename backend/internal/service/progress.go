package service

import (
	"context"
	"fmt"

	"eldercare-coordination/internal/domain"
)

func (s *Service) PlanProgress(ctx context.Context, planID string) (domain.PlanProgress, error) {
	if _, err := s.repo.GetPlan(ctx, planID); err != nil {
		return domain.PlanProgress{}, err
	}
	repo, ok := s.repo.(interface {
		PlanProgress(context.Context, string) (domain.PlanProgress, error)
	})
	if !ok {
		return domain.PlanProgress{}, fmt.Errorf("progress repository unavailable")
	}
	return repo.PlanProgress(ctx, planID)
}

func (s *Service) AuditHistory(ctx context.Context, objectType, objectID string, limit int) ([]domain.AuditSummary, error) {
	repo, ok := s.repo.(interface {
		AuditHistory(context.Context, string, string, int) ([]domain.AuditSummary, error)
	})
	if !ok {
		return nil, fmt.Errorf("audit repository unavailable")
	}
	return repo.AuditHistory(ctx, objectType, objectID, limit)
}
