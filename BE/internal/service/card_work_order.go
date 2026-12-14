package service

import (
	"context"

	"github.com/google/uuid"
	"github.com/kuayle/kuayle-backend/internal/domain"
)

type cardWorkOrderStore interface {
	WorkOrderForCard(context.Context, uuid.UUID, uuid.UUID, *uuid.UUID) (domain.CardWorkOrder, error)
}

func (s *IssueService) CardWorkOrder(ctx context.Context, ws, cardID uuid.UUID, destination *uuid.UUID) (domain.CardWorkOrder, error) {
	store, ok := s.issueRepo.(cardWorkOrderStore)
	if !ok {
		return domain.CardWorkOrder{}, ErrInvalidCommercial
	}
	return store.WorkOrderForCard(ctx, ws, cardID, destination)
}
