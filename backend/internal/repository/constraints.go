package repository

import (
	"context"
	"fmt"
)

func (p *Postgres) CheckConstraints(ctx context.Context) error {
	checks := []struct{ name, query string }{
		{"schema_migrations", `SELECT 1 FROM schema_migrations LIMIT 1`},
		{"care_plans", `SELECT 1 FROM care_plans LIMIT 1`},
		{"care_tasks", `SELECT 1 FROM care_tasks LIMIT 1`},
		{"audit_events", `SELECT 1 FROM audit_events LIMIT 1`},
	}
	for _, check := range checks {
		if _, err := p.pool.Exec(ctx, check.query); err != nil {
			return fmt.Errorf("constraint check %s: %w", check.name, err)
		}
	}
	return nil
}
