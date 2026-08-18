package repository

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"eldercare-coordination/internal/db"
	"eldercare-coordination/internal/domain"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

type Postgres struct {
	pool *db.Pool
}

func NewPostgres(pool *db.Pool) *Postgres { return &Postgres{pool: pool} }

func (p *Postgres) InTx(ctx context.Context, fn func(Repository) error) error {
	tx, err := p.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin transaction: %w", err)
	}
	if err := fn(&transaction{tx: tx}); err != nil {
		_ = tx.Rollback(ctx)
		return err
	}
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit transaction: %w", err)
	}
	return nil
}

func (p *Postgres) Close() error { p.pool.Close(); return nil }

func (p *Postgres) CreatePlan(ctx context.Context, plan *domain.Plan) error {
	return createPlan(ctx, p.pool, plan)
}

func (p *Postgres) GetPlan(ctx context.Context, id string) (domain.Plan, error) {
	return getPlan(ctx, p.pool, id)
}

func (p *Postgres) AdvancePlan(ctx context.Context, id string, status domain.PlanStatus, version int64) error {
	return advancePlan(ctx, p.pool, id, status, version)
}

func (p *Postgres) CreateResident(ctx context.Context, in ResidentInput) (string, error) {
	return createResident(ctx, p.pool, in)
}
func (p *Postgres) CreateCareTask(ctx context.Context, in CareTaskInput) (domain.CareTask, error) {
	return createCareTask(ctx, p.pool, in)
}
func (p *Postgres) GetCareTask(ctx context.Context, id string) (domain.CareTask, error) {
	return getCareTask(ctx, p.pool, id)
}
func (p *Postgres) MoveCareTask(ctx context.Context, id string, status domain.CareTaskStatus, version int64, now time.Time) error {
	return moveCareTask(ctx, p.pool, id, status, version, now)
}
func (p *Postgres) RecordHandoff(ctx context.Context, in HandoffInput) error {
	return recordHandoff(ctx, p.pool, in)
}
func (p *Postgres) CreateCareRound(ctx context.Context, in CareRoundInput) (string, error) {
	return createCareRound(ctx, p.pool, in)
}
func (p *Postgres) AttachCareTasks(ctx context.Context, careRoundID string, taskIDs []string) error {
	return attachCareTasks(ctx, p.pool, careRoundID, taskIDs)
}
func (p *Postgres) CreateObservation(ctx context.Context, in ObservationInput) (string, error) {
	return createObservation(ctx, p.pool, in)
}
func (p *Postgres) ReviewObservationRecord(ctx context.Context, id string, accepted bool, version int64, now time.Time) error {
	return reviewObservationRecord(ctx, p.pool, id, accepted, version, now)
}
func (p *Postgres) CreateIntervention(ctx context.Context, in InterventionInput) (string, error) {
	return createIntervention(ctx, p.pool, in)
}
func (p *Postgres) ListCareTasks(ctx context.Context, offset, limit int, planID string, status domain.CareTaskStatus) (Page, error) {
	return listCareTasks(ctx, p.pool, offset, limit, planID, status)
}
func (p *Postgres) DueInterventions(ctx context.Context, before time.Time, limit int) ([]InterventionInput, error) {
	return dueInterventions(ctx, p.pool, before, limit)
}
func (p *Postgres) WriteAudit(ctx context.Context, in AuditInput) error {
	return writeAudit(ctx, p.pool, in)
}

type transaction struct{ tx pgx.Tx }

func (t *transaction) InTx(_ context.Context, _ func(Repository) error) error {
	return errors.New("nested transaction")
}
func (t *transaction) Close() error { return nil }
func (t *transaction) CreatePlan(ctx context.Context, p *domain.Plan) error {
	return createPlan(ctx, t.tx, p)
}
func (t *transaction) GetPlan(ctx context.Context, id string) (domain.Plan, error) {
	return getPlan(ctx, t.tx, id)
}
func (t *transaction) AdvancePlan(ctx context.Context, id string, s domain.PlanStatus, v int64) error {
	return advancePlan(ctx, t.tx, id, s, v)
}
func (t *transaction) CreateResident(ctx context.Context, in ResidentInput) (string, error) {
	return createResident(ctx, t.tx, in)
}
func (t *transaction) CreateCareTask(ctx context.Context, in CareTaskInput) (domain.CareTask, error) {
	return createCareTask(ctx, t.tx, in)
}
func (t *transaction) GetCareTask(ctx context.Context, id string) (domain.CareTask, error) {
	return getCareTask(ctx, t.tx, id)
}
func (t *transaction) MoveCareTask(ctx context.Context, id string, s domain.CareTaskStatus, v int64, now time.Time) error {
	return moveCareTask(ctx, t.tx, id, s, v, now)
}
func (t *transaction) RecordHandoff(ctx context.Context, in HandoffInput) error {
	return recordHandoff(ctx, t.tx, in)
}
func (t *transaction) CreateCareRound(ctx context.Context, in CareRoundInput) (string, error) {
	return createCareRound(ctx, t.tx, in)
}
func (t *transaction) AttachCareTasks(ctx context.Context, id string, ids []string) error {
	return attachCareTasks(ctx, t.tx, id, ids)
}
func (t *transaction) CreateObservation(ctx context.Context, in ObservationInput) (string, error) {
	return createObservation(ctx, t.tx, in)
}
func (t *transaction) ReviewObservationRecord(ctx context.Context, id string, accepted bool, v int64, now time.Time) error {
	return reviewObservationRecord(ctx, t.tx, id, accepted, v, now)
}
func (t *transaction) CreateIntervention(ctx context.Context, in InterventionInput) (string, error) {
	return createIntervention(ctx, t.tx, in)
}
func (t *transaction) ListCareTasks(ctx context.Context, offset, limit int, planID string, status domain.CareTaskStatus) (Page, error) {
	return listCareTasks(ctx, t.tx, offset, limit, planID, status)
}
func (t *transaction) DueInterventions(ctx context.Context, before time.Time, limit int) ([]InterventionInput, error) {
	return dueInterventions(ctx, t.tx, before, limit)
}
func (t *transaction) WriteAudit(ctx context.Context, in AuditInput) error {
	return writeAudit(ctx, t.tx, in)
}

type sqler interface {
	Exec(context.Context, string, ...any) (pgconn.CommandTag, error)
	Query(context.Context, string, ...any) (pgx.Rows, error)
	QueryRow(context.Context, string, ...any) pgx.Row
}

func createPlan(ctx context.Context, q sqler, plan *domain.Plan) error {
	_, err := q.Exec(ctx, `INSERT INTO care_plans(id,code,name,status,timezone,starts_at,ends_at,version,created_by) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9)`, plan.ID, plan.Code, plan.Name, plan.Status, plan.Timezone, plan.StartsAt, plan.EndsAt, plan.Version, plan.CreatedBy)
	return wrapWrite(err)
}

func getPlan(ctx context.Context, q sqler, id string) (domain.Plan, error) {
	var p domain.Plan
	err := q.QueryRow(ctx, `SELECT id,code,name,status,timezone,starts_at,ends_at,version,created_by FROM care_plans WHERE id=$1`, id).Scan(&p.ID, &p.Code, &p.Name, &p.Status, &p.Timezone, &p.StartsAt, &p.EndsAt, &p.Version, &p.CreatedBy)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Plan{}, domain.ErrNotFound
	}
	if err != nil {
		return domain.Plan{}, fmt.Errorf("get plan: %w", err)
	}
	return p, nil
}

func advancePlan(ctx context.Context, q sqler, id string, status domain.PlanStatus, version int64) error {
	result, err := q.Exec(ctx, `UPDATE care_plans SET status=$1,version=version+1 WHERE id=$2 AND version=$3`, status, id, version)
	if err != nil {
		return fmt.Errorf("advance plan: %w", err)
	}
	if result.RowsAffected() != 1 {
		return domain.ErrConflict
	}
	return nil
}

func createResident(ctx context.Context, q sqler, in ResidentInput) (string, error) {
	id := uuid.NewString()
	_, err := q.Exec(ctx, `INSERT INTO plan_residents(id,plan_id,code,room_label,required_tasks) VALUES ($1,$2,$3,$4,$5)`, id, in.PlanID, in.Code, in.RoomLabel, in.RequiredTasks)
	return wrapID(err, id)
}

func createCareTask(ctx context.Context, q sqler, in CareTaskInput) (domain.CareTask, error) {
	s := domain.CareTask{ID: uuid.NewString(), PlanID: in.PlanID, ResidentID: in.ResidentID, TaskCode: in.TaskCode, Status: domain.CareTaskPlanned, ExpiresAt: in.ExpiresAt, Version: 1}
	_, err := q.Exec(ctx, `INSERT INTO care_tasks(id,plan_id,resident_id,task_code,status,expires_at,version) VALUES ($1,$2,$3,$4,$5,$6,$7)`, s.ID, s.PlanID, s.ResidentID, s.TaskCode, s.Status, s.ExpiresAt, s.Version)
	return wrapCareTask(err, s)
}

func getCareTask(ctx context.Context, q sqler, id string) (domain.CareTask, error) {
	var s domain.CareTask
	err := q.QueryRow(ctx, `SELECT id,plan_id,resident_id,task_code,status,completed_at,accepted_at,expires_at,version FROM care_tasks WHERE id=$1`, id).Scan(&s.ID, &s.PlanID, &s.ResidentID, &s.TaskCode, &s.Status, &s.CompletedAt, &s.AcceptedAt, &s.ExpiresAt, &s.Version)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.CareTask{}, domain.ErrNotFound
	}
	if err != nil {
		return domain.CareTask{}, fmt.Errorf("get task: %w", err)
	}
	return s, nil
}

func moveCareTask(ctx context.Context, q sqler, id string, status domain.CareTaskStatus, version int64, now time.Time) error {
	if status == domain.CareTaskCompleted {
		result, err := q.Exec(ctx, `WITH eligible_resident AS (
			SELECT id FROM plan_residents WHERE id=(SELECT resident_id FROM care_tasks WHERE id=$3) AND completed_tasks < required_tasks FOR UPDATE
		), updated AS (
			UPDATE care_tasks SET status=$1,version=version+1,completed_at=$2 WHERE id=$3 AND version=$4 AND EXISTS (SELECT 1 FROM eligible_resident) RETURNING resident_id
		)
		UPDATE plan_residents SET completed_tasks=completed_tasks+1 WHERE id IN (SELECT resident_id FROM updated)`, status, now, id, version)
		if err != nil {
			return fmt.Errorf("complete task: %w", err)
		}
		if result.RowsAffected() != 1 {
			return domain.ErrConflict
		}
		return nil
	}
	result, err := q.Exec(ctx, `UPDATE care_tasks SET status=$1,version=version+1,completed_at=CASE WHEN $1='completed' THEN $2 ELSE completed_at END,accepted_at=CASE WHEN $1='accepted' THEN $2 ELSE accepted_at END WHERE id=$3 AND version=$4`, status, now, id, version)
	if err != nil {
		return fmt.Errorf("move task: %w", err)
	}
	if result.RowsAffected() != 1 {
		return domain.ErrConflict
	}
	return nil
}

func recordHandoff(ctx context.Context, q sqler, in HandoffInput) error {
	_, err := q.Exec(ctx, `INSERT INTO handoff_events(id,care_task_id,from_staff,to_staff,location,recorded_at,note) VALUES ($1,$2,$3,$4,$5,$6,$7)`, uuid.NewString(), in.CareTaskID, in.From, in.To, in.Location, in.RecordedAt, in.Note)
	return wrapWrite(err)
}

func createCareRound(ctx context.Context, q sqler, in CareRoundInput) (string, error) {
	id := uuid.NewString()
	_, err := q.Exec(ctx, `INSERT INTO care_rounds(id,code,status,method,capacity) VALUES ($1,$2,'planned',$3,$4)`, id, in.Code, in.Method, in.Capacity)
	return wrapID(err, id)
}

func attachCareTasks(ctx context.Context, q sqler, careRoundID string, taskIDs []string) error {
	for _, taskID := range taskIDs {
		if _, err := q.Exec(ctx, `INSERT INTO care_round_tasks(care_round_id,care_task_id) VALUES ($1,$2)`, careRoundID, taskID); err != nil {
			return wrapWrite(err)
		}
		result, err := q.Exec(ctx, `UPDATE care_tasks SET status='in_progress',version=version+1 WHERE id=$1 AND status='accepted' AND expires_at >= now()`, taskID)
		if err != nil {
			return wrapWrite(err)
		}
		if result.RowsAffected() != 1 {
			return fmt.Errorf("task %s is not eligible for care-round execution: %w", taskID, domain.ErrInvalidTransition)
		}
	}
	return nil
}

func createObservation(ctx context.Context, q sqler, in ObservationInput) (string, error) {
	id := uuid.NewString()
	_, err := q.Exec(ctx, `INSERT INTO care_observations(id,care_task_id,care_round_id,recorded_by,status,risk_score,scale,alert_threshold,observed_at) VALUES ($1,$2,$3,$4,'pending',$5,$6,$7,$8)`, id, in.CareTaskID, in.CareRoundID, in.RecorderID, in.RiskScore, in.Scale, in.AlertThreshold, in.ObservedAt)
	return wrapID(err, id)
}

func reviewObservationRecord(ctx context.Context, q sqler, id string, accepted bool, version int64, now time.Time) error {
	status := domain.ObservationVerified
	if !accepted {
		status = domain.ObservationRejected
	}
	result, err := q.Exec(ctx, `UPDATE care_observations SET status=$1,reviewed_at=$2,version=version+1 WHERE id=$3 AND status='pending' AND version=$4`, status, now, id, version)
	if err != nil {
		return fmt.Errorf("review observation: %w", err)
	}
	if result.RowsAffected() != 1 {
		return domain.ErrConflict
	}
	return nil
}

func createIntervention(ctx context.Context, q sqler, in InterventionInput) (string, error) {
	id := uuid.NewString()
	_, err := q.Exec(ctx, `INSERT INTO interventions(id,care_task_id,kind,status,reason,due_at) VALUES ($1,$2,$3,'open',$4,$5)`, id, in.CareTaskID, in.Kind, in.Reason, in.DueAt)
	return wrapID(err, id)
}

func listCareTasks(ctx context.Context, q sqler, offset, limit int, planID string, status domain.CareTaskStatus) (Page, error) {
	page := Page{Offset: offset, Limit: limit, Items: make([]domain.CareTask, 0)}
	args := []any{limit, offset}
	where := "WHERE TRUE"
	if planID != "" {
		args = append(args, planID)
		where += fmt.Sprintf(" AND plan_id=$%d", len(args))
	}
	if status != "" {
		args = append(args, status)
		where += fmt.Sprintf(" AND status=$%d", len(args))
	}
	query := fmt.Sprintf(`SELECT id,plan_id,resident_id,task_code,status,completed_at,accepted_at,expires_at,version FROM care_tasks %s ORDER BY created_at DESC LIMIT $1 OFFSET $2`, where)
	rows, err := q.Query(ctx, query, args...)
	if err != nil {
		return Page{}, fmt.Errorf("list care_tasks: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var s domain.CareTask
		if err := rows.Scan(&s.ID, &s.PlanID, &s.ResidentID, &s.TaskCode, &s.Status, &s.CompletedAt, &s.AcceptedAt, &s.ExpiresAt, &s.Version); err != nil {
			return Page{}, fmt.Errorf("scan task: %w", err)
		}
		page.Items = append(page.Items, s)
	}
	if err := rows.Err(); err != nil {
		return Page{}, fmt.Errorf("list task rows: %w", err)
	}
	countWhere := "WHERE TRUE"
	countArgs := make([]any, 0, len(args)-2)
	if planID != "" {
		countArgs = append(countArgs, planID)
		countWhere += fmt.Sprintf(" AND plan_id=$%d", len(countArgs))
	}
	if status != "" {
		countArgs = append(countArgs, status)
		countWhere += fmt.Sprintf(" AND status=$%d", len(countArgs))
	}
	countQuery := fmt.Sprintf("SELECT count(*) FROM care_tasks %s", countWhere)
	if err := q.QueryRow(ctx, countQuery, countArgs...).Scan(&page.Total); err != nil {
		return Page{}, fmt.Errorf("count care_tasks: %w", err)
	}
	return page, nil
}

func dueInterventions(ctx context.Context, q sqler, before time.Time, limit int) ([]InterventionInput, error) {
	rows, err := q.Query(ctx, `SELECT care_task_id,kind,reason,due_at FROM interventions WHERE status IN ('open','in_progress') AND due_at <= $1 ORDER BY due_at LIMIT $2`, before, limit)
	if err != nil {
		return nil, fmt.Errorf("due interventions: %w", err)
	}
	defer rows.Close()
	out := make([]InterventionInput, 0)
	for rows.Next() {
		var item InterventionInput
		if err := rows.Scan(&item.CareTaskID, &item.Kind, &item.Reason, &item.DueAt); err != nil {
			return nil, fmt.Errorf("scan intervention: %w", err)
		}
		out = append(out, item)
	}
	return out, rows.Err()
}

func writeAudit(ctx context.Context, q sqler, in AuditInput) error {
	detail := in.Detail
	if len(detail) == 0 {
		detail = []byte(`{}`)
	}
	if !json.Valid(detail) {
		return fmt.Errorf("invalid audit detail: %w", domain.ErrConflict)
	}
	_, err := q.Exec(ctx, `INSERT INTO audit_events(id,request_id,staff_id,object_type,object_id,action,outcome,detail) VALUES ($1,$2,$3,$4,$5,$6,$7,$8)`, uuid.NewString(), in.RequestID, in.StaffMemberID, in.ObjectType, in.ObjectID, in.Action, in.Outcome, detail)
	return wrapWrite(err)
}

func wrapWrite(err error) error {
	if err == nil {
		return nil
	}
	var postgresError *pgconn.PgError
	if errors.As(err, &postgresError) {
		switch postgresError.Code {
		case "22003", "22P02", "23502", "23503", "23505", "23514":
			return fmt.Errorf("repository write: %w: %w", err, domain.ErrConflict)
		}
	}
	return fmt.Errorf("repository write: %w", err)
}
func wrapID(err error, id string) (string, error) {
	if err != nil {
		return "", wrapWrite(err)
	}
	return id, nil
}
func wrapCareTask(err error, s domain.CareTask) (domain.CareTask, error) {
	if err != nil {
		return domain.CareTask{}, wrapWrite(err)
	}
	return s, nil
}
