package service

import (
	"context"

	"github.com/google/uuid"
	"github.com/kuayle/kuayle-backend/internal/domain"
)

type CommercialProgressStore interface {
	CardProgress(context.Context, uuid.UUID, uuid.UUID, bool, *int64) (domain.CardProgress, error)
}

func (s *CommercialService) EstimateCard(ctx context.Context, workspace, card uuid.UUID, minutes *int64) (domain.CardProgress, error) {
	if !validCommercialMinutes(minutes) {
		return domain.CardProgress{}, ErrInvalidCommercial
	}
	return s.CardProgress(ctx, workspace, card, true, minutes)
}
