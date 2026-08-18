package domain

type Permission string

const (
	PermissionPlanWrite         Permission = "plan:write"
	PermissionCareTaskComplete  Permission = "care_task:complete"
	PermissionObservationRecord Permission = "observation:record"
	PermissionObservationReview Permission = "observation:review"
	PermissionInterventionClose Permission = "intervention:close"
)

func (o StaffMember) Permissions() []Permission {
	switch o.Role {
	case RoleCaregiver:
		return []Permission{PermissionCareTaskComplete}
	case RoleNurse:
		return []Permission{PermissionObservationRecord}
	case RoleQualityReviewer:
		return []Permission{PermissionObservationReview}
	case RoleCareSupervisor:
		return []Permission{PermissionPlanWrite, PermissionCareTaskComplete, PermissionObservationRecord, PermissionObservationReview, PermissionInterventionClose}
	default:
		return nil
	}
}

func (o StaffMember) Has(permission Permission) bool {
	for _, item := range o.Permissions() {
		if item == permission {
			return true
		}
	}
	return false
}
