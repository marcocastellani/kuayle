package repository

import (
	"context"
	"database/sql"
	"errors"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"
	"github.com/kuayle/kuayle-backend/internal/domain"
	"github.com/lib/pq"
)

func populateWorkOrderProgress(ctx context.Context, tx *sqlx.Tx, workspace uuid.UUID, orders []domain.WorkOrder) error {
	if len(orders) == 0 {
		return nil
	}
	ids := make([]uuid.UUID, len(orders))
	for index, order := range orders {
		ids[index] = order.ID
	}
	actor, _ := domain.AccessFromContext(ctx)
	readCtx := cardTimeReadContext(ctx, actor)
	var totals []struct {
		ID       uuid.UUID `db:"id"`
		Consumed int64     `db:"consumed"`
		Planned  int64     `db:"planned"`
	}
	query := `
		WITH cards AS (
			SELECT i.id,i.work_order_id,ce.estimate_minutes
			FROM issues i
			JOIN commercial_card_estimates ce ON ce.issue_id=i.id
			JOIN team_statuses s ON s.id=i.status_id AND s.team_id=i.team_id
			WHERE i.workspace_id=$1 AND i.work_order_id=ANY($2::uuid[])
				AND s.category NOT IN ('completed','cancelled') AND ` + teamVisible(readCtx, "i.team_id") + `
		), ledger AS (
			SELECT t.issue_id,t.work_order_id,t.minutes
			FROM commercial_time_entries t
			LEFT JOIN issue_records i ON (i.workspace_id,i.id)=(t.workspace_id,t.issue_id)
			WHERE t.workspace_id=$1 AND (t.work_order_id=ANY($2::uuid[]) OR t.issue_id IN (SELECT id FROM cards))
				AND ` + commercialTimeVisible(ctx, "t", "i") + `
		), actual AS (
			SELECT work_order_id,SUM(minutes)::bigint AS minutes FROM ledger GROUP BY work_order_id
		), card_actual AS (
			SELECT issue_id,SUM(minutes)::bigint AS minutes FROM ledger GROUP BY issue_id
		), forecast AS (
			SELECT c.work_order_id,SUM(GREATEST(0,c.estimate_minutes-COALESCE(a.minutes,0)))::bigint AS minutes
			FROM cards c LEFT JOIN card_actual a ON a.issue_id=c.id GROUP BY c.work_order_id
		)
		SELECT id,COALESCE(a.minutes,0) AS consumed,COALESCE(f.minutes,0) AS planned
		FROM unnest($2::uuid[]) selected(id)
		LEFT JOIN actual a ON a.work_order_id=id LEFT JOIN forecast f ON f.work_order_id=id`
	if err := tx.SelectContext(ctx, &totals, query, workspace, pq.Array(ids)); err != nil {
		return err
	}
	indexes := make(map[uuid.UUID]int, len(orders))
	for index, order := range orders {
		indexes[order.ID] = index
	}
	for _, total := range totals {
		order := &orders[indexes[total.ID]]
		order.ConsumedMinutes = &total.Consumed
		order.PlannedMinutes = &total.Planned
		order.BudgetStatus = domain.BudgetConsumptionStatus(total.Consumed, order.BudgetMinutes)
		// Rows read without rate access carry no amount, so no value either.
		order.ValueCents = workOrderRevenue(*order, total.Consumed)
		if order.BudgetMinutes != nil {
			available := *order.BudgetMinutes - total.Consumed - total.Planned
			order.AvailableMinutes = &available
			order.ForecastOverrunMinutes = max(0, -available)
		}
	}
	return nil
}

func (r *ClientRepository) CardProgress(ctx context.Context, workspace, card uuid.UUID, update bool, minutes *int64) (domain.CardProgress, error) {
	var progress domain.CardProgress
	actor, err := cardTimeActor(ctx, workspace)
	if err != nil {
		return progress, err
	}
	cardCtx := cardTimeReadContext(ctx, actor)
	project, err := r.cardTimeProject(cardCtx, workspace, card)
	if err != nil {
		return progress, err
	}
	if project == nil {
		return progress, sql.ErrNoRows
	}
	permission := "budget:read"
	if update {
		permission = "budget:write"
	}
	err = r.commercialTx(ctx, workspace, *project, permission, func(tx *sqlx.Tx) error {
		order, _, err := lockCardTimeScope(cardCtx, tx, workspace, card, *project, update)
		if err != nil {
			return err
		}
		var watch *forecastWatch
		if update && order != nil {
			if watch, err = watchForecast(ctx, tx, workspace, *project, *order, card); err != nil {
				return err
			}
		}
		if update {
			if minutes == nil {
				_, err = tx.ExecContext(ctx, `DELETE FROM commercial_card_estimates WHERE issue_id=$1`, card)
			} else {
				_, err = tx.ExecContext(ctx, `INSERT INTO commercial_card_estimates(issue_id,estimate_minutes)
					VALUES ($1,$2) ON CONFLICT (issue_id) DO UPDATE SET estimate_minutes=EXCLUDED.estimate_minutes`, card, minutes)
			}
			if err != nil {
				return err
			}
			if err = watch.notify(ctx, tx); err != nil {
				return err
			}
		}
		err = tx.GetContext(ctx, &progress.EstimateMinutes, `SELECT estimate_minutes FROM commercial_card_estimates WHERE issue_id=$1`, card)
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			return err
		}
		err = tx.GetContext(ctx, &progress.ConsumedMinutes, `SELECT COALESCE(SUM(t.minutes),0)::bigint
			FROM commercial_time_entries t LEFT JOIN issue_records i ON (i.workspace_id,i.id)=(t.workspace_id,t.issue_id)
			WHERE t.workspace_id=$1 AND t.issue_id=$2 AND `+commercialTimeVisible(ctx, "t", "i"), workspace, card)
		if err != nil {
			return err
		}
		progress.BudgetStatus = domain.BudgetConsumptionStatus(progress.ConsumedMinutes, progress.EstimateMinutes)
		progress.CanPlan, err = managementAllows(ctx, tx, workspace, *project, "budget:write")
		if err != nil || order == nil {
			return err
		}
		err = tx.GetContext(ctx, &progress.OrderBudgetMinutes, `SELECT budget_minutes FROM commercial_work_orders
			WHERE workspace_id=$1 AND project_id=$2 AND id=$3`, workspace, *project, *order)
		if err != nil {
			return err
		}
		rows := []domain.WorkOrder{{ID: *order, BudgetMinutes: progress.OrderBudgetMinutes}}
		if err := populateWorkOrderProgress(ctx, tx, workspace, rows); err != nil {
			return err
		}
		progress.OrderConsumedMinutes = rows[0].ConsumedMinutes
		progress.OrderBudgetStatus = rows[0].BudgetStatus
		return nil
	})
	return progress, err
}
