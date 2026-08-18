package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	"eldercare-coordination/internal/console"
	"eldercare-coordination/internal/domain"
	"eldercare-coordination/internal/repository"
	"eldercare-coordination/internal/service"
	"github.com/google/uuid"
)

type API struct {
	service      *service.Service
	ready        func(context.Context) error
	consoleStore *console.Store
}

func New(svc *service.Service, ready func(context.Context) error) *API {
	return &API{service: svc, ready: ready}
}

func (a *API) WithConsole(store *console.Store) *API {
	a.consoleStore = store
	return a
}

func (a *API) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", a.health)
	mux.HandleFunc("GET /readyz", a.readyz)
	mux.HandleFunc("POST /v1/plans", a.createPlan)
	mux.HandleFunc("POST /v1/plans/{id}/schedule", a.schedulePlan)
	mux.HandleFunc("POST /v1/plans/{id}/activate", a.activatePlan)
	mux.HandleFunc("POST /v1/plans/{id}/close", a.closePlan)
	mux.HandleFunc("GET /v1/plans/{id}/progress", a.planProgress)
	mux.HandleFunc("GET /v1/plans", a.listPlans)
	mux.HandleFunc("GET /v1/plans/{id}/residents", a.listPlanResidents)
	mux.HandleFunc("GET /v1/plans/{id}/report", a.complianceReport)
	mux.HandleFunc("POST /v1/staff_members", a.createStaffMember)
	mux.HandleFunc("GET /v1/staff_members", a.listStaffMembers)
	mux.HandleFunc("POST /v1/staff_members/{id}/rename", a.renameStaffMember)
	mux.HandleFunc("POST /v1/assignments", a.createAssignment)
	mux.HandleFunc("POST /v1/assignments/{id}/advance", a.advanceAssignment)
	mux.HandleFunc("POST /v1/care_tasks", a.createCareTask)
	mux.HandleFunc("POST /v1/care_tasks/{id}/complete", a.completeCareTask)
	mux.HandleFunc("POST /v1/care_tasks/{id}/handoff", a.handoffCareTask)
	mux.HandleFunc("POST /v1/care_tasks/{id}/accept", a.acceptCareTask)
	mux.HandleFunc("POST /v1/care_tasks/{id}/archive", a.archiveCareTask)
	mux.HandleFunc("GET /v1/care_tasks", a.listCareTasks)
	mux.HandleFunc("POST /v1/care_rounds", a.createCareRound)
	mux.HandleFunc("POST /v1/care_rounds/{id}/start", a.startCareRound)
	mux.HandleFunc("POST /v1/care_rounds/{id}/complete", a.completeCareRound)
	mux.HandleFunc("POST /v1/care_rounds/{id}/cancel", a.cancelCareRound)
	mux.HandleFunc("POST /v1/observations", a.submitObservation)
	mux.HandleFunc("POST /v1/observations/{id}/review", a.reviewObservation)
	mux.HandleFunc("POST /v1/interventions", a.openIntervention)
	mux.HandleFunc("POST /v1/interventions/{id}/start", a.startIntervention)
	mux.HandleFunc("POST /v1/interventions/{id}/close", a.closeIntervention)
	mux.HandleFunc("GET /v1/audit", a.queryAudit)
	mux.HandleFunc("GET /v1/audit/{object_type}/{object_id}", a.auditHistory)
	if a.consoleStore != nil {
		a.registerConsoleRoutes(mux)
	}
	return requestMiddleware(mux)
}

func (a *API) health(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "alive"})
}

func (a *API) readyz(w http.ResponseWriter, r *http.Request) {
	if a.ready != nil {
		if err := a.ready(r.Context()); err != nil {
			writeError(w, err)
			return
		}
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "ready"})
}

type planRequest struct {
	Code      string                     `json:"code"`
	Name      string                     `json:"name"`
	Timezone  string                     `json:"timezone"`
	StartsAt  time.Time                  `json:"starts_at"`
	EndsAt    time.Time                  `json:"ends_at"`
	CreatedBy string                     `json:"created_by"`
	Residents []repository.ResidentInput `json:"residents"`
}

func (a *API) createPlan(w http.ResponseWriter, r *http.Request) {
	var in planRequest
	if !decode(w, r, &in) {
		return
	}
	result, err := a.service.CreatePlan(r.Context(), meta(r), service.CreatePlanRequest{Code: in.Code, Name: in.Name, Timezone: in.Timezone, StartsAt: in.StartsAt, EndsAt: in.EndsAt, CreatedBy: in.CreatedBy, Residents: in.Residents})
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, result)
}

type versionRequest struct {
	Version int64 `json:"version"`
}

func (a *API) schedulePlan(w http.ResponseWriter, r *http.Request) {
	a.advancePlan(w, r, domain.PlanScheduled)
}
func (a *API) activatePlan(w http.ResponseWriter, r *http.Request) {
	a.advancePlan(w, r, domain.PlanActive)
}
func (a *API) closePlan(w http.ResponseWriter, r *http.Request) {
	a.advancePlan(w, r, domain.PlanClosed)
}

func (a *API) advancePlan(w http.ResponseWriter, r *http.Request, next domain.PlanStatus) {
	var in versionRequest
	if !decode(w, r, &in) {
		return
	}
	var err error
	switch next {
	case domain.PlanScheduled:
		err = a.service.SchedulePlan(r.Context(), meta(r), r.PathValue("id"), in.Version)
	case domain.PlanActive:
		err = a.service.ActivatePlan(r.Context(), meta(r), r.PathValue("id"), in.Version)
	case domain.PlanClosed:
		err = a.service.ClosePlan(r.Context(), meta(r), r.PathValue("id"), in.Version)
	}
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": string(next)})
}

func (a *API) createCareTask(w http.ResponseWriter, r *http.Request) {
	var in repository.CareTaskInput
	if !decode(w, r, &in) {
		return
	}
	result, err := a.service.CreateCareTask(r.Context(), meta(r), in)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, result)
}

func (a *API) completeCareTask(w http.ResponseWriter, r *http.Request) {
	a.moveCareTask(w, r, domain.CareTaskCompleted)
}

func (a *API) archiveCareTask(w http.ResponseWriter, r *http.Request) {
	a.moveCareTask(w, r, domain.CareTaskArchived)
}

func (a *API) moveCareTask(w http.ResponseWriter, r *http.Request, next domain.CareTaskStatus) {
	var in versionRequest
	if !decode(w, r, &in) {
		return
	}
	var err error
	if next == domain.CareTaskCompleted {
		err = a.service.CompleteCareTask(r.Context(), meta(r), r.PathValue("id"), in.Version)
	} else {
		err = a.service.ArchiveCareTask(r.Context(), meta(r), r.PathValue("id"), in.Version)
	}
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": string(next)})
}

func (a *API) handoffCareTask(w http.ResponseWriter, r *http.Request) {
	a.handoff(w, r, domain.CareTaskHandoffPending)
}

func (a *API) acceptCareTask(w http.ResponseWriter, r *http.Request) {
	a.handoff(w, r, domain.CareTaskAccepted)
}

type handoffRequest struct {
	From       *string   `json:"from_staff"`
	To         string    `json:"to_staff"`
	Location   string    `json:"location"`
	RecordedAt time.Time `json:"recorded_at"`
	Note       string    `json:"note"`
	Version    int64     `json:"version"`
}

func (a *API) handoff(w http.ResponseWriter, r *http.Request, next domain.CareTaskStatus) {
	var in handoffRequest
	if !decode(w, r, &in) {
		return
	}
	if in.RecordedAt.IsZero() {
		in.RecordedAt = time.Now().UTC()
	}
	input := repository.HandoffInput{CareTaskID: r.PathValue("id"), From: in.From, To: in.To, Location: in.Location, RecordedAt: in.RecordedAt, Note: in.Note}
	var err error
	if next == domain.CareTaskHandoffPending {
		err = a.service.HandoffChecked(r.Context(), meta(r), input, in.Version)
	} else {
		err = a.service.AcceptChecked(r.Context(), meta(r), input, in.Version)
	}
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": string(next)})
}

func (a *API) listCareTasks(w http.ResponseWriter, r *http.Request) {
	offset, _ := strconv.Atoi(r.URL.Query().Get("offset"))
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	page, err := a.service.ListCareTasks(r.Context(), offset, limit, r.URL.Query().Get("plan_id"), domain.CareTaskStatus(r.URL.Query().Get("status")))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, page)
}

type careRoundRequest struct {
	repository.CareRoundInput
	CareTaskIDs []string `json:"care_task_ids"`
}

func (a *API) createCareRound(w http.ResponseWriter, r *http.Request) {
	var in careRoundRequest
	if !decode(w, r, &in) {
		return
	}
	id, err := a.service.CreateCareRound(r.Context(), meta(r), in.CareRoundInput, append([]string(nil), in.CareTaskIDs...))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]string{"id": id})
}

func (a *API) submitObservation(w http.ResponseWriter, r *http.Request) {
	var in repository.ObservationInput
	if !decode(w, r, &in) {
		return
	}
	id, err := a.service.SubmitObservation(r.Context(), meta(r), in)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]string{"id": id})
}

type reviewRequest struct {
	CareTaskID         string `json:"care_task_id"`
	Accepted           bool   `json:"accepted"`
	ObservationVersion int64  `json:"observation_version"`
	CareTaskVersion    int64  `json:"task_version"`
}

func (a *API) reviewObservation(w http.ResponseWriter, r *http.Request) {
	var in reviewRequest
	if !decode(w, r, &in) {
		return
	}
	err := a.service.ReviewObservation(r.Context(), meta(r), r.PathValue("id"), in.CareTaskID, in.Accepted, in.ObservationVersion, in.CareTaskVersion)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "reviewed"})
}

func decode(w http.ResponseWriter, r *http.Request, dst any) bool {
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(dst); err != nil {
		writeError(w, fmt.Errorf("invalid json: %w", domain.ErrConflict))
		return false
	}
	if err := decoder.Decode(&struct{}{}); err != io.EOF {
		writeError(w, fmt.Errorf("request body must contain one json value: %w", domain.ErrConflict))
		return false
	}
	return true
}

func meta(r *http.Request) service.RequestMeta {
	staff := strings.TrimSpace(r.Header.Get("X-StaffMember-ID"))
	var staffID *string
	if _, err := uuid.Parse(staff); err == nil {
		staffID = &staff
	}
	return service.RequestMeta{RequestID: requestID(r.Context()), StaffMemberID: staffID}
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}

func writeError(w http.ResponseWriter, err error) {
	status := http.StatusInternalServerError
	code := "internal_error"
	switch {
	case errors.Is(err, domain.ErrNotFound):
		status, code = http.StatusNotFound, "not_found"
	case errors.Is(err, domain.ErrConflict), errors.Is(err, domain.ErrInvalidTransition):
		status, code = http.StatusConflict, "conflict"
	case errors.Is(err, domain.ErrCapacityExceeded):
		status, code = http.StatusUnprocessableEntity, "capacity_exceeded"
	case errors.Is(err, domain.ErrExpired):
		status, code = http.StatusUnprocessableEntity, "expired"
	}
	writeJSON(w, status, map[string]string{"code": code, "message": err.Error(), "request_id": requestIDFromWriter(w)})
}

func requestIDFromWriter(w http.ResponseWriter) string { return w.Header().Get("X-Request-ID") }
