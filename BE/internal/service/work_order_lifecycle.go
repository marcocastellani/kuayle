package service

import (
	"context"

	"github.com/google/uuid"
	"github.com/kuayle/kuayle-backend/internal/domain"
)

func (s *CommercialService) SetWorkOrderStatus(ctx context.Context, ws, id uuid.UUID, status domain.WorkOrderStatus) (domain.WorkOrder, error) {
	if !status.Valid() {
		return domain.WorkOrder{}, ErrInvalidCommercial
	}
	return s.CommercialStore.SetWorkOrderStatus(ctx, ws, id, status)
}
