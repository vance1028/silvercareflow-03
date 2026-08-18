package domain

import (
	"fmt"
	"strings"
	"time"
)

type InterventionStatus string

const (
	InterventionOpen       InterventionStatus = "open"
	InterventionInProgress InterventionStatus = "in_progress"
	InterventionClosed     InterventionStatus = "closed"
)

type Intervention struct {
	ID         string
	CareTaskID string
	Kind       string
	Status     InterventionStatus
	Reason     string
	DueAt      time.Time
	ClosedAt   *time.Time
}

func (d Intervention) Validate(now time.Time) error {
	if d.CareTaskID == "" || strings.TrimSpace(d.Kind) == "" || strings.TrimSpace(d.Reason) == "" {
		return fmt.Errorf("intervention fields are required: %w", ErrConflict)
	}
	switch d.Kind {
	case "reassess", "repeat_care", "care_adjustment", "close_record":
	default:
		return fmt.Errorf("intervention kind is invalid: %w", ErrConflict)
	}
	if d.DueAt.Before(now.Add(-24 * time.Hour)) {
		return fmt.Errorf("intervention due time is too old: %w", ErrConflict)
	}
	if d.Status == InterventionClosed && d.ClosedAt == nil {
		return fmt.Errorf("closed intervention needs closed_at: %w", ErrConflict)
	}
	return nil
}

func (d Intervention) IsDue(now time.Time) bool {
	return d.Status != InterventionClosed && !d.DueAt.After(now)
}
