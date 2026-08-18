package repository

import (
	"context"
	"fmt"
	"time"

	"eldercare-coordination/internal/domain"
)

type HandoffRecord struct {
	ID         string
	CareTaskID string
	From       *string
	To         string
	Location   string
	RecordedAt time.Time
	Note       string
}

func (p *Postgres) ListHandoff(ctx context.Context, taskID string) ([]HandoffRecord, error) {
	rows, err := p.pool.Query(ctx, `SELECT id,care_task_id,from_staff,to_staff,location,recorded_at,note FROM handoff_events WHERE care_task_id=$1 ORDER BY recorded_at,id`, taskID)
	if err != nil {
		return nil, fmt.Errorf("list handoff: %w", err)
	}
	defer rows.Close()
	items := make([]HandoffRecord, 0)
	for rows.Next() {
		var item HandoffRecord
		if err := rows.Scan(&item.ID, &item.CareTaskID, &item.From, &item.To, &item.Location, &item.RecordedAt, &item.Note); err != nil {
			return nil, fmt.Errorf("scan handoff: %w", err)
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func ValidateHandoffSequence(items []HandoffRecord) error {
	for i := 1; i < len(items); i++ {
		if items[i].RecordedAt.Before(items[i-1].RecordedAt) {
			return fmt.Errorf("handoff sequence is not chronological: %w", domain.ErrConflict)
		}
		if items[i].From == nil || *items[i].From != items[i-1].To {
			return fmt.Errorf("handoff chain has a broken handoff: %w", domain.ErrConflict)
		}
	}
	return nil
}
