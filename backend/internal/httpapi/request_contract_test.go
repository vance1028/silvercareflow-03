package httpapi

import (
	"encoding/json"
	"testing"
	"time"

	"eldercare-coordination/internal/repository"
)

func TestRepositoryInputsDecodePublicJSONFields(t *testing.T) {
	observedAt := "2026-08-18T09:00:00Z"

	var task repository.CareTaskInput
	decodeContractJSON(t, `{"plan_id":"plan-1","resident_id":"resident-1","task_code":"S-1","expires_at":"2026-08-18T10:00:00Z"}`, &task)
	if task.PlanID != "plan-1" || task.ResidentID != "resident-1" || task.TaskCode != "S-1" || task.ExpiresAt.IsZero() {
		t.Fatalf("task input = %+v", task)
	}

	var careRound careRoundRequest
	decodeContractJSON(t, `{"code":"ROUND-1","method":"evening-care","capacity":2,"care_task_ids":["task-1"]}`, &careRound)
	if careRound.Code != "ROUND-1" || careRound.Method != "evening-care" || careRound.Capacity != 2 || len(careRound.CareTaskIDs) != 1 {
		t.Fatalf("careRound input = %+v", careRound)
	}

	var observation repository.ObservationInput
	decodeContractJSON(t, `{"care_task_id":"task-1","care_round_id":"round-1","recorded_by":"nurse-1","risk_score":2.5,"scale":"care-risk","alert_threshold":5,"observed_at":"`+observedAt+`"}`, &observation)
	if observation.CareTaskID != "task-1" || observation.CareRoundID != "round-1" || observation.RecorderID != "nurse-1" || observation.ObservedAt.IsZero() {
		t.Fatalf("observation input = %+v", observation)
	}

	var intervention repository.InterventionInput
	decodeContractJSON(t, `{"care_task_id":"task-1","kind":"repeat_care","reason":"verification","due_at":"2026-08-18T11:00:00Z"}`, &intervention)
	if intervention.CareTaskID != "task-1" || intervention.Kind != "repeat_care" || intervention.DueAt.IsZero() {
		t.Fatalf("intervention input = %+v", intervention)
	}

	if observation.ObservedAt.Format(time.RFC3339) != observedAt {
		t.Fatalf("observed_at = %s", observation.ObservedAt.Format(time.RFC3339))
	}
}

func decodeContractJSON(t *testing.T, value string, destination any) {
	t.Helper()
	if err := json.Unmarshal([]byte(value), destination); err != nil {
		t.Fatal(err)
	}
}
