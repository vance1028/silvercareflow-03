package httpapi

import (
	"net/http"

	"eldercare-coordination/internal/domain"
)

func (a *API) listStaffMembers(w http.ResponseWriter, r *http.Request) {
	items, total, err := a.service.ListStaffMembers(r.Context(), domain.StaffMemberRole(r.URL.Query().Get("role")), 50, 0)
	if err != nil {
		writeError(w, err)
		return
	}
	writeData(w, http.StatusOK, map[string]any{"items": items, "total": total})
}

type renameStaffMemberRequest struct {
	Name string `json:"name"`
}

func (a *API) renameStaffMember(w http.ResponseWriter, r *http.Request) {
	var in renameStaffMemberRequest
	if !decode(w, r, &in) {
		return
	}
	if err := a.service.RenameStaffMember(r.Context(), meta(r), r.PathValue("id"), in.Name); err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "renamed"})
}
