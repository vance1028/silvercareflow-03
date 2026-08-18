package domain

import (
	"fmt"
	"time"
)

type PlanStatus string

const (
	PlanDraft     PlanStatus = "draft"
	PlanScheduled PlanStatus = "scheduled"
	PlanActive    PlanStatus = "active"
	PlanClosed    PlanStatus = "closed"
)

func (s PlanStatus) CanMoveTo(next PlanStatus) bool {
	switch s {
	case PlanDraft:
		return next == PlanScheduled
	case PlanScheduled:
		return next == PlanActive || next == PlanClosed
	case PlanActive:
		return next == PlanClosed
	default:
		return false
	}
}

type CareTaskStatus string

const (
	CareTaskPlanned        CareTaskStatus = "planned"
	CareTaskCompleted      CareTaskStatus = "completed"
	CareTaskHandoffPending CareTaskStatus = "handoff_pending"
	CareTaskAccepted       CareTaskStatus = "accepted"
	CareTaskInProgress     CareTaskStatus = "in_progress"
	CareTaskVerified       CareTaskStatus = "verified"
	CareTaskRejected       CareTaskStatus = "rejected"
	CareTaskArchived       CareTaskStatus = "archived"
)

func (s CareTaskStatus) CanMoveTo(next CareTaskStatus) bool {
	switch s {
	case CareTaskPlanned:
		return next == CareTaskCompleted
	case CareTaskCompleted:
		return next == CareTaskHandoffPending
	case CareTaskHandoffPending:
		return next == CareTaskAccepted
	case CareTaskAccepted:
		return next == CareTaskInProgress
	case CareTaskInProgress:
		return next == CareTaskVerified || next == CareTaskRejected
	case CareTaskRejected:
		return next == CareTaskArchived
	case CareTaskVerified:
		return next == CareTaskArchived
	default:
		return false
	}
}

type Plan struct {
	ID        string     `json:"id"`
	Code      string     `json:"code"`
	Name      string     `json:"name"`
	Status    PlanStatus `json:"status"`
	Timezone  string     `json:"timezone"`
	StartsAt  time.Time  `json:"starts_at"`
	EndsAt    time.Time  `json:"ends_at"`
	Version   int64      `json:"version"`
	CreatedBy string     `json:"created_by"`
}

func (p Plan) ValidateWindow(now time.Time) error {
	if p.EndsAt.Before(p.StartsAt) || p.EndsAt.Equal(p.StartsAt) {
		return fmt.Errorf("plan end must be after start: %w", ErrConflict)
	}
	if p.Timezone == "" {
		return fmt.Errorf("timezone is required: %w", ErrConflict)
	}
	if now.After(p.EndsAt) && p.Status != PlanClosed {
		return fmt.Errorf("plan window has elapsed: %w", ErrExpired)
	}
	return nil
}

type CareTask struct {
	ID          string         `json:"id"`
	PlanID      string         `json:"plan_id"`
	ResidentID  string         `json:"resident_id"`
	TaskCode    string         `json:"task_code"`
	Status      CareTaskStatus `json:"status"`
	CompletedAt *time.Time     `json:"completed_at,omitempty"`
	AcceptedAt  *time.Time     `json:"accepted_at,omitempty"`
	ExpiresAt   time.Time      `json:"expires_at"`
	Version     int64          `json:"version"`
}

func EligibleForExecution(status CareTaskStatus, expiresAt, now time.Time) bool {
	if status != CareTaskAccepted {
		return false
	}
	if expiresAt.Before(now) {
		return false
	}
	return true
}

func (s CareTask) Move(next CareTaskStatus, now time.Time) (CareTask, error) {
	if !s.Status.CanMoveTo(next) {
		return CareTask{}, fmt.Errorf("%s -> %s: %w", s.Status, next, ErrInvalidTransition)
	}
	if now.After(s.ExpiresAt) && next != CareTaskArchived {
		return CareTask{}, fmt.Errorf("task %s expired: %w", s.TaskCode, ErrExpired)
	}
	s.Status = next
	s.Version++
	if next == CareTaskCompleted {
		s.CompletedAt = &now
	}
	if next == CareTaskAccepted {
		s.AcceptedAt = &now
	}
	return s, nil
}

type CareRoundStatus string

const (
	CareRoundPlanned   CareRoundStatus = "planned"
	CareRoundRunning   CareRoundStatus = "running"
	CareRoundCompleted CareRoundStatus = "completed"
	CareRoundCancelled CareRoundStatus = "cancelled"
)

func (s CareRoundStatus) CanMoveTo(next CareRoundStatus) bool {
	switch s {
	case CareRoundPlanned:
		return next == CareRoundRunning || next == CareRoundCancelled
	case CareRoundRunning:
		return next == CareRoundCompleted || next == CareRoundCancelled
	default:
		return false
	}
}

type ObservationStatus string

const (
	ObservationPending  ObservationStatus = "pending"
	ObservationVerified ObservationStatus = "verified"
	ObservationRejected ObservationStatus = "rejected"
)

func (r ObservationStatus) Outcome(riskScore, alertThreshold float64) ObservationStatus {
	if riskScore > alertThreshold {
		return ObservationRejected
	}
	return ObservationVerified
}
