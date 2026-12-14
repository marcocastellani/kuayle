package repository

import (
	"context"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"
	"github.com/kuayle/kuayle-backend/internal/domain"
)

func (r *ClientRepository) WorkOrderBudget(ctx context.Context, workspace, order uuid.UUID, revision *domain.WorkOrderBudgetRevision) (domain.WorkOrderBudget, error) {
	budget := domain.WorkOrderBudget{Revisions: []domain.WorkOrderBudgetRevision{}}
	project, err := workOrderProject(ctx, r.db, workspace, order)
	if err != nil {
		return budget, err
	}
	permission := "budget:read"
	if revision != nil {
		permission = "budget:write"
	}
	err = r.commercialTx(ctx, workspace, project, permission, func(tx *sqlx.Tx) error {
		query := `SELECT budget_minutes FROM commercial_work_orders WHERE workspace_id=$1 AND id=$2 AND project_id=$3`
		if revision != nil {
			query += " FOR UPDATE"
		}
		if err := tx.GetContext(ctx, &budget.BudgetMinutes, query, workspace, order, project); err != nil {
			return err
		}
		if revision != nil && !sameBudget(budget.BudgetMinutes, revision.BudgetMinutes) {
			actor, _ := domain.AccessFromContext(ctx)
			if _, err := tx.ExecContext(ctx, `INSERT INTO commercial_work_order_budget_revisions
				(workspace_id, project_id, work_order_id, previous_minutes, budget_minutes, reason, actor_id)
				VALUES ($1,$2,$3,$4,$5,$6,$7)`, workspace, project, order, budget.BudgetMinutes, revision.BudgetMinutes, revision.Reason, actor.UserID); err != nil {
				return err
			}
			if _, err := tx.ExecContext(ctx, `UPDATE commercial_work_orders SET budget_minutes=$3 WHERE workspace_id=$1 AND id=$2`, workspace, order, revision.BudgetMinutes); err != nil {
				return err
			}
			budget.BudgetMinutes = revision.BudgetMinutes
		}
		if err := tx.SelectContext(ctx, &budget.Revisions, `SELECT b.previous_minutes,b.budget_minutes,b.reason,b.actor_id,
			coalesce(u.name,'') AS actor_name,b.recorded_at
			FROM commercial_work_order_budget_revisions b LEFT JOIN users u ON u.id=b.actor_id
			WHERE b.workspace_id=$1 AND b.work_order_id=$2 ORDER BY b.id`, workspace, order); err != nil {
			return err
		}
		budget.OriginalMinutes = budget.BudgetMinutes
		if len(budget.Revisions) > 0 {
			first := budget.Revisions[0]
			budget.OriginalMinutes = first.PreviousMinutes
			if budget.OriginalMinutes == nil {
				budget.OriginalMinutes = first.BudgetMinutes
			}
		}
		var err error
		budget.CanEdit, err = managementAllows(ctx, tx, workspace, project, "budget:write")
		return err
	})
	return budget, err
}

func (r *ClientRepository) ProjectBudget(ctx context.Context, workspace, project uuid.UUID, update bool, minutes *int64) (domain.ProjectBudget, error) {
	var budget domain.ProjectBudget
	permission := "budget:read"
	if update {
		permission = "budget:write"
	}
	err := r.commercialTx(ctx, workspace, project, permission, func(tx *sqlx.Tx) error {
		if update {
			if _, err := tx.ExecContext(ctx, `UPDATE projects SET operating_budget_minutes=$3 WHERE workspace_id=$1 AND id=$2`, workspace, project, minutes); err != nil {
				return err
			}
		}
		if err := tx.GetContext(ctx, &budget, `SELECT p.operating_budget_minutes AS operating_minutes,
			COALESCE((SELECT SUM(budget_minutes) FROM commercial_work_orders w WHERE w.workspace_id=p.workspace_id AND w.project_id=p.id),0)::bigint AS commercial_minutes
			FROM projects p WHERE p.workspace_id=$1 AND p.id=$2`, workspace, project); err != nil {
			return err
		}
		if budget.OperatingMinutes != nil {
			uncovered := *budget.OperatingMinutes - budget.CommercialMinutes
			budget.UncoveredMinutes = &uncovered
		}
		var err error
		budget.CanEdit, err = managementAllows(ctx, tx, workspace, project, "budget:write")
		return err
	})
	return budget, err
}

func sameBudget(left, right *int64) bool {
	if left == nil || right == nil {
		return left == right
	}
	return *left == *right
}
