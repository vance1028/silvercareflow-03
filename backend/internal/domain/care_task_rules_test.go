package domain

import (
	"errors"
	"testing"
	"time"
)

func TestHandoffValidation(t *testing.T) {
	c := Handoff{CareTaskID: "s1", To: "staff-2", Location: "lab", RecordedAt: time.Now().UTC()}
	if err := c.Validate(); err != nil {
		t.Fatal(err)
	}
	if err := (Handoff{CareTaskID: "s1"}).Validate(); !errors.Is(err, ErrConflict) {
		t.Fatalf("missing handoff fields = %v", err)
	}
}

func TestCareTaskInProgressRequiresAcceptedAndUnexpired(t *testing.T) {
	now := time.Now().UTC()
	s := CareTask{Status: CareTaskAccepted, ExpiresAt: now.Add(time.Hour)}
	if err := s.CanBePerformed(now); err != nil {
		t.Fatal(err)
	}
	s.Status = CareTaskCompleted
	if err := s.CanBePerformed(now); !errors.Is(err, ErrInvalidTransition) {
		t.Fatalf("status error = %v", err)
	}
	s.Status = CareTaskAccepted
	if err := s.CanBePerformed(now.Add(2 * time.Hour)); !errors.Is(err, ErrExpired) {
		t.Fatalf("expiry error = %v", err)
	}
}

func TestObservationDecisionRejectsNegativeLimit(t *testing.T) {
	status, err := ObservationDecision(1, 2)
	if err != nil || status != ObservationVerified {
		t.Fatalf("decision = %s, %v", status, err)
	}
	if _, err := ObservationDecision(1, -1); !errors.Is(err, ErrConflict) {
		t.Fatalf("negative limit error = %v", err)
	}
}
