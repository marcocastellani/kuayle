package service

import (
	"context"

	"github.com/google/uuid"
	"github.com/kuayle/kuayle-backend/internal/domain"
)

func (s *CommercialService) GetWorkOrderActuals(ctx context.Context, ws, id uuid.UUID, from, to string) (domain.WorkOrderActuals, error) {
	if (from != "" && !commercialDate(from)) || (to != "" && !commercialDate(to)) || (from != "" && to != "" && from > to) {
		return domain.WorkOrderActuals{}, ErrInvalidCommercial
	}
	return s.CommercialStore.GetWorkOrderActuals(ctx, ws, id, from, to)
}
