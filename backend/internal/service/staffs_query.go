package service

import (
	"context"
	"fmt"

	"eldercare-coordination/internal/domain"
	"eldercare-coordination/internal/repository"
)

func (s *Service) ListStaffMembers(ctx context.Context, role domain.StaffMemberRole, limit, offset int) ([]domain.StaffMember, int, error) {
	repo, ok := s.repo.(interface {
		ListStaffMembers(context.Context, domain.StaffMemberRole, int, int) ([]domain.StaffMember, int, error)
	})
	if !ok {
		return nil, 0, fmt.Errorf("staff query repository unavailable")
	}
	items, total, err := repo.ListStaffMembers(ctx, role, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	return append([]domain.StaffMember(nil), items...), total, nil
}

func (s *Service) RenameStaffMember(ctx context.Context, meta RequestMeta, id, name string) error {
	if err := validateCode(name, "staff name"); err != nil {
		return err
	}
	return s.repo.InTx(ctx, func(tx repository.Repository) error {
		repo, ok := tx.(interface {
			RenameStaffMember(context.Context, string, string) error
		})
		if !ok {
			return fmt.Errorf("staff mutation repository unavailable")
		}
		if err := repo.RenameStaffMember(ctx, id, name); err != nil {
			return err
		}
		return tx.WriteAudit(ctx, audit(meta, "staff", id, "rename", "success", nil))
	})
}
