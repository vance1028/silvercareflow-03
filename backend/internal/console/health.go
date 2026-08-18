package console

import (
	"context"
	"fmt"

	"github.com/google/uuid"
)

func (s *Store) HealthPage(ctx context.Context, current, size int, elderID string) (Page[HealthRecord], error) {
	current, size, offset := pageBounds(current, size)
	page := Page[HealthRecord]{Records: make([]HealthRecord, 0), Current: current, Size: size}
	where := ""
	args := []any{size, offset}
	if elderID != "" {
		where = "WHERE h.elder_id=$3"
		args = append(args, elderID)
	}
	rows, err := s.pool.Query(ctx, `SELECT h.id,h.elder_id,e.name,h.blood_pressure_high,h.blood_pressure_low,h.heart_rate,h.blood_sugar,h.temperature,h.remark,h.recorded_at
		FROM console_health_records h JOIN console_elders e ON e.id=h.elder_id `+where+` ORDER BY h.recorded_at DESC LIMIT $1 OFFSET $2`, args...)
	if err != nil {
		return page, fmt.Errorf("查询健康记录: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var item HealthRecord
		if err := rows.Scan(&item.ID, &item.ElderID, &item.ElderName, &item.BloodPressureHigh, &item.BloodPressureLow, &item.HeartRate, &item.BloodSugar, &item.Temperature, &item.Remark, &item.RecordTime); err != nil {
			return page, fmt.Errorf("读取健康记录: %w", err)
		}
		page.Records = append(page.Records, item)
	}
	countQuery := `SELECT count(*) FROM console_health_records`
	countArgs := []any{}
	if elderID != "" {
		countQuery += ` WHERE elder_id=$1`
		countArgs = append(countArgs, elderID)
	}
	if err := s.pool.QueryRow(ctx, countQuery, countArgs...).Scan(&page.Total); err != nil {
		return page, fmt.Errorf("统计健康记录: %w", err)
	}
	return page, rows.Err()
}

func (s *Store) CreateHealth(ctx context.Context, item HealthRecord) (HealthRecord, error) {
	item.ID = uuid.NewString()
	if item.RecordTime.IsZero() {
		if err := s.pool.QueryRow(ctx, `INSERT INTO console_health_records(id,elder_id,blood_pressure_high,blood_pressure_low,heart_rate,blood_sugar,temperature,remark)
			VALUES($1,$2,$3,$4,$5,$6,$7,$8) RETURNING recorded_at`, item.ID, item.ElderID, item.BloodPressureHigh, item.BloodPressureLow, item.HeartRate, item.BloodSugar, item.Temperature, item.Remark).Scan(&item.RecordTime); err != nil {
			return HealthRecord{}, wrap("新增健康记录", err)
		}
	} else {
		_, err := s.pool.Exec(ctx, `INSERT INTO console_health_records(id,elder_id,blood_pressure_high,blood_pressure_low,heart_rate,blood_sugar,temperature,remark,recorded_at)
			VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9)`, item.ID, item.ElderID, item.BloodPressureHigh, item.BloodPressureLow, item.HeartRate, item.BloodSugar, item.Temperature, item.Remark, item.RecordTime)
		if err != nil {
			return HealthRecord{}, wrap("新增健康记录", err)
		}
	}
	return item, nil
}

func (s *Store) LogPage(ctx context.Context, current, size int) (Page[Log], error) {
	current, size, offset := pageBounds(current, size)
	page := Page[Log]{Records: make([]Log, 0), Current: current, Size: size}
	rows, err := s.pool.Query(ctx, `SELECT id,username,operation,method,ip,created_at FROM console_logs ORDER BY created_at DESC LIMIT $1 OFFSET $2`, size, offset)
	if err != nil {
		return page, fmt.Errorf("查询日志: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var item Log
		if err := rows.Scan(&item.ID, &item.Username, &item.Operation, &item.Method, &item.IP, &item.CreateTime); err != nil {
			return page, fmt.Errorf("读取日志: %w", err)
		}
		page.Records = append(page.Records, item)
	}
	if err := s.pool.QueryRow(ctx, `SELECT count(*) FROM console_logs`).Scan(&page.Total); err != nil {
		return page, fmt.Errorf("统计日志: %w", err)
	}
	return page, rows.Err()
}
