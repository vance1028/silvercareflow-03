package repository

import (
	"context"
	"fmt"

	"eldercare-coordination/internal/domain"
)

func (p *Postgres) ChangeStaffMemberRole(ctx context.Context, id string, role domain.StaffMemberRole) error {
	if err := (domain.StaffMember{ID: id, Name: "valid", Role: role}).Validate(); err != nil {
		return err
	}
	result, err := p.pool.Exec(ctx, `UPDATE staff_members SET role=$1 WHERE id=$2`, role, id)
	if err != nil {
		return fmt.Errorf("change staff role: %w", err)
	}
	if result.RowsAffected() != 1 {
		return domain.ErrNotFound
	}
	return nil
}

func (p *Postgres) StaffMembersForRole(ctx context.Context, role domain.StaffMemberRole) ([]domain.StaffMember, error) {
	rows, err := p.pool.Query(ctx, `SELECT id,name,role FROM staff_members WHERE role=$1 ORDER BY name`, role)
	if err != nil {
		return nil, fmt.Errorf("staff_members for role: %w", err)
	}
	defer rows.Close()
	items := make([]domain.StaffMember, 0)
	for rows.Next() {
		var item domain.StaffMember
		if err := rows.Scan(&item.ID, &item.Name, &item.Role); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}
