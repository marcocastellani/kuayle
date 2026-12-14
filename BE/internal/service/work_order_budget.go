package service

import (
	"context"
	"strings"

	"github.com/google/uuid"
	"github.com/kuayle/kuayle-backend/internal/domain"
)

type CommercialBudgetStore interface {
	WorkOrderBudget(context.Context, uuid.UUID, uuid.UUID, *domain.WorkOrderBudgetRevision) (domain.WorkOrderBudget, error)
	ProjectBudget(context.Context, uuid.UUID, uuid.UUID, bool, *int64) (domain.ProjectBudget, error)
}

func (s *CommercialService) ReviseWorkOrderBudget(ctx context.Context, workspace, order uuid.UUID, minutes *int64, reason string) (domain.WorkOrderBudget, error) {
	reason = strings.TrimSpace(reason)
	if !validCommercialMinutes(minutes) || reason == "" || len(reason) > 4000 {
		return domain.WorkOrderBudget{}, ErrInvalidCommercial
	}
	return s.WorkOrderBudget(ctx, workspace, order, &domain.WorkOrderBudgetRevision{BudgetMinutes: minutes, Reason: reason})
}

func (s *CommercialService) SetProjectBudget(ctx context.Context, workspace, project uuid.UUID, minutes *int64) (domain.ProjectBudget, error) {
	if !validCommercialMinutes(minutes) {
		return domain.ProjectBudget{}, ErrInvalidCommercial
	}
	return s.ProjectBudget(ctx, workspace, project, true, minutes)
}

func validCommercialMinutes(minutes *int64) bool {
	return minutes == nil || *minutes >= 0 && *minutes <= commercialLimit
}
