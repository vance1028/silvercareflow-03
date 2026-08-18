package domain

import "testing"

func TestObservationRecordingRequiresNurseRole(t *testing.T) {
	tests := []struct {
		role    StaffMemberRole
		allowed bool
	}{
		{role: RoleCaregiver, allowed: false},
		{role: RoleQualityReviewer, allowed: false},
		{role: RoleNurse, allowed: true},
		{role: RoleCareSupervisor, allowed: true},
	}
	for _, test := range tests {
		staff := StaffMember{ID: "staff", Name: "StaffMember", Role: test.role}
		if actual := staff.CanRecordObservation(); actual != test.allowed {
			t.Fatalf("role=%s allowed=%v", test.role, actual)
		}
	}
}
