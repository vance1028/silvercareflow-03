package domain

import (
	"testing"
	"time"
)

func TestCollectionRequiresAnOpenPlanWindow(t *testing.T) {
	now := time.Date(2026, 8, 18, 12, 0, 0, 0, time.UTC)
	plan := Plan{Status: PlanActive, StartsAt: now.Add(-2 * time.Hour), EndsAt: now.Add(-time.Hour)}
	if PlanExecutionAllowed(plan, now) {
		t.Fatal("collection allowed after plan window ended")
	}
}
