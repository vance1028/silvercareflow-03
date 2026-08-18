package domain

import "testing"

func TestStatusCountsIncludesOnlyObservedStatuses(t *testing.T) {
	counts := StatusCounts([]CareTask{{Status: CareTaskAccepted}, {Status: CareTaskAccepted}, {Status: CareTaskRejected}})
	if counts[CareTaskAccepted] != 2 || counts[CareTaskRejected] != 1 || counts[CareTaskVerified] != 0 {
		t.Fatalf("counts=%v", counts)
	}
}

func TestPlanProgressCompleteRequiresNoRejectedCareTasks(t *testing.T) {
	progress := PlanProgress{Required: 2, Completed: 2}
	if !progress.Complete() {
		t.Fatal("complete progress rejected")
	}
	progress.Rejected = 1
	if progress.Complete() {
		t.Fatal("rejected progress marked complete")
	}
}

func TestStaffMemberCanAction(t *testing.T) {
	staff := StaffMember{ID: "o", Name: "Supervisor", Role: RoleCareSupervisor}
	if !staff.Can("archive") || !staff.Can("review_observation") {
		t.Fatal("care_supervisor permissions missing")
	}
	field := StaffMember{ID: "f", Name: "Field", Role: RoleCaregiver}
	if field.Can("archive") {
		t.Fatal("caregiver can archive")
	}
}
