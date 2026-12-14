package repository

import (
	"context"
	"fmt"
	"strconv"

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

// forecastWatch notices a planning change that makes a work order's forecast
// exceed its budget. Each project manager is measured with their own access,
// before and after the change, and notified only when their forecast crosses
// from available hours to an overrun: a plan that stays over is not repeated.
type forecastWatch struct {
	workspace, project, order, issue uuid.UUID
	code                             string
	budget                           int64
	before                           map[uuid.UUID]int64
}

func projectManagersWithBudgetAccess(ctx context.Context, tx *sqlx.Tx, workspace, project, issue uuid.UUID) ([]uuid.UUID, error) {
	var candidates []uuid.UUID
	if err := tx.SelectContext(ctx, &candidates, `SELECT user_id FROM management_profiles
		WHERE workspace_id=$1 AND project_id=$2 AND profile='pm' ORDER BY user_id`, workspace, project); err != nil {
		return nil, err
	}
	managers := candidates[:0]
	for _, manager := range candidates {
		managerCtx := domain.WithAccess(ctx, domain.Access{UserID: manager, WorkspaceID: workspace})
		allowed, err := managementAllows(managerCtx, tx, workspace, project, "budget:read")
		if err != nil {
			return nil, err
		}
		var cardVisible bool
		if err := tx.GetContext(managerCtx, &cardVisible, `SELECT `+commercialIssueTeamReadable(managerCtx, "i.workspace_id", "i.team_id")+`
			FROM issue_records i WHERE i.workspace_id=$1 AND i.id=$2`, workspace, issue); err != nil {
			return nil, err
		}
		if allowed && cardVisible {
			managers = append(managers, manager)
		}
	}
	return managers, nil
}

func managerForecast(ctx context.Context, tx *sqlx.Tx, workspace, manager, order uuid.UUID, budget int64) (domain.WorkOrder, error) {
	managerCtx := domain.WithAccess(ctx, domain.Access{UserID: manager, WorkspaceID: workspace})
	rows := []domain.WorkOrder{{ID: order, BudgetMinutes: &budget}}
	err := populateWorkOrderProgress(managerCtx, tx, workspace, rows)
	return rows[0], err
}

// watchForecast must run inside the change's transaction, before the change.
// It returns nil for a work order without a budget.
func watchForecast(ctx context.Context, tx *sqlx.Tx, workspace, project, order, issue uuid.UUID) (*forecastWatch, error) {
	var terms struct {
		Budget *int64 `db:"budget_minutes"`
		Code   string `db:"code"`
	}
	if err := tx.GetContext(ctx, &terms, `SELECT budget_minutes,code FROM commercial_work_orders
		WHERE workspace_id=$1 AND project_id=$2 AND id=$3`, workspace, project, order); err != nil {
		return nil, err
	}
	if terms.Budget == nil {
		return nil, nil
	}
	managers, err := projectManagersWithBudgetAccess(ctx, tx, workspace, project, issue)
	if err != nil {
		return nil, err
	}
	watch := &forecastWatch{workspace: workspace, project: project, order: order, issue: issue,
		code: terms.Code, budget: *terms.Budget, before: make(map[uuid.UUID]int64, len(managers))}
	for _, manager := range managers {
		forecast, err := managerForecast(ctx, tx, workspace, manager, order, watch.budget)
		if err != nil {
			return nil, err
		}
		watch.before[manager] = *forecast.AvailableMinutes
	}
	return watch, nil
}

func formatAlertHours(minutes int64) string {
	return strconv.FormatFloat(float64(minutes)/60, 'f', -1, 64) + " h"
}

func (w *forecastWatch) notify(ctx context.Context, tx *sqlx.Tx) error {
	if w == nil {
		return nil
	}
	for manager, before := range w.before {
		forecast, err := managerForecast(ctx, tx, w.workspace, manager, w.order, w.budget)
		if err != nil {
			return err
		}
		after := *forecast.AvailableMinutes
		if before < 0 || after >= 0 {
			continue
		}
		managerCtx := domain.WithAccess(ctx, domain.Access{UserID: manager, WorkspaceID: w.workspace})
		_, teams, err := visibleOrderConsumption(managerCtx, tx, w.workspace, w.order)
		if err != nil {
			return err
		}
		consumed := int64(0)
		if w.budget > 0 {
			consumed = *forecast.ConsumedMinutes * 100 / w.budget
		}
		title := fmt.Sprintf("Work order %s is forecast to exceed its hour budget by %s; %d%% consumed so far.",
			w.code, formatAlertHours(-after), consumed)
		if _, err := tx.ExecContext(managerCtx, `
			INSERT INTO notifications(id,user_id,workspace_id,issue_id,type,title,source_team_ids)
			SELECT $1,n.user_id,n.workspace_id,n.issue_id,n.type,$7,n.source_team_ids
			FROM (SELECT $2::uuid AS user_id,$3::uuid AS workspace_id,$4::uuid AS issue_id,
				$5::text AS type,$6::uuid[] AS source_team_ids) n
			WHERE `+notificationVisible(managerCtx, "n"), uuid.New(), manager, w.workspace, w.issue,
			"work_order_forecast_overrun", teams, title); err != nil {
			return err
		}
	}
	return nil
}
