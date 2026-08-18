package console

import (
	"context"
	"fmt"
	"strings"

	"github.com/google/uuid"
)

func (s *Store) WorkerPage(ctx context.Context, current, size int, keyword string) (Page[Worker], error) {
	current, size, offset := pageBounds(current, size)
	keyword = "%" + strings.TrimSpace(keyword) + "%"
	page := Page[Worker]{Records: make([]Worker, 0), Current: current, Size: size}
	rows, err := s.pool.Query(ctx, `SELECT id,name,gender,phone,skills,status,created_at FROM console_workers
		WHERE deleted_at IS NULL AND (name ILIKE $1 OR phone ILIKE $1) ORDER BY created_at DESC LIMIT $2 OFFSET $3`, keyword, size, offset)
	if err != nil {
		return page, fmt.Errorf("查询护工列表: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var item Worker
		if err := rows.Scan(&item.ID, &item.Name, &item.Gender, &item.Phone, &item.Skills, &item.Status, &item.CreateTime); err != nil {
			return page, fmt.Errorf("读取护工信息: %w", err)
		}
		page.Records = append(page.Records, item)
	}
	if err := s.pool.QueryRow(ctx, `SELECT count(*) FROM console_workers WHERE deleted_at IS NULL AND (name ILIKE $1 OR phone ILIKE $1)`, keyword).Scan(&page.Total); err != nil {
		return page, fmt.Errorf("统计护工数量: %w", err)
	}
	return page, rows.Err()
}

func (s *Store) WorkerList(ctx context.Context) ([]Worker, error) {
	page, err := s.WorkerPage(ctx, 1, 100, "")
	return page.Records, err
}

func (s *Store) CreateWorker(ctx context.Context, item Worker) (Worker, error) {
	item.ID = uuid.NewString()
	err := s.pool.QueryRow(ctx, `INSERT INTO console_workers(id,name,gender,phone,skills,status) VALUES($1,$2,$3,$4,$5,$6) RETURNING created_at`, item.ID, strings.TrimSpace(item.Name), item.Gender, item.Phone, item.Skills, item.Status).Scan(&item.CreateTime)
	return item, wrap("新增护工", err)
}

func (s *Store) UpdateWorker(ctx context.Context, item Worker) error {
	tag, err := s.pool.Exec(ctx, `UPDATE console_workers SET name=$1,gender=$2,phone=$3,skills=$4,status=$5,updated_at=now() WHERE id=$6 AND deleted_at IS NULL`, strings.TrimSpace(item.Name), item.Gender, item.Phone, item.Skills, item.Status, item.ID)
	if err == nil && tag.RowsAffected() != 1 {
		return fmt.Errorf("更新护工: 记录不存在")
	}
	return wrap("更新护工", err)
}

func (s *Store) DeleteWorker(ctx context.Context, id string) error {
	tag, err := s.pool.Exec(ctx, `UPDATE console_workers SET deleted_at=now(),updated_at=now() WHERE id=$1 AND deleted_at IS NULL`, id)
	if err == nil && tag.RowsAffected() != 1 {
		return fmt.Errorf("删除护工: 记录不存在")
	}
	return wrap("删除护工", err)
}
