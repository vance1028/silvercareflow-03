package domain

import (
	"errors"
	"testing"
	"time"
)

func TestCanAssignChecksRoleAndIdentity(t *testing.T) {
	start := time.Date(2026, 8, 18, 9, 0, 0, 0, time.UTC)
	assignment := Assignment{ID: "a", PlanID: "p", ResidentID: "s", StaffMemberID: "op", StartsAt: start, EndsAt: start.Add(time.Hour), Status: "planned"}
	field := StaffMember{ID: "op", Name: "Field", Role: RoleCaregiver}
	if err := CanAssign(field, assignment); err != nil {
		t.Fatal(err)
	}
	analyst := StaffMember{ID: "lab", Name: "Lab", Role: RoleNurse}
	if err := CanAssign(analyst, assignment); !errors.Is(err, ErrConflict) {
		t.Fatalf("analyst assignment error = %v", err)
	}
	assignment.StaffMemberID = "other"
	if err := CanAssign(field, assignment); !errors.Is(err, ErrConflict) {
		t.Fatalf("identity error = %v", err)
	}
}

func TestCanReviewRequiresPendingObservationPermission(t *testing.T) {
	quality_reviewer := StaffMember{ID: "r", Name: "Reviewer", Role: RoleQualityReviewer}
	if err := CanReview(quality_reviewer, ObservationPending); err != nil {
		t.Fatal(err)
	}
	if err := CanReview(quality_reviewer, ObservationVerified); !errors.Is(err, ErrConflict) {
		t.Fatalf("approved error = %v", err)
	}
	field := StaffMember{ID: "f", Name: "Field", Role: RoleCaregiver}
	if err := CanReview(field, ObservationPending); !errors.Is(err, ErrConflict) {
		t.Fatalf("field review error = %v", err)
	}
}

func TestTransitionMetadataAndPaths(t *testing.T) {
	valid := Transition{From: "planned", To: "active", Actor: "op", RequestID: "req"}
	if err := valid.Validate(); err != nil {
		t.Fatal(err)
	}
	if err := (Transition{From: "planned", To: "planned", Actor: "op", RequestID: "req"}).Validate(); !errors.Is(err, ErrInvalidTransition) {
		t.Fatalf("same-state error = %v", err)
	}
	if err := TransitionPath("planned", []string{"active", "completed"}); err != nil {
		t.Fatal(err)
	}
	if err := TransitionPath("planned", []string{"planned"}); !errors.Is(err, ErrInvalidTransition) {
		t.Fatalf("duplicate path error = %v", err)
	}
}

func TestComplianceReportStatus(t *testing.T) {
	r := ComplianceReport{Progress: PlanProgress{Required: 2, Completed: 2}}
	if r.Status() != "complete" {
		t.Fatalf("status=%s", r.Status())
	}
	r.Progress.Rejected = 1
	if !r.AtRisk() || r.Status() != "attention_required" {
		t.Fatalf("risk status=%s", r.Status())
	}
}
