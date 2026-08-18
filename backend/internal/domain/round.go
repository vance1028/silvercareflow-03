package domain

import (
	"fmt"
	"strings"
)

type CareRound struct {
	ID        string
	Code      string
	Status    CareRoundStatus
	Method    string
	Capacity  int
	CareTasks []string
	Version   int64
}

func (b CareRound) Validate() error {
	if strings.TrimSpace(b.Code) == "" || strings.TrimSpace(b.Method) == "" {
		return fmt.Errorf("care round code and method are required: %w", ErrConflict)
	}
	if b.Capacity < 1 {
		return fmt.Errorf("care round capacity must be positive: %w", ErrConflict)
	}
	if len(b.CareTasks) > b.Capacity {
		return ErrCapacityExceeded
	}
	return nil
}

func (b CareRound) AddCareTasks(ids []string) (CareRound, error) {
	seen := make(map[string]struct{}, len(b.CareTasks))
	for _, id := range b.CareTasks {
		seen[id] = struct{}{}
	}
	for _, id := range ids {
		if strings.TrimSpace(id) == "" {
			return CareRound{}, fmt.Errorf("task id is empty: %w", ErrConflict)
		}
		if _, exists := seen[id]; exists {
			return CareRound{}, fmt.Errorf("duplicate task in care round: %w", ErrConflict)
		}
		seen[id] = struct{}{}
	}
	if len(b.CareTasks)+len(ids) > b.Capacity {
		return CareRound{}, ErrCapacityExceeded
	}
	b.CareTasks = append(append([]string(nil), b.CareTasks...), ids...)
	return b, nil
}
