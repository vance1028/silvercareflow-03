package integration

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"eldercare-coordination/internal/domain"
	"eldercare-coordination/internal/httpapi"
	"eldercare-coordination/internal/repository"
	"eldercare-coordination/internal/service"
)

func apiRequest(t *testing.T, handler http.Handler, method, path string, body any, staffID string, wantStatus int, target any) {
	t.Helper()
	var reader io.Reader
	if body != nil {
		encoded, err := json.Marshal(body)
		if err != nil {
			t.Fatal(err)
		}
		reader = bytes.NewReader(encoded)
	}
	req := httptest.NewRequest(method, path, reader)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Request-ID", "http-contract")
	if staffID != "" {
		req.Header.Set("X-StaffMember-ID", staffID)
	}
	res := httptest.NewRecorder()
	handler.ServeHTTP(res, req)
	if res.Code != wantStatus {
		t.Fatalf("%s %s status=%d want=%d body=%s", method, path, res.Code, wantStatus, res.Body.String())
	}
	if res.Header().Get("X-Request-ID") != "http-contract" {
		t.Fatalf("%s %s request id=%q", method, path, res.Header().Get("X-Request-ID"))
	}
	if target != nil {
		if err := json.Unmarshal(res.Body.Bytes(), target); err != nil {
			t.Fatalf("%s %s decode response: %v body=%s", method, path, err, res.Body.String())
		}
	}
}

func createStaffMemberHTTP(t *testing.T, handler http.Handler, name string, role domain.StaffMemberRole) domain.StaffMember {
	t.Helper()
	var staff domain.StaffMember
	apiRequest(t, handler, http.MethodPost, "/v1/staff_members", map[string]any{"name": name, "role": role}, "", http.StatusCreated, &staff)
	if staff.ID == "" || staff.Role != role {
		t.Fatalf("staff=%+v", staff)
	}
	return staff
}

func TestHTTPWorkflowCoversPublicBackendRoutes(t *testing.T) {
	pool, ctx := openDatabase(t)
	defer pool.Close()
	now := time.Now().UTC().Truncate(time.Second)
	svc := service.New(repository.NewPostgres(pool)).WithClock(func() time.Time { return now })
	handler := httpapi.New(svc, pool.Ping).Handler()

	apiRequest(t, handler, http.MethodGet, "/healthz", nil, "", http.StatusOK, nil)
	apiRequest(t, handler, http.MethodGet, "/readyz", nil, "", http.StatusOK, nil)

	field := createStaffMemberHTTP(t, handler, "Caregiver Lin", domain.RoleCaregiver)
	nurse := createStaffMemberHTTP(t, handler, "Nurse Zhao", domain.RoleNurse)
	reviewer := createStaffMemberHTTP(t, handler, "Care Reviewer Chen", domain.RoleQualityReviewer)
	apiRequest(t, handler, http.MethodPost, "/v1/staff_members/"+field.ID+"/rename", map[string]any{"name": "Senior Caregiver Lin"}, field.ID, http.StatusOK, nil)
	apiRequest(t, handler, http.MethodGet, "/v1/staff_members?role=caregiver", nil, "", http.StatusOK, nil)

	request := map[string]any{
		"code": "HTTP-PLAN", "name": "HTTP workflow", "timezone": "UTC",
		"starts_at": now.Add(-time.Minute), "ends_at": now.Add(24 * time.Hour), "created_by": field.ID,
		"residents": []map[string]any{{"code": "RESIDENT-01", "room_label": "A-101", "required_tasks": 2}},
	}
	var plan service.CreatePlanResponse
	apiRequest(t, handler, http.MethodPost, "/v1/plans", request, field.ID, http.StatusCreated, &plan)
	if plan.Plan.ID == "" || len(plan.ResidentIDs) != 1 {
		t.Fatalf("plan=%+v", plan)
	}
	planID, residentID := plan.Plan.ID, plan.ResidentIDs[0]
	apiRequest(t, handler, http.MethodGet, "/v1/plans?search=HTTP", nil, "", http.StatusOK, nil)
	apiRequest(t, handler, http.MethodGet, "/v1/plans/"+planID+"/residents", nil, "", http.StatusOK, nil)
	apiRequest(t, handler, http.MethodPost, "/v1/plans/"+planID+"/schedule", map[string]any{"version": 1}, field.ID, http.StatusOK, nil)
	apiRequest(t, handler, http.MethodPost, "/v1/plans/"+planID+"/activate", map[string]any{"version": 2}, field.ID, http.StatusOK, nil)

	var assignment domain.Assignment
	apiRequest(t, handler, http.MethodPost, "/v1/assignments", map[string]any{
		"plan_id": planID, "resident_id": residentID, "staff_id": field.ID,
		"starts_at": now.Add(-time.Minute), "ends_at": now.Add(time.Hour),
	}, field.ID, http.StatusCreated, &assignment)
	apiRequest(t, handler, http.MethodPost, "/v1/assignments/"+assignment.ID+"/advance", map[string]any{"status": "active", "version": 1}, field.ID, http.StatusOK, nil)
	apiRequest(t, handler, http.MethodPost, "/v1/assignments/"+assignment.ID+"/advance", map[string]any{"status": "completed", "version": 2}, field.ID, http.StatusOK, nil)

	createCareTask := func(code string) domain.CareTask {
		var task domain.CareTask
		apiRequest(t, handler, http.MethodPost, "/v1/care_tasks", map[string]any{
			"plan_id": planID, "resident_id": residentID, "task_code": code, "expires_at": now.Add(12 * time.Hour),
		}, field.ID, http.StatusCreated, &task)
		apiRequest(t, handler, http.MethodPost, "/v1/care_tasks/"+task.ID+"/complete", map[string]any{"version": 1}, field.ID, http.StatusOK, nil)
		apiRequest(t, handler, http.MethodPost, "/v1/care_tasks/"+task.ID+"/handoff", map[string]any{
			"to_staff": field.ID, "location": "A-101", "recorded_at": now, "version": 2,
		}, field.ID, http.StatusOK, nil)
		apiRequest(t, handler, http.MethodPost, "/v1/care_tasks/"+task.ID+"/accept", map[string]any{
			"from_staff": field.ID, "to_staff": nurse.ID, "location": "East care station", "recorded_at": now.Add(time.Minute), "version": 3,
		}, nurse.ID, http.StatusOK, nil)
		return task
	}

	first := createCareTask("HTTP-TASK-01")
	apiRequest(t, handler, http.MethodGet, "/v1/care_tasks?plan_id="+planID+"&status=accepted", nil, "", http.StatusOK, nil)
	var careRound map[string]string
	apiRequest(t, handler, http.MethodPost, "/v1/care_rounds", map[string]any{
		"code": "HTTP-ROUND-01", "method": "evening-care", "capacity": 1, "care_task_ids": []string{first.ID},
	}, nurse.ID, http.StatusCreated, &careRound)
	careRoundID := careRound["id"]
	apiRequest(t, handler, http.MethodPost, "/v1/care_rounds/"+careRoundID+"/start?version=1", nil, nurse.ID, http.StatusOK, nil)
	var observation map[string]string
	apiRequest(t, handler, http.MethodPost, "/v1/observations", map[string]any{
		"care_task_id": first.ID, "care_round_id": careRoundID, "recorded_by": nurse.ID,
		"risk_score": 3.5, "scale": "care-risk", "alert_threshold": 5.0, "observed_at": now,
	}, nurse.ID, http.StatusCreated, &observation)
	apiRequest(t, handler, http.MethodPost, "/v1/observations/"+observation["id"]+"/review", map[string]any{
		"care_task_id": first.ID, "accepted": true, "observation_version": 1, "task_version": 5,
	}, reviewer.ID, http.StatusOK, nil)
	apiRequest(t, handler, http.MethodPost, "/v1/care_rounds/"+careRoundID+"/complete?version=2", nil, nurse.ID, http.StatusOK, nil)

	var intervention map[string]string
	apiRequest(t, handler, http.MethodPost, "/v1/interventions", map[string]any{
		"care_task_id": first.ID, "kind": "close_record", "reason": "scheduled record closure", "due_at": now.Add(time.Hour),
	}, field.ID, http.StatusCreated, &intervention)
	apiRequest(t, handler, http.MethodPost, "/v1/interventions/"+intervention["id"]+"/start", nil, field.ID, http.StatusOK, nil)
	apiRequest(t, handler, http.MethodPost, "/v1/interventions/"+intervention["id"]+"/close", nil, field.ID, http.StatusOK, nil)
	apiRequest(t, handler, http.MethodPost, "/v1/care_tasks/"+first.ID+"/archive", map[string]any{"version": 6}, field.ID, http.StatusOK, nil)

	second := createCareTask("HTTP-TASK-02")
	var cancelCareRound map[string]string
	apiRequest(t, handler, http.MethodPost, "/v1/care_rounds", map[string]any{
		"code": "HTTP-ROUND-02", "method": "evening-care", "capacity": 1, "care_task_ids": []string{second.ID},
	}, nurse.ID, http.StatusCreated, &cancelCareRound)
	apiRequest(t, handler, http.MethodPost, "/v1/care_rounds/"+cancelCareRound["id"]+"/cancel?version=1", nil, nurse.ID, http.StatusOK, nil)
	var status string
	if err := pool.QueryRow(ctx, `SELECT status FROM care_tasks WHERE id=$1`, second.ID).Scan(&status); err != nil {
		t.Fatal(err)
	}
	if status != string(domain.CareTaskAccepted) {
		t.Fatalf("cancelled careRound left task status=%s", status)
	}
	var collected int
	if err := pool.QueryRow(ctx, `SELECT completed_tasks FROM plan_residents WHERE id=$1`, residentID).Scan(&collected); err != nil {
		t.Fatal(err)
	}
	if collected != 2 {
		t.Fatalf("resident completed_tasks=%d want=2", collected)
	}

	apiRequest(t, handler, http.MethodGet, "/v1/plans/"+planID+"/progress", nil, "", http.StatusOK, nil)
	apiRequest(t, handler, http.MethodGet, "/v1/plans/"+planID+"/report", nil, "", http.StatusOK, nil)
	apiRequest(t, handler, http.MethodGet, fmt.Sprintf("/v1/audit/care_task/%s?limit=20", first.ID), nil, "", http.StatusOK, nil)
	apiRequest(t, handler, http.MethodPost, "/v1/plans/"+planID+"/close", map[string]any{"version": 3}, field.ID, http.StatusOK, nil)
}
