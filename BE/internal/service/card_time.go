package service

import (
	"context"
	"strings"

	"github.com/google/uuid"
	"github.com/kuayle/kuayle-backend/internal/domain"
)

type CommercialTimeStore interface {
	ListCardTime(context.Context, uuid.UUID, uuid.UUID) ([]domain.CardTimeEntry, error)
	AddCardTime(context.Context, uuid.UUID, uuid.UUID, domain.CardTimeInput) (domain.CardTimeEntry, error)
}

func (s *CommercialService) AddCardTime(ctx context.Context, workspace, card uuid.UUID, input domain.CardTimeInput) (domain.CardTimeEntry, error) {
	input.Note = strings.TrimSpace(input.Note)
	if input.RequestID == uuid.Nil || !commercialDate(input.WorkedOn) || input.Minutes < 1 || input.Minutes > 1440 ||
		len(input.Note) > 4000 || strings.IndexByte(input.Note, 0) >= 0 {
		return domain.CardTimeEntry{}, ErrInvalidCommercial
	}
	return s.CommercialStore.AddCardTime(ctx, workspace, card, input)
}
