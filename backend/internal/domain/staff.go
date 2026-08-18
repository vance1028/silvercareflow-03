package domain

import (
	"fmt"
	"strings"
)

type StaffMemberRole string

const (
	RoleCaregiver       StaffMemberRole = "caregiver"
	RoleNurse           StaffMemberRole = "nurse"
	RoleQualityReviewer StaffMemberRole = "quality_reviewer"
	RoleCareSupervisor  StaffMemberRole = "care_supervisor"
)

type StaffMember struct {
	ID   string          `json:"id"`
	Name string          `json:"name"`
	Role StaffMemberRole `json:"role"`
}

func (o StaffMember) Validate() error {
	if strings.TrimSpace(o.ID) == "" || strings.TrimSpace(o.Name) == "" {
		return fmt.Errorf("staff identity is required: %w", ErrConflict)
	}
	switch o.Role {
	case RoleCaregiver, RoleNurse, RoleQualityReviewer, RoleCareSupervisor:
		return nil
	default:
		return fmt.Errorf("unknown staff role: %w", ErrConflict)
	}
}

func (o StaffMember) CanRecordObservation() bool {
	if err := o.Validate(); err != nil {
		return false
	}
	switch o.Role {
	case RoleNurse, RoleCareSupervisor:
		return true
	default:
		return false
	}
}

func (o StaffMember) Can(action string) bool {
	switch action {
	case "complete", "handoff":
		return o.Role == RoleCaregiver || o.Role == RoleCareSupervisor
	case "record_observation":
		return o.Role == RoleNurse || o.Role == RoleCareSupervisor
	case "review_observation":
		return o.Role == RoleQualityReviewer || o.Role == RoleCareSupervisor
	case "close_plan", "archive":
		return o.Role == RoleCareSupervisor
	default:
		return false
	}
}
