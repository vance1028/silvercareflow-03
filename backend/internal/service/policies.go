package service

import (
	"context"
	"fmt"

	"eldercare-coordination/internal/domain"
)

func (s *Service) Authorize(ctx context.Context, staffID, action string) error {
	staff, err := s.LoadStaffMember(ctx, staffID)
	if err != nil {
		return err
	}
	if !staff.Can(action) {
		return fmt.Errorf("staff cannot %s: %w", action, domain.ErrConflict)
	}
	return nil
}

func RequireSupervisor(ctx context.Context, s *Service, staffID string) error {
	return s.Authorize(ctx, staffID, "close_plan")
}

func RequireReviewer(ctx context.Context, s *Service, staffID string) error {
	return s.Authorize(ctx, staffID, "review_observation")
}
