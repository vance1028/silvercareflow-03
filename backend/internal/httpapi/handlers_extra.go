package httpapi

import (
	"net/http"
	"strconv"

	"eldercare-coordination/internal/domain"
)

type staffRequest struct {
	Name string                 `json:"name"`
	Role domain.StaffMemberRole `json:"role"`
}

func (a *API) createStaffMember(w http.ResponseWriter, r *http.Request) {
	var in staffRequest
	if !decode(w, r, &in) {
		return
	}
	staff, err := a.service.RegisterStaffMember(r.Context(), meta(r), in.Name, in.Role)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, staff)
}

func (a *API) planProgress(w http.ResponseWriter, r *http.Request) {
	progress, err := a.service.PlanProgress(r.Context(), r.PathValue("id"))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, progress)
}

func (a *API) careRoundVersion(w http.ResponseWriter, r *http.Request) (int64, bool) {
	version, err := strconv.ParseInt(r.URL.Query().Get("version"), 10, 64)
	if err != nil || version < 1 {
		writeError(w, domain.ErrConflict)
		return 0, false
	}
	return version, true
}

func (a *API) startCareRound(w http.ResponseWriter, r *http.Request) {
	a.changeCareRound(w, r, "start")
}
func (a *API) completeCareRound(w http.ResponseWriter, r *http.Request) {
	a.changeCareRound(w, r, "complete")
}
func (a *API) cancelCareRound(w http.ResponseWriter, r *http.Request) {
	a.changeCareRound(w, r, "cancel")
}

func (a *API) changeCareRound(w http.ResponseWriter, r *http.Request, action string) {
	version, ok := a.careRoundVersion(w, r)
	if !ok {
		return
	}
	var err error
	switch action {
	case "start":
		err = a.service.StartCareRound(r.Context(), meta(r), r.PathValue("id"), version)
	case "complete":
		err = a.service.CompleteCareRound(r.Context(), meta(r), r.PathValue("id"), version)
	case "cancel":
		err = a.service.CancelCareRound(r.Context(), meta(r), r.PathValue("id"), version)
	}
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": action})
}
