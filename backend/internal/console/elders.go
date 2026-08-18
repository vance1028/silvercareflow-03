package console

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
)

func (s *Store) ElderPage(ctx context.Context, current, size int, keyword string) (Page[Elder], error) {
	current, size, offset := pageBounds(current, size)
	keyword = "%" + strings.TrimSpace(keyword) + "%"
	page := Page[Elder]{Records: make([]Elder, 0), Current: current, Size: size}
	rows, err := s.pool.Query(ctx, `SELECT id,name,gender,birth_date,id_card,phone,address,emergency_contact,emergency_phone,health_status,status
		FROM console_elders WHERE deleted_at IS NULL AND (name ILIKE $1 OR phone ILIKE $1)
		ORDER BY created_at DESC LIMIT $2 OFFSET $3`, keyword, size, offset)
	if err != nil {
		return page, fmt.Errorf("查询老人列表: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var item Elder
		var date *time.Time
		if err := rows.Scan(&item.ID, &item.Name, &item.Gender, &date, &item.IDCard, &item.Phone, &item.Address, &item.EmergencyContact, &item.EmergencyPhone, &item.HealthStatus, &item.Status); err != nil {
			return page, fmt.Errorf("读取老人信息: %w", err)
		}
		item.BirthDate = birthDate(date)
		page.Records = append(page.Records, item)
	}
	if err := rows.Err(); err != nil {
		return page, fmt.Errorf("读取老人列表: %w", err)
	}
	if err := s.pool.QueryRow(ctx, `SELECT count(*) FROM console_elders WHERE deleted_at IS NULL AND (name ILIKE $1 OR phone ILIKE $1)`, keyword).Scan(&page.Total); err != nil {
		return page, fmt.Errorf("统计老人数量: %w", err)
	}
	return page, nil
}

func (s *Store) ElderList(ctx context.Context) ([]Elder, error) {
	page, err := s.ElderPage(ctx, 1, 100, "")
	return page.Records, err
}

func (s *Store) ElderByID(ctx context.Context, id string) (Elder, error) {
	var item Elder
	var date *time.Time
	err := s.pool.QueryRow(ctx, `SELECT id,name,gender,birth_date,id_card,phone,address,emergency_contact,emergency_phone,health_status,status
		FROM console_elders WHERE id=$1 AND deleted_at IS NULL`, id).Scan(
		&item.ID, &item.Name, &item.Gender, &date, &item.IDCard, &item.Phone, &item.Address, &item.EmergencyContact, &item.EmergencyPhone, &item.HealthStatus, &item.Status,
	)
	item.BirthDate = birthDate(date)
	return item, wrap("查询老人", err)
}

func (s *Store) CreateElder(ctx context.Context, item Elder) (Elder, error) {
	item.ID = uuid.NewString()
	_, err := s.pool.Exec(ctx, `INSERT INTO console_elders(id,name,gender,birth_date,id_card,phone,address,emergency_contact,emergency_phone,health_status,status)
		VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11)`, item.ID, strings.TrimSpace(item.Name), item.Gender, parseBirthDate(item.BirthDate), item.IDCard, item.Phone, item.Address, item.EmergencyContact, item.EmergencyPhone, item.HealthStatus, item.Status)
	return item, wrap("新增老人", err)
}

func (s *Store) UpdateElder(ctx context.Context, item Elder) error {
	tag, err := s.pool.Exec(ctx, `UPDATE console_elders SET name=$1,gender=$2,birth_date=$3,id_card=$4,phone=$5,address=$6,emergency_contact=$7,emergency_phone=$8,health_status=$9,status=$10,updated_at=now()
		WHERE id=$11 AND deleted_at IS NULL`, strings.TrimSpace(item.Name), item.Gender, parseBirthDate(item.BirthDate), item.IDCard, item.Phone, item.Address, item.EmergencyContact, item.EmergencyPhone, item.HealthStatus, item.Status, item.ID)
	if err == nil && tag.RowsAffected() != 1 {
		return fmt.Errorf("更新老人: 记录不存在")
	}
	return wrap("更新老人", err)
}

func (s *Store) DeleteElder(ctx context.Context, id string) error {
	tag, err := s.pool.Exec(ctx, `UPDATE console_elders SET deleted_at=now(),updated_at=now() WHERE id=$1 AND deleted_at IS NULL`, id)
	if err == nil && tag.RowsAffected() != 1 {
		return fmt.Errorf("删除老人: 记录不存在")
	}
	return wrap("删除老人", err)
}
