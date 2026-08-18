package domain

import (
	"errors"
	"testing"
	"time"
)

func TestSearchDescendingSortAndPagination(t *testing.T) {
	items := []CareTask{{ID: "a", TaskCode: "A", Status: CareTaskAccepted}, {ID: "c", TaskCode: "C", Status: CareTaskAccepted}, {ID: "b", TaskCode: "B", Status: CareTaskAccepted}}
	got := SearchCareTasks(items, SearchRequest{Sort: SortCode, Desc: true, Limit: 2})
	if len(got) != 2 || got[0].ID != "c" || got[1].ID != "b" {
		t.Fatalf("got=%+v", got)
	}
}

func TestSamePlanRequiresAllCareTasksToMatch(t *testing.T) {
	if !SamePlan([]CareTask{{PlanID: "p"}, {PlanID: "p"}}) {
		t.Fatal("same plans rejected")
	}
	if SamePlan([]CareTask{{PlanID: "p"}, {PlanID: "q"}}) {
		t.Fatal("different plans accepted")
	}
}

func TestInterventionRejectsTooOldDueDate(t *testing.T) {
	now := time.Date(2026, 8, 18, 9, 0, 0, 0, time.UTC)
	d := Intervention{CareTaskID: "s", Kind: "reassess", Status: InterventionOpen, Reason: "bad", DueAt: now.Add(-25 * time.Hour)}
	if err := d.Validate(now); !errors.Is(err, ErrConflict) {
		t.Fatalf("error=%v", err)
	}
}

func TestCareRoundRejectsBlankCareTaskID(t *testing.T) {
	b := CareRound{Code: "B", Method: "m", Capacity: 2}
	if _, err := b.AddCareTasks([]string{""}); !errors.Is(err, ErrConflict) {
		t.Fatalf("error=%v", err)
	}
}

func TestUTCWindowRejectsLocalTime(t *testing.T) {
	start := time.Date(2026, 8, 18, 9, 0, 0, 0, time.Local)
	end := start.Add(time.Hour)
	if err := ValidateUTCWindow(start, end); !errors.Is(err, ErrConflict) {
		t.Fatalf("error=%v", err)
	}
}

func TestPlanSummaryContainsStableFields(t *testing.T) {
	p := Plan{ID: "p", Code: "P-1", Status: PlanDraft, Version: 3}
	summary := p.Summary()
	if summary["id"] != "p" || summary["version"] != int64(3) {
		t.Fatalf("summary=%+v", summary)
	}
}
