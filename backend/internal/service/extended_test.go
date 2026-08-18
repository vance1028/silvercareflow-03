package service

import (
	"errors"
	"testing"
	"time"

	"eldercare-coordination/internal/domain"
	"eldercare-coordination/internal/repository"
)

func TestAuthorizeRequiresRepositoryAndPermission(t *testing.T) {
	svc := New(nil)
	if err := svc.Authorize(t.Context(), "staff", "complete"); err == nil {
		t.Fatal("authorization succeeded without repository")
	}
}

func TestOpenInterventionRejectsOldDueTime(t *testing.T) {
	svc := New(nil).WithClock(func() time.Time { return time.Date(2026, 8, 18, 9, 0, 0, 0, time.UTC) })
	_, err := svc.OpenIntervention(t.Context(), RequestMeta{}, repository.InterventionInput{CareTaskID: "s1", Kind: "reassess", Reason: "bad", DueAt: time.Date(2026, 8, 1, 0, 0, 0, 0, time.UTC)})
	if !errors.Is(err, domain.ErrConflict) {
		t.Fatalf("error=%v", err)
	}
}

func TestValidateBulkForResidentRejectsMixedResidents(t *testing.T) {
	svc := New(nil).WithClock(time.Now)
	requests := []domain.CareTaskRequest{{PlanID: "p", ResidentID: "s1", TaskCode: "S-1", ExpiresAt: time.Now().Add(time.Hour)}, {PlanID: "p", ResidentID: "s2", TaskCode: "S-2", ExpiresAt: time.Now().Add(time.Hour)}}
	if err := svc.ValidateBulkForResident(requests, "s1"); !errors.Is(err, domain.ErrConflict) {
		t.Fatalf("error=%v", err)
	}
}
