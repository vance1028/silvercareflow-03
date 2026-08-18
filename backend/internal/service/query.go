package service

import (
	"context"

	"eldercare-coordination/internal/domain"
	"eldercare-coordination/internal/pagination"
)

func (s *Service) SearchCareTasks(ctx context.Context, query pagination.Query, planID string, status domain.CareTaskStatus) (pagination.Page[domain.CareTask], error) {
	query = pagination.Normalize(query.Offset, query.Limit)
	page, err := s.repo.ListCareTasks(ctx, query.Offset, query.Limit, planID, status)
	if err != nil {
		return pagination.Page[domain.CareTask]{}, err
	}
	return pagination.From(page.Items, page.Total, query), nil
}
