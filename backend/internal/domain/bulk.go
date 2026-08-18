package domain

import (
	"fmt"
	"strings"
	"time"
)

type CareTaskRequest struct {
	PlanID     string
	ResidentID string
	TaskCode   string
	ExpiresAt  time.Time
}

type BulkItemResult struct {
	Index      int    `json:"index"`
	TaskCode   string `json:"task_code"`
	CareTaskID string `json:"care_task_id,omitempty"`
	Error      string `json:"error,omitempty"`
}

func (r CareTaskRequest) Validate(now time.Time) error {
	if strings.TrimSpace(r.PlanID) == "" || strings.TrimSpace(r.ResidentID) == "" || strings.TrimSpace(r.TaskCode) == "" {
		return fmt.Errorf("task plan, resident and code are required: %w", ErrConflict)
	}
	if r.ExpiresAt.Before(now) {
		return ErrExpired
	}
	return nil
}

func ValidateBulkRequests(requests []CareTaskRequest, now time.Time) error {
	seen := make(map[string]struct{}, len(requests))
	for _, request := range requests {
		if err := request.Validate(now); err != nil {
			return err
		}
		if _, ok := seen[request.TaskCode]; ok {
			return fmt.Errorf("duplicate external code %s: %w", request.TaskCode, ErrConflict)
		}
		seen[request.TaskCode] = struct{}{}
	}
	return nil
}
