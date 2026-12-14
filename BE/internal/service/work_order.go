package service

import (
	"context"
	"strings"

	"github.com/google/uuid"
	"github.com/kuayle/kuayle-backend/internal/domain"
	"github.com/kuayle/kuayle-backend/internal/dto"
)

func validateWorkOrder(order *domain.WorkOrder, creating bool) error {
	order.Code = strings.TrimSpace(order.Code)
	order.Description = strings.TrimSpace(order.Description)
	if order.ProjectID == uuid.Nil || (order.ClientID == nil || *order.ClientID == uuid.Nil) || (order.OfferID != nil && *order.OfferID == uuid.Nil) ||
		len(order.Description) == 0 || len(order.Description) > 4000 || len(order.Code) > 100 ||
		(!creating && order.Code == "") || strings.IndexByte(order.Code, 0) >= 0 || strings.IndexByte(order.Description, 0) >= 0 ||
		(order.Model != "fixed" && order.Model != "hourly") || order.AmountCents == nil ||
		*order.AmountCents <= 0 || *order.AmountCents > commercialLimit ||
		!validCommercialMinutes(order.BudgetMinutes) ||
		(order.StartsOn != nil && !commercialDate(*order.StartsOn)) || (order.DueOn != nil && !commercialDate(*order.DueOn)) ||
		(order.StartsOn != nil && order.DueOn != nil && *order.StartsOn > *order.DueOn) {
		return ErrInvalidCommercial
	}
	return nil
}

func (s *CommercialService) CreateWorkOrder(ctx context.Context, ws uuid.UUID, input dto.WorkOrderCreateRequest) (domain.WorkOrder, error) {
	order := domain.WorkOrder{
		ID: uuid.New(), ProjectID: input.ProjectID, ClientID: &input.ClientID,
		OfferID: input.OfferID, Code: input.Code, Description: input.Description,
		StartsOn: input.StartsOn, DueOn: input.DueOn, Model: input.Model,
		AmountCents: input.AmountCents, BudgetMinutes: input.BudgetMinutes,
		Status: domain.WorkOrderDraft,
	}
	if err := validateWorkOrder(&order, true); err != nil {
		return domain.WorkOrder{}, err
	}
	return s.CommercialStore.CreateWorkOrder(ctx, ws, order)
}

func (s *CommercialService) UpdateWorkOrder(ctx context.Context, ws, id uuid.UUID, input dto.WorkOrderUpdateRequest) (domain.WorkOrder, error) {
	return s.CommercialStore.UpdateWorkOrder(ctx, ws, id, func(order *domain.WorkOrder) error {
		if input.ProjectID != nil && *input.ProjectID != order.ProjectID {
			return ErrInvalidCommercial
		}
		if input.ClientID != nil {
			order.ClientID = input.ClientID
		}
		if input.OfferID.Set {
			order.OfferID = input.OfferID.Value
		}
		if input.Code != nil {
			order.Code = *input.Code
		}
		if input.Description != nil {
			order.Description = *input.Description
		}
		if input.StartsOn.Set {
			order.StartsOn = input.StartsOn.Value
		}
		if input.DueOn.Set {
			order.DueOn = input.DueOn.Value
		}
		if input.Model != nil {
			order.Model = *input.Model
		}
		if input.AmountCents != nil {
			order.AmountCents = input.AmountCents
		}
		if input.BudgetMinutes.Set {
			return ErrInvalidCommercial
		}
		return validateWorkOrder(order, false)
	})
}
