package repository

import (
	"context"
	"database/sql"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jmoiron/sqlx"
	"github.com/kuayle/kuayle-backend/internal/domain"
)

var (
	ErrWorkOrderStatusTransition = errors.New("invalid work order status transition")
	ErrWorkOrderHasMovements     = errors.New("only a draft without movements can be deleted")
)

func lockWorkOrderStatus(ctx context.Context, tx *sqlx.Tx, ws, project, id uuid.UUID) (domain.WorkOrderStatus, error) {
	var status domain.WorkOrderStatus
	err := tx.GetContext(ctx, &status, `
		SELECT status FROM commercial_work_orders
		WHERE workspace_id=$1 AND project_id=$2 AND id=$3 FOR UPDATE`, ws, project, id)
	return status, err
}

func (r *ClientRepository) SetWorkOrderStatus(ctx context.Context, ws, id uuid.UUID, next domain.WorkOrderStatus) (domain.WorkOrder, error) {
	var order domain.WorkOrder
	project, err := workOrderProject(ctx, r.db, ws, id)
	if err != nil {
		return order, err
	}
	err = r.commercialTx(ctx, ws, project, domain.PermWorkOrderManageStatus, func(tx *sqlx.Tx) error {
		current, err := lockWorkOrderStatus(ctx, tx, ws, project, id)
		if err != nil {
			return err
		}
		if current != next {
			if !current.CanTransitionTo(next) {
				return ErrWorkOrderStatusTransition
			}
			var changed uuid.UUID
			err := tx.GetContext(ctx, &changed, `
				UPDATE commercial_work_orders SET status=$4
				WHERE workspace_id=$1 AND project_id=$2 AND id=$3 AND model<>$5
				RETURNING id`, ws, project, id, next, domain.WorkOrderModelInternal)
			if errors.Is(err, sql.ErrNoRows) {
				return ErrWorkOrderStatusTransition
			}
			if err != nil {
				return err
			}
			actor, _ := domain.AccessFromContext(ctx)
			if _, err := tx.ExecContext(ctx, `
				INSERT INTO commercial_work_order_status_history (workspace_id,work_order_id,previous_status,status,actor_id)
				VALUES ($1,$2,$3,$4,$5)`, ws, id, current, next, actor.UserID); err != nil {
				return err
			}
		}
		order, err = getWorkOrder(ctx, tx, ws, id)
		if err != nil {
			return err
		}
		return workOrderPermissions(ctx, tx, ws, &order)
	})
	return order, err
}

func (r *ClientRepository) WorkOrderStatusHistory(ctx context.Context, ws, id uuid.UUID) ([]domain.WorkOrderStatusChange, error) {
	history := []domain.WorkOrderStatusChange{}
	project, err := workOrderProject(ctx, r.db, ws, id)
	if err != nil {
		return history, err
	}
	err = r.commercialTx(ctx, ws, project, "work:read", func(tx *sqlx.Tx) error {
		var visibleOrder uuid.UUID
		if err := tx.GetContext(ctx, &visibleOrder, `
			SELECT id FROM commercial_work_orders
			WHERE workspace_id=$1 AND project_id=$2 AND id=$3 FOR SHARE`, ws, project, id); err != nil {
			return err
		}
		return tx.SelectContext(ctx, &history, `
			SELECT h.previous_status, h.status, h.actor_id, coalesce(u.name, '') AS actor_name, h.changed_at
			FROM commercial_work_order_status_history h
			LEFT JOIN users u ON u.id=h.actor_id
			WHERE h.workspace_id=$1 AND h.work_order_id=$2
			ORDER BY h.id`, ws, id)
	})
	return history, err
}

func (r *ClientRepository) DeleteWorkOrderDraft(ctx context.Context, ws, id uuid.UUID) error {
	project, err := workOrderProject(ctx, r.db, ws, id)
	if err != nil {
		return err
	}
	err = r.commercialTx(ctx, ws, project, domain.PermWorkOrderManageStatus, func(tx *sqlx.Tx) error {
		current, err := lockWorkOrderStatus(ctx, tx, ws, project, id)
		if err != nil {
			return err
		}
		if current != domain.WorkOrderDraft {
			return ErrWorkOrderHasMovements
		}
		var deleted uuid.UUID
		err = tx.GetContext(ctx, &deleted, `
			DELETE FROM commercial_work_orders
			WHERE workspace_id=$1 AND project_id=$2 AND id=$3
			  AND NOT EXISTS (SELECT FROM commercial_work_order_status_history
			                  WHERE workspace_id=$1 AND work_order_id=$3)
			RETURNING id`, ws, project, id)
		if errors.Is(err, sql.ErrNoRows) {
			return ErrWorkOrderHasMovements
		}
		return err
	})
	// Movement tables reference an order with a non-cascading FK. A later
	// module can protect its movements without coupling this query to it.
	var databaseErr *pgconn.PgError
	if errors.As(err, &databaseErr) && databaseErr.Code == "23503" {
		return ErrWorkOrderHasMovements
	}
	return err
}
