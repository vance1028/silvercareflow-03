package integration

import (
	"context"
	"errors"
	"os"
	"sync"
	"testing"
	"time"

	"eldercare-coordination/internal/db"
	"eldercare-coordination/internal/domain"
	"eldercare-coordination/internal/repository"
	"eldercare-coordination/internal/service"
	"github.com/google/uuid"
)

func openDatabase(t *testing.T) (*db.Pool, context.Context) {
	t.Helper()
	url := os.Getenv("DATABASE_URL")
	if url == "" {
		t.Skip("DATABASE_URL is required for PostgreSQL integration tests")
	}
	ctx := context.Background()
	pool, err := db.Open(ctx, url, 5, 1)
	if err != nil {
		t.Fatal(err)
	}
	if err := db.Migrate(ctx, pool); err != nil {
		pool.Close()
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `TRUNCATE TABLE audit_events, interventions, care_observations, care_round_tasks, care_rounds, handoff_events, care_tasks, plan_residents, care_plans, staff_members, idempotency_keys CASCADE`); err != nil {
		pool.Close()
		t.Fatal(err)
	}
	return pool, ctx
}

func insertStaffMember(t *testing.T, ctx context.Context, pool *db.Pool, role string) string {
	t.Helper()
	id := uuid.NewString()
	if _, err := pool.Exec(ctx, `INSERT INTO staff_members(id,name,role) VALUES ($1,$2,$3)`, id, "Test StaffMember", role); err != nil {
		t.Fatal(err)
	}
	return id
}

func createWorkflow(t *testing.T, ctx context.Context, svc *service.Service, staff string) (service.CreatePlanResponse, domain.CareTask) {
	t.Helper()
	now := time.Date(2026, 8, 18, 9, 0, 0, 0, time.UTC)
	svc.WithClock(func() time.Time { return now })
	plan, err := svc.CreatePlan(ctx, service.RequestMeta{RequestID: "req-create"}, service.CreatePlanRequest{
		Code: "PLAN-001", Name: "North river survey", Timezone: "Asia/Shanghai", StartsAt: now, EndsAt: now.Add(24 * time.Hour), CreatedBy: staff,
		Residents: []repository.ResidentInput{{Code: "N-01", RoomLabel: "A-101", RequiredTasks: 1}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := svc.SchedulePlan(ctx, service.RequestMeta{RequestID: "req-schedule"}, plan.Plan.ID, 1); err != nil {
		t.Fatal(err)
	}
	if err := svc.ActivatePlan(ctx, service.RequestMeta{RequestID: "req-collect"}, plan.Plan.ID, 2); err != nil {
		t.Fatal(err)
	}
	task, err := svc.CreateCareTask(ctx, service.RequestMeta{RequestID: "req-task"}, repository.CareTaskInput{PlanID: plan.Plan.ID, ResidentID: plan.ResidentIDs[0], TaskCode: "S-001", ExpiresAt: now.Add(12 * time.Hour)})
	if err != nil {
		t.Fatal(err)
	}
	if err := svc.CompleteCareTask(ctx, service.RequestMeta{RequestID: "req-collect-task"}, task.ID, 1); err != nil {
		t.Fatal(err)
	}
	if err := svc.HandoffCareTask(ctx, service.RequestMeta{RequestID: "req-handoff"}, repository.HandoffInput{CareTaskID: task.ID, To: staff, Location: "A-101", RecordedAt: now}, 2); err != nil {
		t.Fatal(err)
	}
	if err := svc.AcceptCareTask(ctx, service.RequestMeta{RequestID: "req-receive"}, repository.HandoffInput{CareTaskID: task.ID, To: staff, Location: "Care station", RecordedAt: now}, 3); err != nil {
		t.Fatal(err)
	}
	page, err := svc.ListCareTasks(ctx, 0, 10, plan.Plan.ID, domain.CareTaskAccepted)
	if err != nil || len(page.Items) != 1 {
		t.Fatalf("task listing = %+v, %v", page, err)
	}
	return plan, page.Items[0]
}

func TestCareTaskWorkflowPersistsAcrossOperations(t *testing.T) {
	pool, ctx := openDatabase(t)
	defer pool.Close()
	staff := insertStaffMember(t, ctx, pool, "caregiver")
	svc := service.New(repository.NewPostgres(pool))
	plan, task := createWorkflow(t, ctx, svc, staff)
	if plan.Plan.Status != domain.PlanDraft {
		t.Fatalf("created plan status = %s", plan.Plan.Status)
	}
	if task.Status != domain.CareTaskAccepted {
		t.Fatalf("task status = %s", task.Status)
	}
	if task.Version != 4 {
		t.Fatalf("task version = %d", task.Version)
	}
	var auditCount int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM audit_events WHERE object_id=$1`, task.ID).Scan(&auditCount); err != nil {
		t.Fatal(err)
	}
	if auditCount != 4 {
		t.Fatalf("audit count = %d, want 4", auditCount)
	}
}

func TestPlanCreationRollsBackWhenASecondResidentViolatesConstraint(t *testing.T) {
	pool, ctx := openDatabase(t)
	defer pool.Close()
	staff := insertStaffMember(t, ctx, pool, "care_supervisor")
	svc := service.New(repository.NewPostgres(pool))
	now := time.Now().UTC()
	_, err := svc.CreatePlan(ctx, service.RequestMeta{RequestID: "req-rollback"}, service.CreatePlanRequest{
		Code: "PLAN-ROLLBACK", Name: "Rollback test", Timezone: "UTC", StartsAt: now, EndsAt: now.Add(time.Hour), CreatedBy: staff,
		Residents: []repository.ResidentInput{{Code: "GOOD", RoomLabel: "A", RequiredTasks: 1}, {Code: "BAD", RoomLabel: "B", RequiredTasks: 0}},
	})
	if err == nil {
		t.Fatal("invalid second resident was accepted")
	}
	var count int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM care_plans WHERE code='PLAN-ROLLBACK'`).Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 0 {
		t.Fatalf("plan survived rollback: %d", count)
	}
}

func TestConcurrentCareTaskTransitionAllowsOnlyOneVersionWinner(t *testing.T) {
	pool, ctx := openDatabase(t)
	defer pool.Close()
	staff := insertStaffMember(t, ctx, pool, "caregiver")
	svc := service.New(repository.NewPostgres(pool))
	repo := repository.NewPostgres(pool)
	plan, task := createWorkflow(t, ctx, svc, staff)
	_ = plan
	// The workflow leaves the task at received/version 4. Two workers race to start testing.
	var wg sync.WaitGroup
	results := make(chan error, 2)
	for i := 0; i < 2; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			results <- repo.MoveCareTask(ctx, task.ID, domain.CareTaskInProgress, 4, time.Now().UTC())
		}()
	}
	wg.Wait()
	close(results)
	var success, conflict int
	for err := range results {
		if err == nil {
			success++
		} else if errors.Is(err, domain.ErrConflict) {
			conflict++
		}
	}
	if success != 1 || conflict != 1 {
		t.Fatalf("success=%d conflict=%d", success, conflict)
	}
}

func TestMigrationAndStateSurviveDatabaseReopen(t *testing.T) {
	pool, ctx := openDatabase(t)
	staff := insertStaffMember(t, ctx, pool, "caregiver")
	svc := service.New(repository.NewPostgres(pool))
	_, task := createWorkflow(t, ctx, svc, staff)
	pool.Close()
	url := os.Getenv("DATABASE_URL")
	reopened, err := db.Open(ctx, url, 5, 1)
	if err != nil {
		t.Fatal(err)
	}
	defer reopened.Close()
	loaded, err := repository.NewPostgres(reopened).GetCareTask(ctx, task.ID)
	if err != nil {
		t.Fatal(err)
	}
	if loaded.TaskCode != "S-001" || loaded.Status != domain.CareTaskAccepted {
		t.Fatalf("reopened task = %+v", loaded)
	}
}
