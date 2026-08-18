package service

import (
	"errors"
	"testing"
	"time"

	"eldercare-coordination/internal/domain"
	"eldercare-coordination/internal/repository"
)

func TestCreateCareRoundRejectsEmptyAndOversizedRequestsBeforePersistence(t *testing.T) {
	svc := New(nil)
	if _, err := svc.CreateCareRound(t.Context(), RequestMeta{}, repository.CareRoundInput{Code: "B", Method: "m", Capacity: 1}, nil); !errors.Is(err, domain.ErrCapacityExceeded) {
		t.Fatalf("empty careRound error = %v", err)
	}
	if _, err := svc.CreateCareRound(t.Context(), RequestMeta{}, repository.CareRoundInput{Code: "B", Method: "m", Capacity: 1}, []string{"a", "b"}); !errors.Is(err, domain.ErrCapacityExceeded) {
		t.Fatalf("oversized careRound error = %v", err)
	}
}

func TestCreatePlanRejectsMissingResidentsBeforeTransaction(t *testing.T) {
	svc := New(nil)
	now := time.Now().UTC()
	_, err := svc.CreatePlan(t.Context(), RequestMeta{}, CreatePlanRequest{Code: "P", Name: "Plan", Timezone: "UTC", StartsAt: now, EndsAt: now.Add(time.Hour), CreatedBy: "staff", Residents: nil})
	if !errors.Is(err, domain.ErrConflict) {
		t.Fatalf("missing residents error = %v", err)
	}
}

func TestReviewObservationRejectsInvalidCareTaskVersion(t *testing.T) {
	if domain.CareTaskStatus("in_progress").CanMoveTo(domain.CareTaskRejected) == false {
		t.Fatal("in-progress care should support rejection")
	}
	if domain.CareTaskStatus("planned").CanMoveTo(domain.CareTaskRejected) {
		t.Fatal("planned task cannot be rejected")
	}
}
