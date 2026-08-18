package integration

import (
	"errors"
	"testing"
	"time"

	"eldercare-coordination/internal/domain"
	"eldercare-coordination/internal/repository"
	"eldercare-coordination/internal/service"
)

func TestPlanProgressCountsEachResidentRequirementOnce(t *testing.T) {
	pool, ctx := openDatabase(t)
	defer pool.Close()
	staff := insertStaffMember(t, ctx, pool, "caregiver")
	svc := service.New(repository.NewPostgres(pool))
	now := time.Now().UTC()
	plan, err := svc.CreatePlan(ctx, service.RequestMeta{RequestID: "progress"}, service.CreatePlanRequest{
		Code: "PROGRESS", Name: "Progress", Timezone: "UTC", StartsAt: now, EndsAt: now.Add(time.Hour), CreatedBy: staff,
		Residents: []repository.ResidentInput{{Code: "P-1", RoomLabel: "A", RequiredTasks: 2}},
	})
	if err != nil {
		t.Fatal(err)
	}
	repo := repository.NewPostgres(pool)
	for _, code := range []string{"P-S1", "P-S2"} {
		if _, err := repo.CreateCareTask(ctx, repository.CareTaskInput{PlanID: plan.Plan.ID, ResidentID: plan.ResidentIDs[0], TaskCode: code, ExpiresAt: now.Add(time.Hour)}); err != nil {
			t.Fatal(err)
		}
	}
	progress, err := repo.PlanProgress(ctx, plan.Plan.ID)
	if err != nil {
		t.Fatal(err)
	}
	if progress.Residents != 1 || progress.Required != 2 {
		t.Fatalf("progress=%+v", progress)
	}
}

func TestComplianceReportContainsOnlyItsPlanCareTasks(t *testing.T) {
	pool, ctx := openDatabase(t)
	defer pool.Close()
	staff := insertStaffMember(t, ctx, pool, "caregiver")
	svc := service.New(repository.NewPostgres(pool))
	now := time.Now().UTC()
	create := func(code string) service.CreatePlanResponse {
		plan, err := svc.CreatePlan(ctx, service.RequestMeta{RequestID: code}, service.CreatePlanRequest{
			Code: code, Name: code, Timezone: "UTC", StartsAt: now, EndsAt: now.Add(time.Hour), CreatedBy: staff,
			Residents: []repository.ResidentInput{{Code: code + "-RESIDENT", RoomLabel: "A", RequiredTasks: 1}},
		})
		if err != nil {
			t.Fatal(err)
		}
		return plan
	}
	first, second := create("REPORT-A"), create("REPORT-B")
	repo := repository.NewPostgres(pool)
	for _, item := range []struct{ plan, resident, code string }{{first.Plan.ID, first.ResidentIDs[0], "REPORT-S1"}, {second.Plan.ID, second.ResidentIDs[0], "REPORT-S2"}} {
		if _, err := repo.CreateCareTask(ctx, repository.CareTaskInput{PlanID: item.plan, ResidentID: item.resident, TaskCode: item.code, ExpiresAt: now.Add(time.Hour)}); err != nil {
			t.Fatal(err)
		}
	}
	report, err := repo.ComplianceReport(ctx, first.Plan.ID, now)
	if err != nil {
		t.Fatal(err)
	}
	if len(report.Expiring) != 1 || report.Expiring[0].PlanID != first.Plan.ID {
		t.Fatalf("expiring=%+v", report.Expiring)
	}
}

func TestCareRoundRejectsCareTasksThatAreNotReadyForInProgress(t *testing.T) {
	pool, ctx := openDatabase(t)
	defer pool.Close()
	staff := insertStaffMember(t, ctx, pool, "caregiver")
	svc := service.New(repository.NewPostgres(pool))
	now := time.Now().UTC()
	plan, err := svc.CreatePlan(ctx, service.RequestMeta{RequestID: "careRound"}, service.CreatePlanRequest{
		Code: "ROUND-READY", Name: "CareRound", Timezone: "UTC", StartsAt: now, EndsAt: now.Add(time.Hour), CreatedBy: staff,
		Residents: []repository.ResidentInput{{Code: "B-1", RoomLabel: "A", RequiredTasks: 1}},
	})
	if err != nil {
		t.Fatal(err)
	}
	task, err := svc.CreateCareTask(ctx, service.RequestMeta{RequestID: "task"}, repository.CareTaskInput{PlanID: plan.Plan.ID, ResidentID: plan.ResidentIDs[0], TaskCode: "B-S1", ExpiresAt: now.Add(time.Hour)})
	if err != nil {
		t.Fatal(err)
	}
	_, err = svc.CreateCareRound(ctx, service.RequestMeta{RequestID: "careRound-create"}, repository.CareRoundInput{Code: "B-1", Method: "daily-care", Capacity: 1}, []string{task.ID})
	if !errors.Is(err, domain.ErrInvalidTransition) {
		t.Fatalf("err=%v", err)
	}
	var care_rounds int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM care_rounds WHERE code='B-1'`).Scan(&care_rounds); err != nil {
		t.Fatal(err)
	}
	if care_rounds != 0 {
		t.Fatalf("partial careRound count=%d", care_rounds)
	}
}

func TestCareRoundAndAssignmentRejectSkippedStates(t *testing.T) {
	pool, ctx := openDatabase(t)
	defer pool.Close()
	repo := repository.NewPostgres(pool)
	careRoundID, err := repo.CreateCareRound(ctx, repository.CareRoundInput{Code: "STATE-B", Method: "daily-care", Capacity: 1})
	if err != nil {
		t.Fatal(err)
	}
	if err := repo.CompleteCareRound(ctx, careRoundID, 1); !errors.Is(err, domain.ErrConflict) {
		t.Fatalf("careRound err=%v", err)
	}
	staff := insertStaffMember(t, ctx, pool, "caregiver")
	svc := service.New(repo)
	now := time.Now().UTC()
	plan, err := svc.CreatePlan(ctx, service.RequestMeta{RequestID: "assignment"}, service.CreatePlanRequest{
		Code: "ASSIGN-STATE", Name: "Assignment", Timezone: "UTC", StartsAt: now, EndsAt: now.Add(time.Hour), CreatedBy: staff,
		Residents: []repository.ResidentInput{{Code: "A-1", RoomLabel: "A", RequiredTasks: 1}},
	})
	if err != nil {
		t.Fatal(err)
	}
	assignment := repository.NewAssignment(plan.Plan.ID, plan.ResidentIDs[0], staff, now, now.Add(time.Hour))
	if err := repo.CreateAssignment(ctx, assignment); err != nil {
		t.Fatal(err)
	}
	if err := repo.AdvanceAssignment(ctx, assignment.ID, "completed", 1); !errors.Is(err, domain.ErrConflict) {
		t.Fatalf("assignment err=%v", err)
	}
}

func TestCareTaskRejectsResidentFromAnotherPlan(t *testing.T) {
	pool, ctx := openDatabase(t)
	defer pool.Close()
	staff := insertStaffMember(t, ctx, pool, "caregiver")
	svc := service.New(repository.NewPostgres(pool))
	now := time.Now().UTC()
	create := func(code string) service.CreatePlanResponse {
		plan, err := svc.CreatePlan(ctx, service.RequestMeta{RequestID: code}, service.CreatePlanRequest{
			Code: code, Name: code, Timezone: "UTC", StartsAt: now, EndsAt: now.Add(time.Hour), CreatedBy: staff,
			Residents: []repository.ResidentInput{{Code: code + "-RESIDENT", RoomLabel: "A", RequiredTasks: 1}},
		})
		if err != nil {
			t.Fatal(err)
		}
		return plan
	}
	first := create("RESIDENT-PLAN-A")
	second := create("RESIDENT-PLAN-B")
	_, err := svc.CreateCareTask(ctx, service.RequestMeta{RequestID: "mismatch"}, repository.CareTaskInput{
		PlanID: first.Plan.ID, ResidentID: second.ResidentIDs[0], TaskCode: "MISMATCH-01", ExpiresAt: now.Add(time.Hour),
	})
	if !errors.Is(err, domain.ErrConflict) {
		t.Fatalf("error=%v", err)
	}
	var count int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM care_tasks WHERE task_code='MISMATCH-01'`).Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 0 {
		t.Fatalf("mismatched task persisted: %d", count)
	}
}

func TestExpiredCareTaskReconciliationWritesAudit(t *testing.T) {
	pool, ctx := openDatabase(t)
	defer pool.Close()
	staff := insertStaffMember(t, ctx, pool, "caregiver")
	svc := service.New(repository.NewPostgres(pool))
	now := time.Now().UTC()
	plan, err := svc.CreatePlan(ctx, service.RequestMeta{RequestID: "expiry-plan"}, service.CreatePlanRequest{
		Code: "EXPIRY-PLAN", Name: "Expiry", Timezone: "UTC", StartsAt: now.Add(-time.Hour), EndsAt: now.Add(time.Hour), CreatedBy: staff,
		Residents: []repository.ResidentInput{{Code: "EXPIRY-RESIDENT", RoomLabel: "A", RequiredTasks: 1}},
	})
	if err != nil {
		t.Fatal(err)
	}
	var taskID string
	if err := pool.QueryRow(ctx, `INSERT INTO care_tasks(id,plan_id,resident_id,task_code,status,expires_at,version) VALUES (gen_random_uuid(),$1,$2,'EXPIRED-01','planned',$3,1) RETURNING id`, plan.Plan.ID, plan.ResidentIDs[0], now.Add(-time.Minute)).Scan(&taskID); err != nil {
		t.Fatal(err)
	}
	result, err := svc.MarkExpiredCareTasks(ctx, now, 10)
	if err != nil {
		t.Fatal(err)
	}
	if result.Marked != 1 || result.Failed != 0 {
		t.Fatalf("result=%+v", result)
	}
	var status string
	var audits int
	if err := pool.QueryRow(ctx, `SELECT status FROM care_tasks WHERE id=$1`, taskID).Scan(&status); err != nil {
		t.Fatal(err)
	}
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM audit_events WHERE object_id=$1 AND action='expire'`, taskID).Scan(&audits); err != nil {
		t.Fatal(err)
	}
	if status != string(domain.CareTaskRejected) || audits != 1 {
		t.Fatalf("status=%s audits=%d", status, audits)
	}
}
