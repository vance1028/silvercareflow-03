package service

import (
	"context"
	"fmt"
	"time"

	"eldercare-coordination/internal/domain"
)

type Summary struct {
	Plan     domain.Plan
	Progress domain.PlanProgress
	Counts   any
}

func (s *Service) PlanSummary(ctx context.Context, planID string) (Summary, error) {
	plan, err := s.repo.GetPlan(ctx, planID)
	if err != nil {
		return Summary{}, err
	}
	progress, err := s.PlanProgress(ctx, planID)
	if err != nil {
		return Summary{}, fmt.Errorf("summary progress: %w", err)
	}
	return Summary{Plan: plan, Progress: progress, Counts: progress}, nil
}

func (s *Service) ExpiringCareTasks(ctx context.Context, beforeUnix int64, limit int) ([]domain.CareTask, error) {
	repo, ok := s.repo.(interface {
		ExpiringCareTasks(context.Context, time.Time, int) ([]domain.CareTask, error)
	})
	if !ok {
		return nil, fmt.Errorf("task query repository unavailable")
	}
	return repo.ExpiringCareTasks(ctx, time.Unix(beforeUnix, 0).UTC(), limit)
}
