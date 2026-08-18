package domain

import (
	"errors"
	"testing"
)

func TestCareRoundAddsCareTasksWithoutSharingSlice(t *testing.T) {
	b := CareRound{Code: "B-1", Method: "water-ph", Capacity: 3, CareTasks: []string{"s1"}}
	updated, err := b.AddCareTasks([]string{"s2"})
	if err != nil {
		t.Fatal(err)
	}
	updated.CareTasks[0] = "changed"
	if b.CareTasks[0] != "s1" {
		t.Fatal("careRound input slice was polluted")
	}
	if len(updated.CareTasks) != 2 {
		t.Fatalf("care_tasks = %v", updated.CareTasks)
	}
}

func TestCareRoundRejectsDuplicateAndCapacityOverflow(t *testing.T) {
	b := CareRound{Code: "B-1", Method: "water-ph", Capacity: 2, CareTasks: []string{"s1"}}
	if _, err := b.AddCareTasks([]string{"s1"}); !errors.Is(err, ErrConflict) {
		t.Fatalf("duplicate error = %v", err)
	}
	if _, err := b.AddCareTasks([]string{"s2", "s3"}); !errors.Is(err, ErrCapacityExceeded) {
		t.Fatalf("capacity error = %v", err)
	}
}

func TestCareRoundValidation(t *testing.T) {
	if err := (CareRound{Code: "B", Method: "m", Capacity: 1}).Validate(); err != nil {
		t.Fatal(err)
	}
	if err := (CareRound{Code: "B", Method: "m", Capacity: 0}).Validate(); !errors.Is(err, ErrConflict) {
		t.Fatalf("invalid capacity error = %v", err)
	}
}
