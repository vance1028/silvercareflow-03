package repository

import (
	"context"
	"errors"
	"fmt"

	"eldercare-coordination/internal/domain"
	"github.com/jackc/pgx/v5"
)

func (p *Postgres) CreateStaffMember(ctx context.Context, staff domain.StaffMember) error {
	return createStaffMember(ctx, p.pool, staff)
}
func (t *transaction) CreateStaffMember(ctx context.Context, staff domain.StaffMember) error {
	return createStaffMember(ctx, t.tx, staff)
}

func (p *Postgres) GetStaffMember(ctx context.Context, id string) (domain.StaffMember, error) {
	return getStaffMember(ctx, p.pool, id)
}
func (t *transaction) GetStaffMember(ctx context.Context, id string) (domain.StaffMember, error) {
	return getStaffMember(ctx, t.tx, id)
}

func createStaffMember(ctx context.Context, q sqler, staff domain.StaffMember) error {
	if err := staff.Validate(); err != nil {
		return err
	}
	_, err := q.Exec(ctx, `INSERT INTO staff_members(id,name,role) VALUES ($1,$2,$3)`, staff.ID, staff.Name, staff.Role)
	return wrapWrite(err)
}

func getStaffMember(ctx context.Context, q sqler, id string) (domain.StaffMember, error) {
	var staff domain.StaffMember
	err := q.QueryRow(ctx, `SELECT id,name,role FROM staff_members WHERE id=$1`, id).Scan(&staff.ID, &staff.Name, &staff.Role)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.StaffMember{}, domain.ErrNotFound
	}
	if err != nil {
		return domain.StaffMember{}, fmt.Errorf("get staff: %w", err)
	}
	return staff, nil
}
