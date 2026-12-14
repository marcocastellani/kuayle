package service

import (
	"context"
	"strings"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/kuayle/kuayle-backend/internal/domain"
)

type CommercialTransferStore interface {
	TransferCardsToWorkOrder(context.Context, uuid.UUID, uuid.UUID, domain.WorkOrderTransferInput) (domain.WorkOrderTransferPlan, error)
	CardWorkOrderTransfers(context.Context, uuid.UUID, uuid.UUID) ([]domain.WorkOrderTransferRecord, error)
}

// TransferCardsToWorkOrder requires an explicit mode even for cards without a
// work order, so that a caller always states what happens to booked hours.
func (s *CommercialService) TransferCardsToWorkOrder(ctx context.Context, workspace, project uuid.UUID, input domain.WorkOrderTransferInput) (domain.WorkOrderTransferPlan, error) {
	input.Reason = strings.TrimSpace(input.Reason)
	if project == uuid.Nil || input.DestinationID == uuid.Nil || !input.Mode.Valid() ||
		len(input.CardIDs) == 0 || len(input.CardIDs) > domain.MaxWorkOrderTransferCards ||
		utf8.RuneCountInString(input.Reason) > 2000 || strings.IndexByte(input.Reason, 0) >= 0 {
		return domain.WorkOrderTransferPlan{}, ErrInvalidCommercial
	}
	seen := make(map[uuid.UUID]struct{}, len(input.CardIDs))
	for _, card := range input.CardIDs {
		if _, duplicate := seen[card]; duplicate || card == uuid.Nil {
			return domain.WorkOrderTransferPlan{}, ErrInvalidCommercial
		}
		seen[card] = struct{}{}
	}
	return s.CommercialStore.TransferCardsToWorkOrder(ctx, workspace, project, input)
}
