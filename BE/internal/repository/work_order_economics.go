package repository

import (
	"context"
	"errors"
	"math"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"
	"github.com/kuayle/kuayle-backend/internal/domain"
)

var ErrWorkOrderBillingAmount = errors.New("billing minutes must preserve the amount already billed and match the requested billing status")

type workOrderEconomicsAccess struct {
	rates          bool
	budget         bool
	billing        bool
	costs          bool
	margin         bool
	editCost       bool
	confirmBilling bool
}

func getWorkOrderEconomicsAccess(ctx context.Context, tx *sqlx.Tx, ws, project uuid.UUID) (workOrderEconomicsAccess, error) {
	base, err := getWorkOrderAccess(ctx, tx, ws, project)
	if err != nil {
		return workOrderEconomicsAccess{}, err
	}
	access := workOrderEconomicsAccess{rates: base.rates, budget: base.budget, billing: base.billing, editCost: base.edit}
	for permission, allowed := range map[string]*bool{
		"costs:read": &access.costs, "margin:read": &access.margin, "billing:confirm": &access.confirmBilling,
	} {
		*allowed, err = managementAllows(ctx, tx, ws, project, permission)
		if err != nil {
			return workOrderEconomicsAccess{}, err
		}
	}
	access.editCost = access.editCost && access.costs
	if !base.read || (!access.rates && !access.billing && !access.costs && !access.margin) {
		return workOrderEconomicsAccess{}, ErrRoleGrant
	}
	return access, nil
}

func workOrderRevenue(order domain.WorkOrder, consumedMinutes int64) *int64 {
	if order.AmountCents == nil || *order.AmountCents <= 0 {
		return nil
	}
	switch order.Model {
	case "fixed":
		return order.AmountCents
	case "hourly":
		rate := *order.AmountCents
		hours, remaining := consumedMinutes/60, consumedMinutes%60
		minuteValue := (remaining*rate + 30) / 60
		if hours > (math.MaxInt64-minuteValue)/rate {
			return nil
		}
		revenue := hours*rate + minuteValue
		return &revenue
	default:
		return nil
	}
}

func workOrderEconomics(ctx context.Context, tx *sqlx.Tx, ws uuid.UUID, order domain.WorkOrder, access workOrderEconomicsAccess) (domain.WorkOrderEconomics, error) {
	result := domain.WorkOrderEconomics{
		CanReadCosts: access.costs, CanEditCost: access.editCost,
		CanConfirmBilling: access.confirmBilling && order.Model != "internal",
	}
	if access.budget {
		result.BudgetMinutes = order.BudgetMinutes
	}
	if access.billing {
		result.BillingStatus = order.BillingStatus
	}
	if access.costs {
		if err := tx.GetContext(ctx, &result.CostCents, `SELECT cost_cents FROM commercial_work_orders
			WHERE workspace_id=$1 AND id=$2`, ws, order.ID); err != nil {
			return result, err
		}
	}
	var ledger struct {
		Minutes int64 `db:"minutes"`
		Billed  int64 `db:"billed"`
	}
	showBilling := access.billing && order.Model != "internal"
	if (access.rates && order.Model == "hourly") || showBilling {
		if err := tx.GetContext(ctx, &ledger, `
			SELECT COALESCE(sum(t.minutes)::bigint,0) AS minutes,COALESCE(sum(t.billed_minutes)::bigint,0) AS billed
			FROM commercial_time_entries t
			LEFT JOIN issue_records i ON (i.workspace_id,i.id)=(t.workspace_id,t.issue_id)
			WHERE t.workspace_id=$1 AND t.project_id=$2 AND t.work_order_id=$3 AND `+
			commercialTimeVisible(ctx, "t", "i"), ws, order.ProjectID, order.ID); err != nil {
			return result, err
		}
	}
	if showBilling {
		result.BilledMinutes = &ledger.Billed
	}
	if access.rates {
		result.RevenueCents = workOrderRevenue(order, ledger.Minutes)
	}
	if access.margin && result.RevenueCents != nil && result.CostCents != nil {
		margin := *result.RevenueCents - *result.CostCents
		result.MarginCents = &margin
	}
	return result, nil
}

func (r *ClientRepository) GetWorkOrderEconomics(ctx context.Context, ws, id uuid.UUID) (domain.WorkOrderEconomics, error) {
	var result domain.WorkOrderEconomics
	err := r.workOrderReadTx(ctx, ws, id, func(tx *sqlx.Tx, project uuid.UUID) error {
		access, err := getWorkOrderEconomicsAccess(ctx, tx, ws, project)
		if err != nil {
			return err
		}
		order, err := getWorkOrder(ctx, tx, ws, id)
		if err != nil {
			return err
		}
		result, err = workOrderEconomics(ctx, tx, ws, order, access)
		return err
	})
	return result, err
}

func (r *ClientRepository) UpdateWorkOrderEconomics(ctx context.Context, ws, id uuid.UUID, change domain.WorkOrderEconomicsUpdate) (domain.WorkOrderEconomics, error) {
	var result domain.WorkOrderEconomics
	err := r.workOrderReadTx(ctx, ws, id, func(tx *sqlx.Tx, project uuid.UUID) error {
		access, err := getWorkOrderEconomicsAccess(ctx, tx, ws, project)
		if err != nil {
			return err
		}
		if (change.ChangeCost && !access.editCost) || (change.Billing != nil && !access.confirmBilling) {
			return ErrRoleGrant
		}
		var order domain.WorkOrder
		if err := tx.GetContext(ctx, &order, workOrderSelect+` WHERE o.workspace_id=$1 AND o.id=$2 FOR UPDATE OF o`, ws, id); err != nil {
			return err
		}
		if change.Billing != nil {
			if order.Model == "internal" {
				return ErrWorkOrderBillingAmount
			}
			if err := settleWorkOrderTime(ctx, tx, ws, order, *change.Billing, change.BilledMinutes); err != nil {
				return err
			}
			order.BillingStatus = *change.Billing
		}
		if _, err := tx.ExecContext(ctx, `UPDATE commercial_work_orders
			SET cost_cents=CASE WHEN $3 THEN $4 ELSE cost_cents END,billing_status=COALESCE($5,billing_status)
			WHERE workspace_id=$1 AND id=$2`, ws, id, change.ChangeCost, change.CostCents, change.Billing); err != nil {
			return err
		}
		result, err = workOrderEconomics(ctx, tx, ws, order, access)
		return err
	})
	return result, err
}

// Lock the order before its entries, matching transfers and time recording.
// Allocate new billed minutes chronologically without ever unbilling a row.
func settleWorkOrderTime(ctx context.Context, tx *sqlx.Tx, ws uuid.UUID, order domain.WorkOrder, status string, requested *int64) error {
	var entries []struct {
		ID      uuid.UUID `db:"id"`
		Minutes int64     `db:"minutes"`
		Billed  int64     `db:"billed_minutes"`
		Visible bool      `db:"visible"`
	}
	if err := tx.SelectContext(ctx, &entries, `
		SELECT t.id,t.minutes,t.billed_minutes,(`+commercialTimeVisible(ctx, "t", "i")+`) AS visible
		FROM commercial_time_entries t
		LEFT JOIN issue_records i ON (i.workspace_id,i.id)=(t.workspace_id,t.issue_id)
		WHERE t.workspace_id=$1 AND t.project_id=$2 AND t.work_order_id=$3
		ORDER BY t.worked_on,t.created_at,t.id FOR UPDATE OF t`, ws, order.ProjectID, order.ID); err != nil {
		return err
	}
	var total, billed int64
	for _, entry := range entries {
		if !entry.Visible {
			return ErrRoleGrant
		}
		total += entry.Minutes
		billed += entry.Billed
	}

	var target int64
	switch status {
	case domain.WorkOrderBilled:
		target = total
	case domain.WorkOrderPartiallyBilled:
		target = billed
		if requested != nil {
			target = *requested
		}
		if total > 0 && (target <= 0 || target >= total) || total == 0 && target != 0 {
			return ErrWorkOrderBillingAmount
		}
	case domain.WorkOrderUnbilled:
	default:
		return ErrWorkOrderBillingAmount
	}
	if target < billed {
		return ErrWorkOrderBillingAmount
	}
	remaining := target - billed
	for _, entry := range entries {
		if remaining == 0 {
			break
		}
		add := min(remaining, entry.Minutes-entry.Billed)
		if add == 0 {
			continue
		}
		if _, err := tx.ExecContext(ctx, `UPDATE commercial_time_entries SET billed_minutes=billed_minutes+$3
			WHERE workspace_id=$1 AND id=$2`, ws, entry.ID, add); err != nil {
			return err
		}
		remaining -= add
	}
	return nil
}
