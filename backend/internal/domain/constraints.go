package domain

import (
	"fmt"
	"time"
)

type ConstraintSet struct {
	MaxCareTasksPerCareRound int
	MinimumRemainingTTL      time.Duration
	RequireHandoffChain      bool
}

func (c ConstraintSet) Validate() error {
	if c.MaxCareTasksPerCareRound < 1 {
		return fmt.Errorf("max care_tasks per careRound must be positive: %w", ErrConflict)
	}
	if c.MinimumRemainingTTL < 0 {
		return fmt.Errorf("minimum ttl cannot be negative: %w", ErrConflict)
	}
	return nil
}

func (c ConstraintSet) AllowsCareTask(task CareTask, now time.Time) bool {
	if task.Status != CareTaskAccepted {
		return false
	}
	return task.ExpiresAt.Sub(now) >= c.MinimumRemainingTTL
}

func SamePlan(care_tasks []CareTask) bool {
	if len(care_tasks) < 2 {
		return true
	}
	plan := care_tasks[0].PlanID
	for _, task := range care_tasks[1:] {
		if task.PlanID != plan {
			return false
		}
	}
	return true
}
