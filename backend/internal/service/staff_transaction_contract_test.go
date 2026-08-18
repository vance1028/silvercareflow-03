package service

import (
	"context"
	"errors"
	"testing"

	"eldercare-coordination/internal/domain"
	"eldercare-coordination/internal/repository"
)

type staffTransactionRepository struct {
	repository.Repository
	staff_members map[string]domain.StaffMember
	auditErr      error
}

func (r *staffTransactionRepository) InTx(ctx context.Context, fn func(repository.Repository) error) error {
	pending := make(map[string]domain.StaffMember, len(r.staff_members))
	for id, staff := range r.staff_members {
		pending[id] = staff
	}
	tx := &staffTransactionRepository{staff_members: pending, auditErr: r.auditErr}
	if err := fn(tx); err != nil {
		return err
	}
	r.staff_members = pending
	return nil
}

func (r *staffTransactionRepository) CreateStaffMemberOutsideTransaction(_ context.Context, staff domain.StaffMember) error {
	r.staff_members[staff.ID] = staff
	return nil
}

func (r *staffTransactionRepository) CreateStaffMember(_ context.Context, staff domain.StaffMember) error {
	r.staff_members[staff.ID] = staff
	return nil
}

func (r *staffTransactionRepository) WriteAudit(context.Context, repository.AuditInput) error {
	return r.auditErr
}

func TestStaffMemberRegistrationRollsBackWhenAuditFails(t *testing.T) {
	repo := &staffTransactionRepository{staff_members: map[string]domain.StaffMember{}, auditErr: errors.New("audit rejected")}
	_, err := New(repo).RegisterStaffMember(t.Context(), RequestMeta{RequestID: "staff-create"}, "Rollback StaffMember", domain.RoleCareSupervisor)
	if err == nil {
		t.Fatal("staff registration succeeded despite audit failure")
	}
	if len(repo.staff_members) != 0 {
		t.Fatalf("persisted staff_members=%d", len(repo.staff_members))
	}
}
