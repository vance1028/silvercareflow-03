package domain

import (
	"errors"
	"testing"
	"time"
)

func TestStaffMemberRolesAndPermissions(t *testing.T) {
	cases := []struct {
		role       StaffMemberRole
		permission Permission
		want       bool
	}{
		{RoleCaregiver, PermissionCareTaskComplete, true},
		{RoleCaregiver, PermissionObservationReview, false},
		{RoleNurse, PermissionObservationRecord, true},
		{RoleQualityReviewer, PermissionObservationReview, true},
		{RoleCareSupervisor, PermissionInterventionClose, true},
	}
	for _, tc := range cases {
		staff := StaffMember{ID: "op", Name: "StaffMember", Role: tc.role}
		if got := staff.Has(tc.permission); got != tc.want {
			t.Errorf("role=%s permission=%s got=%v want=%v", tc.role, tc.permission, got, tc.want)
		}
	}
}

func TestStaffMemberValidationRejectsUnknownRole(t *testing.T) {
	if err := (StaffMember{ID: "op", Name: "StaffMember", Role: "unknown"}).Validate(); !errors.Is(err, ErrConflict) {
		t.Fatalf("error=%v", err)
	}
}

func TestAssignmentLifecycle(t *testing.T) {
	start := time.Date(2026, 8, 18, 9, 0, 0, 0, time.UTC)
	a := Assignment{ID: "a", PlanID: "p", ResidentID: "s", StaffMemberID: "o", StartsAt: start, EndsAt: start.Add(time.Hour), Status: "planned"}
	if err := a.Validate(); err != nil {
		t.Fatal(err)
	}
	if !a.CanMoveTo("active") || a.CanMoveTo("completed") {
		t.Fatal("assignment transition graph is wrong")
	}
	if a.ActiveAt(start) {
		t.Fatal("planned assignment is not active")
	}
	a.Status = "active"
	if !a.ActiveAt(start.Add(time.Minute)) {
		t.Fatal("active assignment not active in window")
	}
	if a.ActiveAt(start.Add(time.Hour)) {
		t.Fatal("end boundary should be inactive")
	}
}

func TestCareTaskFilterAndSearch(t *testing.T) {
	care_tasks := []CareTask{
		{ID: "2", PlanID: "p", TaskCode: "S-002", Status: CareTaskAccepted, ExpiresAt: time.Date(2026, 8, 20, 0, 0, 0, 0, time.UTC)},
		{ID: "1", PlanID: "p", TaskCode: "S-001", Status: CareTaskCompleted, ExpiresAt: time.Date(2026, 8, 19, 0, 0, 0, 0, time.UTC)},
		{ID: "3", PlanID: "q", TaskCode: "S-003", Status: CareTaskAccepted, ExpiresAt: time.Date(2026, 8, 18, 0, 0, 0, 0, time.UTC)},
	}
	request := SearchRequest{Filter: CareTaskFilter{PlanID: " p ", Search: "002"}, Sort: SortExpiry, Limit: 10}
	items := SearchCareTasks(care_tasks, request)
	if len(items) != 1 || items[0].ID != "2" {
		t.Fatalf("search result = %+v", items)
	}
	if !(CareTaskFilter{Status: CareTaskAccepted}).Matches(care_tasks[0]) {
		t.Fatal("status filter did not match")
	}
}

func TestBulkValidationDetectsDuplicateAndExpiredInput(t *testing.T) {
	now := time.Date(2026, 8, 18, 9, 0, 0, 0, time.UTC)
	valid := []CareTaskRequest{{PlanID: "p", ResidentID: "s", TaskCode: "S-1", ExpiresAt: now.Add(time.Hour)}}
	if err := ValidateBulkRequests(valid, now); err != nil {
		t.Fatal(err)
	}
	duplicate := append(valid, valid[0])
	if err := ValidateBulkRequests(duplicate, now); !errors.Is(err, ErrConflict) {
		t.Fatalf("duplicate error = %v", err)
	}
	expired := []CareTaskRequest{{PlanID: "p", ResidentID: "s", TaskCode: "S-2", ExpiresAt: now.Add(-time.Second)}}
	if err := ValidateBulkRequests(expired, now); !errors.Is(err, ErrExpired) {
		t.Fatalf("expired error = %v", err)
	}
}

func TestStateMachinesReachExpectedStates(t *testing.T) {
	planStates := DefaultPlanMachine().Reachable("draft")
	if len(planStates) != 4 {
		t.Fatalf("plan states = %v", planStates)
	}
	if err := DefaultCareTaskMachine().ValidatePath([]string{"planned", "completed", "handoff_pending", "accepted", "in_progress", "rejected", "archived"}); err != nil {
		t.Fatal(err)
	}
	if err := DefaultCareRoundMachine().ValidatePath([]string{"planned", "completed"}); err == nil {
		t.Fatal("invalid careRound path accepted")
	}
}

func TestConstraintSetAndRedaction(t *testing.T) {
	if err := (ConstraintSet{MaxCareTasksPerCareRound: 2, MinimumRemainingTTL: time.Hour}).Validate(); err != nil {
		t.Fatal(err)
	}
	now := time.Date(2026, 8, 18, 9, 0, 0, 0, time.UTC)
	task := CareTask{Status: CareTaskAccepted, ExpiresAt: now.Add(2 * time.Hour)}
	if !(ConstraintSet{MaxCareTasksPerCareRound: 2, MinimumRemainingTTL: time.Hour}).AllowsCareTask(task, now) {
		t.Fatal("valid task rejected")
	}
	if RedactTaskCode("S-1234") != "S-**34" {
		t.Fatalf("redaction mismatch")
	}
	if RedactRoomLabel("North Gate") != "N***e" {
		t.Fatalf("room_label redaction mismatch")
	}
}

func TestValidationHelpers(t *testing.T) {
	if err := ValidateBusinessCode("PLAN-001"); err != nil {
		t.Fatal(err)
	}
	if err := ValidateBusinessCode("bad code"); !errors.Is(err, ErrConflict) {
		t.Fatalf("code error = %v", err)
	}
	start := time.Date(2026, 8, 18, 9, 0, 0, 0, time.UTC)
	if err := ValidateUTCWindow(start, start.Add(time.Hour)); err != nil {
		t.Fatal(err)
	}
	if err := ValidatePositiveVersion(0); !errors.Is(err, ErrConflict) {
		t.Fatalf("version error = %v", err)
	}
	if err := ValidatePage(0, 101); !errors.Is(err, ErrConflict) {
		t.Fatalf("page error = %v", err)
	}
	if err := ValidateObservation(1, 2, "mg/L"); err != nil {
		t.Fatal(err)
	}
	if err := ValidateReason("ok"); !errors.Is(err, ErrConflict) {
		t.Fatalf("reason error = %v", err)
	}
}
