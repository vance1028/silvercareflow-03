package service

import (
	"context"
	"fmt"

	"eldercare-coordination/internal/domain"
	"eldercare-coordination/internal/repository"
)

func (s *Service) StartCareRound(ctx context.Context, meta RequestMeta, id string, version int64) error {
	return s.changeCareRound(ctx, meta, id, version, domain.CareRoundRunning, "start")
}

func (s *Service) CompleteCareRound(ctx context.Context, meta RequestMeta, id string, version int64) error {
	return s.changeCareRound(ctx, meta, id, version, domain.CareRoundCompleted, "complete")
}

func (s *Service) CancelCareRound(ctx context.Context, meta RequestMeta, id string, version int64) error {
	return s.changeCareRound(ctx, meta, id, version, domain.CareRoundCancelled, "cancel")
}

func (s *Service) changeCareRound(ctx context.Context, meta RequestMeta, id string, version int64, next domain.CareRoundStatus, action string) error {
	return s.repo.InTx(ctx, func(tx repository.Repository) error {
		repo, ok := tx.(interface {
			StartCareRound(context.Context, string, int64) error
			CompleteCareRound(context.Context, string, int64) error
			CancelCareRound(context.Context, string, int64) error
		})
		if !ok {
			return fmt.Errorf("careRound repository unavailable")
		}
		var err error
		switch next {
		case domain.CareRoundRunning:
			err = repo.StartCareRound(ctx, id, version)
		case domain.CareRoundCompleted:
			err = repo.CompleteCareRound(ctx, id, version)
		case domain.CareRoundCancelled:
			err = repo.CancelCareRound(ctx, id, version)
		}
		if err != nil {
			return err
		}
		return tx.WriteAudit(ctx, audit(meta, "care_round", id, action, "success", nil))
	})
}
