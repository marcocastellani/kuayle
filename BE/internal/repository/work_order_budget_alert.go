package repository

import (
	"context"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"
	"github.com/kuayle/kuayle-backend/internal/domain"
	"github.com/lib/pq"
)

func visibleOrderConsumption(ctx context.Context, tx *sqlx.Tx, workspace, order uuid.UUID) (int64, pq.StringArray, error) {
	var totals struct {
		Minutes int64          `db:"minutes"`
		Teams   pq.StringArray `db:"teams"`
	}
	err := tx.GetContext(ctx, &totals, `
		WITH ledger AS (
			SELECT t.minutes,t.team_id,i.team_id AS current_team
			FROM commercial_time_entries t LEFT JOIN issue_records i ON (i.workspace_id,i.id)=(t.workspace_id,t.issue_id)
			WHERE t.workspace_id=$1 AND t.work_order_id=$2 AND `+commercialTimeVisible(ctx, "t", "i")+`
		)
		SELECT COALESCE((SELECT SUM(minutes) FROM ledger),0)::bigint AS minutes,
			ARRAY(SELECT team_id FROM ledger UNION SELECT current_team FROM ledger WHERE current_team IS NOT NULL
				UNION SELECT p.team_id FROM commercial_work_orders o JOIN projects p ON (p.workspace_id,p.id)=(o.workspace_id,o.project_id)
				WHERE o.workspace_id=$1 AND o.id=$2 AND p.team_id IS NOT NULL)::text[] AS teams`, workspace, order)
	return totals.Minutes, totals.Teams, err
}

func updateTimeBudgetAlert(ctx context.Context, tx *sqlx.Tx, workspace, project, issue, team uuid.UUID, entry *domain.CardTimeEntry, inserted bool) error {
	var terms struct {
		Budget *int64 `db:"budget_minutes"`
		Code   string `db:"code"`
	}
	if err := tx.GetContext(ctx, &terms, `SELECT budget_minutes,code FROM commercial_work_orders
		WHERE workspace_id=$1 AND id=$2`, workspace, entry.WorkOrderID); err != nil {
		return err
	}
	if terms.Budget == nil {
		return nil
	}
	consumed, _, err := visibleOrderConsumption(ctx, tx, workspace, entry.WorkOrderID)
	if err != nil {
		return err
	}
	entry.BudgetExceeded = consumed > *terms.Budget
	if !inserted {
		return nil
	}
	var managers []uuid.UUID
	if err := tx.SelectContext(ctx, &managers, `SELECT user_id FROM management_profiles
		WHERE workspace_id=$1 AND project_id=$2 AND profile='pm' ORDER BY user_id`, workspace, project); err != nil {
		return err
	}
	for _, manager := range managers {
		managerCtx := domain.WithAccess(ctx, domain.Access{UserID: manager, WorkspaceID: workspace})
		allowed, err := managementAllows(managerCtx, tx, workspace, project, "budget:read")
		if err != nil {
			return err
		}
		var cardVisible bool
		if err := tx.GetContext(managerCtx, &cardVisible, `SELECT `+commercialIssueTeamReadable(managerCtx, "$1::uuid", "$2::uuid"), workspace, team); err != nil {
			return err
		}
		if !allowed || !cardVisible {
			continue
		}
		minutes, teams, err := visibleOrderConsumption(managerCtx, tx, workspace, entry.WorkOrderID)
		if err != nil {
			return err
		}
		if minutes <= *terms.Budget || minutes-int64(entry.Minutes) > *terms.Budget {
			continue
		}
		if _, err := tx.ExecContext(managerCtx, `
			INSERT INTO notifications(id,user_id,workspace_id,issue_id,type,title,source_team_ids)
			SELECT $1,n.user_id,n.workspace_id,n.issue_id,n.type,$7,n.source_team_ids
			FROM (SELECT $2::uuid AS user_id,$3::uuid AS workspace_id,$4::uuid AS issue_id,
				$5::text AS type,$6::uuid[] AS source_team_ids) n
			WHERE `+notificationVisible(managerCtx, "n"), uuid.New(), manager, workspace, issue,
			"work_order_budget_exceeded", teams, "Work order "+terms.Code+" exceeded its hour budget."); err != nil {
			return err
		}
	}
	return nil
}
