package repository

import (
	"context"
	"fmt"

	"eldercare-coordination/internal/domain"
)

func (p *Postgres) CreateCareTasksBulk(ctx context.Context, inputs []CareTaskInput) ([]domain.CareTask, error) {
	var care_tasks []domain.CareTask
	err := p.InTx(ctx, func(tx Repository) error {
		for _, input := range inputs {
			task, err := tx.CreateCareTask(ctx, input)
			if err != nil {
				return fmt.Errorf("create task %s: %w", input.TaskCode, err)
			}
			care_tasks = append(care_tasks, task)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return append([]domain.CareTask(nil), care_tasks...), nil
}

func ValidateBulkCapacity(inputs []CareTaskInput, capacity int) error {
	if capacity < 1 || len(inputs) > capacity {
		return domain.ErrCapacityExceeded
	}
	return nil
}
