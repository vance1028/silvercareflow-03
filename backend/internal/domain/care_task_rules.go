package domain

import (
	"fmt"
	"strings"
	"time"
)

type Handoff struct {
	CareTaskID string
	From       string
	To         string
	Location   string
	RecordedAt time.Time
}

func (c Handoff) Validate() error {
	if strings.TrimSpace(c.CareTaskID) == "" || strings.TrimSpace(c.To) == "" || strings.TrimSpace(c.Location) == "" {
		return fmt.Errorf("handoff task, receiver and location are required: %w", ErrConflict)
	}
	if !c.RecordedAt.IsZero() && c.RecordedAt.After(time.Now().UTC().Add(5*time.Minute)) {
		return fmt.Errorf("handoff timestamp is in the future: %w", ErrConflict)
	}
	return nil
}

func (s CareTask) CanBePerformed(now time.Time) error {
	if s.Status != CareTaskAccepted {
		return fmt.Errorf("task is not accepted: %w", ErrInvalidTransition)
	}
	if now.After(s.ExpiresAt) {
		return ErrExpired
	}
	return nil
}

func (s CareTask) CanBeArchived() bool {
	return s.Status == CareTaskVerified || s.Status == CareTaskRejected
}

func ObservationDecision(riskScore, alertThreshold float64) (ObservationStatus, error) {
	if alertThreshold < 0 {
		return "", fmt.Errorf("alert threshold cannot be negative: %w", ErrConflict)
	}
	if riskScore > alertThreshold {
		return ObservationRejected, nil
	}
	return ObservationVerified, nil
}
