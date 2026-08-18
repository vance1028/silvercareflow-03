package repository

import (
	"context"
	"time"

	"eldercare-coordination/internal/domain"
)

type Page struct {
	Items  []domain.CareTask `json:"items"`
	Total  int               `json:"total"`
	Offset int               `json:"offset"`
	Limit  int               `json:"limit"`
}

type ResidentInput struct {
	PlanID        string `json:"plan_id"`
	Code          string `json:"code"`
	RoomLabel     string `json:"room_label"`
	RequiredTasks int    `json:"required_tasks"`
}

type CareTaskInput struct {
	PlanID     string    `json:"plan_id"`
	ResidentID string    `json:"resident_id"`
	TaskCode   string    `json:"task_code"`
	ExpiresAt  time.Time `json:"expires_at"`
}

type HandoffInput struct {
	CareTaskID string
	From       *string
	To         string
	Location   string
	RecordedAt time.Time
	Note       string
}

type CareRoundInput struct {
	Code     string `json:"code"`
	Method   string `json:"method"`
	Capacity int    `json:"capacity"`
}

type ObservationInput struct {
	CareTaskID     string    `json:"care_task_id"`
	CareRoundID    string    `json:"care_round_id"`
	RecorderID     string    `json:"recorded_by"`
	RiskScore      float64   `json:"risk_score"`
	Scale          string    `json:"scale"`
	AlertThreshold float64   `json:"alert_threshold"`
	ObservedAt     time.Time `json:"observed_at"`
}

type InterventionInput struct {
	CareTaskID string    `json:"care_task_id"`
	Kind       string    `json:"kind"`
	Reason     string    `json:"reason"`
	DueAt      time.Time `json:"due_at"`
}

type AuditInput struct {
	RequestID     string
	StaffMemberID *string
	ObjectType    string
	ObjectID      string
	Action        string
	Outcome       string
	Detail        []byte
}

type Repository interface {
	InTx(context.Context, func(Repository) error) error
	CreatePlan(context.Context, *domain.Plan) error
	GetPlan(context.Context, string) (domain.Plan, error)
	AdvancePlan(context.Context, string, domain.PlanStatus, int64) error
	CreateResident(context.Context, ResidentInput) (string, error)
	CreateCareTask(context.Context, CareTaskInput) (domain.CareTask, error)
	GetCareTask(context.Context, string) (domain.CareTask, error)
	MoveCareTask(context.Context, string, domain.CareTaskStatus, int64, time.Time) error
	RecordHandoff(context.Context, HandoffInput) error
	CreateCareRound(context.Context, CareRoundInput) (string, error)
	AttachCareTasks(context.Context, string, []string) error
	CreateObservation(context.Context, ObservationInput) (string, error)
	ReviewObservationRecord(context.Context, string, bool, int64, time.Time) error
	CreateIntervention(context.Context, InterventionInput) (string, error)
	ListCareTasks(context.Context, int, int, string, domain.CareTaskStatus) (Page, error)
	DueInterventions(context.Context, time.Time, int) ([]InterventionInput, error)
	WriteAudit(context.Context, AuditInput) error
	Close() error
}
