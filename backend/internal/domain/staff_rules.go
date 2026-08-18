package domain

import "fmt"

func CanAssign(staff StaffMember, assignment Assignment) error {
	if err := staff.Validate(); err != nil {
		return err
	}
	if assignment.StaffMemberID != staff.ID {
		return fmt.Errorf("assignment staff mismatch: %w", ErrConflict)
	}
	if staff.Role != RoleCaregiver && staff.Role != RoleCareSupervisor {
		return fmt.Errorf("staff cannot receive a resident care assignment: %w", ErrConflict)
	}
	return assignment.Validate()
}

func CanReview(staff StaffMember, observation ObservationStatus) error {
	if !staff.Has(PermissionObservationReview) {
		return fmt.Errorf("staff cannot review observations: %w", ErrConflict)
	}
	if observation != ObservationPending {
		return fmt.Errorf("observation is already reviewed: %w", ErrConflict)
	}
	return nil
}
