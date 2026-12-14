package service

import (
	"context"
	"slices"

	"github.com/google/uuid"
	"github.com/kuayle/kuayle-backend/internal/domain"
)

const maxCardWorkOrderIndicators = 200

func (s *IssueService) CardWorkOrderIndicators(ctx context.Context, ws uuid.UUID, ids []uuid.UUID) ([]domain.CardWorkOrderIndicator, error) {
	if len(ids) == 0 || len(ids) > maxCardWorkOrderIndicators || slices.Contains(ids, uuid.Nil) {
		return nil, ErrInvalidCommercial
	}
	store, ok := s.issueRepo.(interface {
		CardWorkOrderIndicators(context.Context, uuid.UUID, []uuid.UUID) ([]domain.CardWorkOrderIndicator, error)
	})
	if !ok {
		return nil, ErrInvalidCommercial
	}
	return store.CardWorkOrderIndicators(ctx, ws, ids)
}
