package domain

import (
	"fmt"
	"strings"
	"time"
)

type Resident struct {
	ID            string `json:"id"`
	PlanID        string `json:"plan_id"`
	Code          string `json:"code"`
	RoomLabel     string `json:"room_label"`
	RequiredTasks int    `json:"required_tasks"`
	Completed     int    `json:"completed_tasks"`
}

func (s Resident) Validate() error {
	if strings.TrimSpace(s.Code) == "" || strings.TrimSpace(s.RoomLabel) == "" {
		return fmt.Errorf("resident code and room_label are required: %w", ErrConflict)
	}
	if s.RequiredTasks < 1 {
		return fmt.Errorf("resident requires at least one task: %w", ErrConflict)
	}
	if s.Completed < 0 || s.Completed > s.RequiredTasks {
		return fmt.Errorf("resident completed task count is invalid: %w", ErrConflict)
	}
	return nil
}

func PlanExecutionAllowed(plan Plan, now time.Time) bool {
	if plan.Status != PlanActive {
		return false
	}
	if now.Before(plan.StartsAt) {
		return false
	}
	return now.Before(plan.EndsAt)
}

func (p Plan) CanExecuteAt(now time.Time) bool {
	return p.Status == PlanActive && !now.Before(p.StartsAt) && now.Before(p.EndsAt)
}

func (p Plan) RemainingWindow(now time.Time) time.Duration {
	if now.After(p.EndsAt) {
		return 0
	}
	return p.EndsAt.Sub(now)
}

func (p Plan) Summary() map[string]any {
	return map[string]any{"id": p.ID, "code": p.Code, "status": p.Status, "timezone": p.Timezone, "starts_at": p.StartsAt, "ends_at": p.EndsAt, "version": p.Version}
}
