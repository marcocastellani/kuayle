package service

import (
	"context"

	"github.com/google/uuid"
	"github.com/kuayle/kuayle-backend/internal/domain"
	"github.com/kuayle/kuayle-backend/internal/dto"
)

func (s *CommercialService) UpdateWorkOrderEconomics(ctx context.Context, ws, id uuid.UUID, input dto.WorkOrderEconomicsRequest) (domain.WorkOrderEconomics, error) {
	if !input.CostCents.Set && input.BillingStatus == nil {
		return domain.WorkOrderEconomics{}, ErrInvalidCommercial
	}
	if input.CostCents.Value != nil && (*input.CostCents.Value < 0 || *input.CostCents.Value > commercialLimit) {
		return domain.WorkOrderEconomics{}, ErrInvalidCommercial
	}
	if input.BillingStatus != nil {
		switch *input.BillingStatus {
		case domain.WorkOrderUnbilled, domain.WorkOrderPartiallyBilled, domain.WorkOrderBilled:
		default:
			return domain.WorkOrderEconomics{}, ErrInvalidCommercial
		}
	}
	if input.BilledMinutes != nil && (input.BillingStatus == nil || *input.BillingStatus != domain.WorkOrderPartiallyBilled ||
		*input.BilledMinutes < 0 || *input.BilledMinutes > commercialLimit) {
		return domain.WorkOrderEconomics{}, ErrInvalidCommercial
	}
	return s.CommercialStore.UpdateWorkOrderEconomics(ctx, ws, id, domain.WorkOrderEconomicsUpdate{
		CostCents: input.CostCents.Value, ChangeCost: input.CostCents.Set, Billing: input.BillingStatus, BilledMinutes: input.BilledMinutes,
	})
}
