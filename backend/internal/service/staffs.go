package service

import (
	"context"
	"fmt"

	"eldercare-coordination/internal/domain"
	"eldercare-coordination/internal/repository"
	"github.com/google/uuid"
)

func (s *Service) RegisterStaffMember(ctx context.Context, meta RequestMeta, name string, role domain.StaffMemberRole) (domain.StaffMember, error) {
	staff := domain.StaffMember{ID: uuid.NewString(), Name: name, Role: role}
	if err := staff.Validate(); err != nil {
		return domain.StaffMember{}, err
	}
	err := s.repo.InTx(ctx, func(tx repository.Repository) error {
		repo, ok := tx.(interface {
			CreateStaffMember(context.Context, domain.StaffMember) error
		})
		if !ok {
			return fmt.Errorf("staff repository unavailable")
		}
		if err := repo.CreateStaffMember(ctx, staff); err != nil {
			return fmt.Errorf("register staff: %w", err)
		}
		return tx.WriteAudit(ctx, audit(meta, "staff", staff.ID, "create", "success", nil))
	})
	if err != nil {
		return domain.StaffMember{}, err
	}
	return staff, nil
}

func (s *Service) LoadStaffMember(ctx context.Context, id string) (domain.StaffMember, error) {
	if repo, ok := s.repo.(interface {
		GetStaffMember(context.Context, string) (domain.StaffMember, error)
	}); ok {
		return repo.GetStaffMember(ctx, id)
	}
	return domain.StaffMember{}, fmt.Errorf("staff repository unavailable")
}

var _ repository.Repository = (*repository.Postgres)(nil)
