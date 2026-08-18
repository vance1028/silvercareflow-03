package integration

import (
	"errors"
	"testing"
	"time"

	"eldercare-coordination/internal/domain"
	"eldercare-coordination/internal/repository"
	"eldercare-coordination/internal/service"
)

func resultWorkflow(t *testing.T) (*service.Service, *repository.Postgres, string, string, string, string) {
	t.Helper()
	pool, ctx := openDatabase(t)
	t.Cleanup(pool.Close)
	field := insertStaffMember(t, ctx, pool, "caregiver")
	recorder := insertStaffMember(t, ctx, pool, "nurse")
	now := time.Now().UTC()
	svc := service.New(repository.NewPostgres(pool)).WithClock(func() time.Time { return now })
	plan, err := svc.CreatePlan(ctx, service.RequestMeta{RequestID: "result-plan"}, service.CreatePlanRequest{
		Code: "RESULT-PLAN", Name: "Result plan", Timezone: "UTC", StartsAt: now.Add(-time.Hour), EndsAt: now.Add(time.Hour), CreatedBy: field,
		Residents: []repository.ResidentInput{{Code: "RESULT-SITE", RoomLabel: "Lab", RequiredTasks: 2}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := svc.SchedulePlan(ctx, service.RequestMeta{RequestID: "schedule"}, plan.Plan.ID, 1); err != nil {
		t.Fatal(err)
	}
	if err := svc.ActivatePlan(ctx, service.RequestMeta{RequestID: "completeing"}, plan.Plan.ID, 2); err != nil {
		t.Fatal(err)
	}
	ids := make([]string, 0, 2)
	for i, code := range []string{"RESULT-SAMPLE-1", "RESULT-SAMPLE-2"} {
		task, err := svc.CreateCareTask(ctx, service.RequestMeta{RequestID: code}, repository.CareTaskInput{PlanID: plan.Plan.ID, ResidentID: plan.ResidentIDs[0], TaskCode: code, ExpiresAt: now.Add(time.Hour)})
		if err != nil {
			t.Fatal(err)
		}
		if err := svc.CompleteCareTask(ctx, service.RequestMeta{RequestID: "complete"}, task.ID, 1); err != nil {
			t.Fatal(err)
		}
		if err := svc.HandoffChecked(ctx, service.RequestMeta{RequestID: "handoff"}, repository.HandoffInput{CareTaskID: task.ID, To: field, Location: "Field", RecordedAt: now}, 2); err != nil {
			t.Fatal(err)
		}
		from := field
		if err := svc.AcceptChecked(ctx, service.RequestMeta{RequestID: "receive"}, repository.HandoffInput{CareTaskID: task.ID, From: &from, To: recorder, Location: "Lab", RecordedAt: now.Add(time.Duration(i+1) * time.Minute)}, 3); err != nil {
			t.Fatal(err)
		}
		ids = append(ids, task.ID)
	}
	return svc, repository.NewPostgres(pool), recorder, ids[0], ids[1], plan.Plan.ID
}

func assertConflict(t *testing.T, err error) {
	t.Helper()
	if !errors.Is(err, domain.ErrConflict) {
		t.Fatalf("error=%v", err)
	}
}

func TestReviewRejectsObservationCareTaskMismatch(t *testing.T) {
	svc, _, recorder, first, second, _ := resultWorkflow(t)
	ctx := t.Context()
	firstCareRound, err := svc.CreateCareRound(ctx, service.RequestMeta{RequestID: "careRound-1"}, repository.CareRoundInput{Code: "REVIEW-BATCH-1", Method: "metals", Capacity: 1}, []string{first})
	if err != nil {
		t.Fatal(err)
	}
	secondCareRound, err := svc.CreateCareRound(ctx, service.RequestMeta{RequestID: "careRound-2"}, repository.CareRoundInput{Code: "REVIEW-BATCH-2", Method: "metals", Capacity: 1}, []string{second})
	if err != nil {
		t.Fatal(err)
	}
	if err := svc.StartCareRound(ctx, service.RequestMeta{RequestID: "start-1"}, firstCareRound, 1); err != nil {
		t.Fatal(err)
	}
	if err := svc.StartCareRound(ctx, service.RequestMeta{RequestID: "start-2"}, secondCareRound, 1); err != nil {
		t.Fatal(err)
	}
	observationID, err := svc.SubmitObservation(ctx, service.RequestMeta{RequestID: "result"}, repository.ObservationInput{CareTaskID: first, CareRoundID: firstCareRound, RecorderID: recorder, RiskScore: 1, Scale: "mg/L", AlertThreshold: 2, ObservedAt: time.Now().UTC()})
	if err != nil {
		t.Fatal(err)
	}
	err = svc.ReviewObservation(ctx, service.RequestMeta{RequestID: "review"}, observationID, second, true, 1, 5)
	assertConflict(t, err)
}
