package service

import (
	"context"
	"fmt"
	"time"

	"eldercare-coordination/internal/domain"
	"eldercare-coordination/internal/repository"
	"github.com/google/uuid"
)

type Clock func() time.Time

type Service struct {
	repo repository.Repository
	now  Clock
}

func New(repo repository.Repository) *Service {
	return &Service{repo: repo, now: func() time.Time { return time.Now().UTC() }}
}

func (s *Service) WithClock(clock Clock) *Service {
	if clock != nil {
		s.now = clock
	}
	return s
}

type RequestMeta struct {
	RequestID     string
	StaffMemberID *string
}

type CreatePlanRequest struct {
	Code      string
	Name      string
	Timezone  string
	StartsAt  time.Time
	EndsAt    time.Time
	CreatedBy string
	Residents []repository.ResidentInput
}

type CreatePlanResponse struct {
	Plan        domain.Plan `json:"plan"`
	ResidentIDs []string    `json:"resident_ids"`
}

func (s *Service) CreatePlan(ctx context.Context, meta RequestMeta, in CreatePlanRequest) (CreatePlanResponse, error) {
	if in.Code == "" || in.Name == "" || in.CreatedBy == "" || len(in.Residents) == 0 {
		return CreatePlanResponse{}, fmt.Errorf("code, name, creator and residents are required: %w", domain.ErrConflict)
	}
	if err := domain.ValidateBusinessCode(in.Code); err != nil {
		return CreatePlanResponse{}, err
	}
	if err := validateCode(in.Name, "plan name"); err != nil {
		return CreatePlanResponse{}, err
	}
	if _, err := time.LoadLocation(in.Timezone); err != nil {
		return CreatePlanResponse{}, fmt.Errorf("invalid plan timezone: %w", domain.ErrConflict)
	}
	seenResidents := make(map[string]struct{}, len(in.Residents))
	for _, resident := range in.Residents {
		if err := (domain.Resident{Code: resident.Code, RoomLabel: resident.RoomLabel, RequiredTasks: resident.RequiredTasks}).Validate(); err != nil {
			return CreatePlanResponse{}, err
		}
		if err := domain.ValidateBusinessCode(resident.Code); err != nil {
			return CreatePlanResponse{}, err
		}
		if _, exists := seenResidents[resident.Code]; exists {
			return CreatePlanResponse{}, fmt.Errorf("duplicate resident code %s: %w", resident.Code, domain.ErrConflict)
		}
		seenResidents[resident.Code] = struct{}{}
	}
	plan := domain.Plan{ID: uuid.NewString(), Code: in.Code, Name: in.Name, Status: domain.PlanDraft, Timezone: in.Timezone, StartsAt: in.StartsAt, EndsAt: in.EndsAt, Version: 1, CreatedBy: in.CreatedBy}
	if err := plan.ValidateWindow(s.now()); err != nil {
		return CreatePlanResponse{}, err
	}
	response := CreatePlanResponse{Plan: plan, ResidentIDs: make([]string, 0, len(in.Residents))}
	err := s.repo.InTx(ctx, func(tx repository.Repository) error {
		if err := tx.CreatePlan(ctx, &plan); err != nil {
			return err
		}
		for _, resident := range in.Residents {
			resident.PlanID = plan.ID
			id, err := tx.CreateResident(ctx, resident)
			if err != nil {
				return err
			}
			response.ResidentIDs = append(response.ResidentIDs, id)
		}
		return tx.WriteAudit(ctx, audit(meta, "care_plan", plan.ID, "create", "success", nil))
	})
	if err != nil {
		return CreatePlanResponse{}, err
	}
	return response, nil
}

func (s *Service) SchedulePlan(ctx context.Context, meta RequestMeta, id string, version int64) error {
	return s.advancePlan(ctx, meta, id, domain.PlanScheduled, version, "schedule")
}

func (s *Service) ActivatePlan(ctx context.Context, meta RequestMeta, id string, version int64) error {
	return s.advancePlan(ctx, meta, id, domain.PlanActive, version, "activate")
}

func (s *Service) ClosePlan(ctx context.Context, meta RequestMeta, id string, version int64) error {
	return s.advancePlan(ctx, meta, id, domain.PlanClosed, version, "close")
}

func (s *Service) advancePlan(ctx context.Context, meta RequestMeta, id string, next domain.PlanStatus, version int64, action string) error {
	return s.repo.InTx(ctx, func(tx repository.Repository) error {
		plan, err := tx.GetPlan(ctx, id)
		if err != nil {
			return err
		}
		if !plan.Status.CanMoveTo(next) {
			return fmt.Errorf("plan %s: %w", id, domain.ErrInvalidTransition)
		}
		if err := tx.AdvancePlan(ctx, id, next, version); err != nil {
			return err
		}
		return tx.WriteAudit(ctx, audit(meta, "care_plan", id, action, "success", nil))
	})
}

func (s *Service) CreateCareTask(ctx context.Context, meta RequestMeta, in repository.CareTaskInput) (domain.CareTask, error) {
	request := domain.CareTaskRequest{PlanID: in.PlanID, ResidentID: in.ResidentID, TaskCode: in.TaskCode, ExpiresAt: in.ExpiresAt}
	if err := request.Validate(s.now()); err != nil {
		return domain.CareTask{}, err
	}
	if err := domain.ValidateBusinessCode(in.TaskCode); err != nil {
		return domain.CareTask{}, err
	}
	var task domain.CareTask
	err := s.repo.InTx(ctx, func(tx repository.Repository) error {
		placement, ok := tx.(interface {
			ValidatePlanResident(context.Context, string, string) error
		})
		if !ok {
			return fmt.Errorf("task placement repository unavailable")
		}
		if err := placement.ValidatePlanResident(ctx, in.PlanID, in.ResidentID); err != nil {
			return err
		}
		var err error
		task, err = tx.CreateCareTask(ctx, in)
		if err != nil {
			return err
		}
		return tx.WriteAudit(ctx, audit(meta, "care_task", task.ID, "create", "success", nil))
	})
	return task, err
}

func (s *Service) CompleteCareTask(ctx context.Context, meta RequestMeta, id string, version int64) error {
	return s.moveCareTask(ctx, meta, id, version, domain.CareTaskCompleted, "complete")
}

func (s *Service) HandoffCareTask(ctx context.Context, meta RequestMeta, in repository.HandoffInput, version int64) error {
	return s.repo.InTx(ctx, func(tx repository.Repository) error {
		if err := tx.MoveCareTask(ctx, in.CareTaskID, domain.CareTaskHandoffPending, version, in.RecordedAt); err != nil {
			return err
		}
		if err := tx.RecordHandoff(ctx, in); err != nil {
			return err
		}
		return tx.WriteAudit(ctx, audit(meta, "care_task", in.CareTaskID, "handoff", "success", nil))
	})
}

func (s *Service) AcceptCareTask(ctx context.Context, meta RequestMeta, in repository.HandoffInput, version int64) error {
	return s.repo.InTx(ctx, func(tx repository.Repository) error {
		if err := tx.MoveCareTask(ctx, in.CareTaskID, domain.CareTaskAccepted, version, in.RecordedAt); err != nil {
			return err
		}
		if err := tx.RecordHandoff(ctx, in); err != nil {
			return err
		}
		return tx.WriteAudit(ctx, audit(meta, "care_task", in.CareTaskID, "accept", "success", nil))
	})
}

func (s *Service) CreateCareRound(ctx context.Context, meta RequestMeta, in repository.CareRoundInput, taskIDs []string) (string, error) {
	if len(taskIDs) == 0 || len(taskIDs) > in.Capacity {
		return "", domain.ErrCapacityExceeded
	}
	if err := (domain.CareRound{Code: in.Code, Method: in.Method, Capacity: in.Capacity, CareTasks: taskIDs}).Validate(); err != nil {
		return "", err
	}
	if err := domain.ValidateBusinessCode(in.Code); err != nil {
		return "", err
	}
	if err := validateIDs(taskIDs); err != nil {
		return "", err
	}
	var id string
	err := s.repo.InTx(ctx, func(tx repository.Repository) error {
		var err error
		id, err = tx.CreateCareRound(ctx, in)
		if err != nil {
			return err
		}
		if err := tx.AttachCareTasks(ctx, id, append([]string(nil), taskIDs...)); err != nil {
			return err
		}
		return tx.WriteAudit(ctx, audit(meta, "care_round", id, "create", "success", nil))
	})
	return id, err
}

func (s *Service) SubmitObservation(ctx context.Context, meta RequestMeta, in repository.ObservationInput) (string, error) {
	if in.CareTaskID == "" || in.CareRoundID == "" || in.RecorderID == "" || in.ObservedAt.IsZero() {
		return "", fmt.Errorf("observation identifiers and observed_at are required: %w", domain.ErrConflict)
	}
	if err := domain.ValidateObservation(in.RiskScore, in.AlertThreshold, in.Scale); err != nil {
		return "", err
	}
	var id string
	err := s.repo.InTx(ctx, func(tx repository.Repository) error {
		target, ok := tx.(interface {
			ValidateObservationTarget(context.Context, string, string) error
			GetStaffMember(context.Context, string) (domain.StaffMember, error)
		})
		if !ok {
			return fmt.Errorf("observation target repository unavailable")
		}
		if err := target.ValidateObservationTarget(ctx, in.CareTaskID, in.CareRoundID); err != nil {
			return err
		}
		recorder, err := target.GetStaffMember(ctx, in.RecorderID)
		if err != nil {
			return err
		}
		if !recorder.CanRecordObservation() {
			return fmt.Errorf("staff role %s cannot record observations: %w", recorder.Role, domain.ErrConflict)
		}
		id, err = tx.CreateObservation(ctx, in)
		if err != nil {
			return err
		}
		return tx.WriteAudit(ctx, audit(meta, "care_observation", id, "record", "success", nil))
	})
	return id, err
}

func (s *Service) ReviewObservation(ctx context.Context, meta RequestMeta, observationID, taskID string, accepted bool, observationVersion, taskVersion int64) error {
	return s.repo.InTx(ctx, func(tx repository.Repository) error {
		observation, ok := tx.(interface {
			ObservationTaskID(context.Context, string) (string, error)
		})
		if !ok {
			return fmt.Errorf("observation query repository unavailable")
		}
		actualCareTaskID, err := observation.ObservationTaskID(ctx, observationID)
		if err != nil {
			return err
		}
		if actualCareTaskID != taskID {
			return fmt.Errorf("observation and task do not match: %w", domain.ErrConflict)
		}
		if err := tx.ReviewObservationRecord(ctx, observationID, accepted, observationVersion, s.now()); err != nil {
			return err
		}
		next := domain.CareTaskVerified
		if !accepted {
			next = domain.CareTaskRejected
		}
		if err := tx.MoveCareTask(ctx, taskID, next, taskVersion, s.now()); err != nil {
			return err
		}
		if !accepted {
			interventionID, err := tx.CreateIntervention(ctx, repository.InterventionInput{CareTaskID: taskID, Kind: "reassess", Reason: "risk score exceeded the alert threshold", DueAt: s.now().Add(72 * time.Hour)})
			if err != nil {
				return err
			}
			if err := tx.WriteAudit(ctx, audit(meta, "intervention", interventionID, "open", "success", nil)); err != nil {
				return err
			}
		}
		return tx.WriteAudit(ctx, audit(meta, "care_observation", observationID, "review", "success", nil))
	})
}

func (s *Service) ArchiveCareTask(ctx context.Context, meta RequestMeta, taskID string, version int64) error {
	return s.moveCareTask(ctx, meta, taskID, version, domain.CareTaskArchived, "archive")
}

func (s *Service) ListCareTasks(ctx context.Context, offset, limit int, planID string, status domain.CareTaskStatus) (repository.Page, error) {
	if offset < 0 {
		offset = 0
	}
	if limit <= 0 || limit > 100 {
		limit = 50
	}
	return s.repo.ListCareTasks(ctx, offset, limit, planID, status)
}

func (s *Service) DueInterventions(ctx context.Context, before time.Time, limit int) ([]repository.InterventionInput, error) {
	return s.repo.DueInterventions(ctx, before, limit)
}

func (s *Service) moveCareTask(ctx context.Context, meta RequestMeta, id string, version int64, next domain.CareTaskStatus, action string) error {
	return s.repo.InTx(ctx, func(tx repository.Repository) error {
		task, err := tx.GetCareTask(ctx, id)
		if err != nil {
			return err
		}
		if next == domain.CareTaskCompleted {
			plan, err := tx.GetPlan(ctx, task.PlanID)
			if err != nil {
				return err
			}
			if !plan.CanExecuteAt(s.now()) {
				return fmt.Errorf("plan is not active for task execution: %w", domain.ErrInvalidTransition)
			}
		}
		updated, err := task.Move(next, s.now())
		if err != nil {
			return err
		}
		if err := tx.MoveCareTask(ctx, id, updated.Status, version, s.now()); err != nil {
			return err
		}
		return tx.WriteAudit(ctx, audit(meta, "care_task", id, action, "success", nil))
	})
}

func audit(meta RequestMeta, objectType, objectID, action, outcome string, detail []byte) repository.AuditInput {
	return repository.AuditInput{RequestID: meta.RequestID, StaffMemberID: meta.StaffMemberID, ObjectType: objectType, ObjectID: objectID, Action: action, Outcome: outcome, Detail: detail}
}
