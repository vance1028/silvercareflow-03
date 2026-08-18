package httpapi

import (
	"net/http"
	"time"

	"eldercare-coordination/internal/domain"
	"eldercare-coordination/internal/repository"
)

type assignmentRequest struct {
	PlanID        string    `json:"plan_id"`
	ResidentID    string    `json:"resident_id"`
	StaffMemberID string    `json:"staff_id"`
	StartsAt      time.Time `json:"starts_at"`
	EndsAt        time.Time `json:"ends_at"`
}

func (a *API) createAssignment(w http.ResponseWriter, r *http.Request) {
	var in assignmentRequest
	if !decode(w, r, &in) {
		return
	}
	staff, err := a.service.LoadStaffMember(r.Context(), in.StaffMemberID)
	if err != nil {
		writeError(w, err)
		return
	}
	assignment := repository.NewAssignment(in.PlanID, in.ResidentID, in.StaffMemberID, in.StartsAt, in.EndsAt)
	if err := a.service.AssignResident(r.Context(), meta(r), assignment, staff); err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, assignment)
}

type assignmentAdvanceRequest struct {
	Status  string `json:"status"`
	Version int64  `json:"version"`
}

func (a *API) advanceAssignment(w http.ResponseWriter, r *http.Request) {
	var in assignmentAdvanceRequest
	if !decode(w, r, &in) {
		return
	}
	if in.Status != "active" && in.Status != "completed" && in.Status != "cancelled" {
		writeError(w, domain.ErrConflict)
		return
	}
	if err := a.service.AdvanceAssignment(r.Context(), meta(r), r.PathValue("id"), in.Status, in.Version); err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": in.Status})
}
