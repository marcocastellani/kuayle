package repository

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"
	"github.com/kuayle/kuayle-backend/internal/domain"
)

const workOrderSelect = `SELECT o.id,o.project_id,p.name AS project_name,o.client_id,COALESCE(c.name,'') AS client_name,o.offer_id,o.code,o.description,
	o.starts_on::text AS starts_on,o.due_on::text AS due_on,o.model,o.amount_cents,o.budget_minutes,o.status,
	CASE WHEN o.model='internal' THEN 'not_billable' ELSE o.billing_status END AS billing_status
	FROM commercial_work_orders o
	LEFT JOIN commercial_clients c ON (c.workspace_id,c.id)=(o.workspace_id,o.client_id)
	JOIN projects p ON (p.workspace_id,p.id)=(o.workspace_id,o.project_id)`

func workOrderProject(ctx context.Context, db sqlx.QueryerContext, ws, id uuid.UUID) (uuid.UUID, error) {
	var project uuid.UUID
	err := sqlx.GetContext(ctx, db, &project, `SELECT project_id FROM commercial_work_orders WHERE workspace_id=$1 AND id=$2`, ws, id)
	return project, err
}

func getWorkOrder(ctx context.Context, tx *sqlx.Tx, ws, id uuid.UUID) (domain.WorkOrder, error) {
	var order domain.WorkOrder
	err := tx.GetContext(ctx, &order, workOrderSelect+` WHERE o.workspace_id=$1 AND o.id=$2`, ws, id)
	return order, err
}

type workOrderAccess struct {
	read         bool
	offers       bool
	rates        bool
	billing      bool
	budget       bool
	edit         bool
	manageStatus bool
}

func getWorkOrderAccess(ctx context.Context, tx *sqlx.Tx, ws, project uuid.UUID) (workOrderAccess, error) {
	var access workOrderAccess
	var err error
	access.read, err = managementAllows(ctx, tx, ws, project, "work:read")
	if err != nil || !access.read {
		return access, err
	}
	for permission, allow := range map[string]*bool{
		"offers:read":                    &access.offers,
		"billing:read":                   &access.billing,
		"rates:read":                     &access.rates,
		"budget:read":                    &access.budget,
		"rates:write":                    &access.edit,
		domain.PermWorkOrderManageStatus: &access.manageStatus,
	} {
		*allow, err = managementAllows(ctx, tx, ws, project, permission)
		if err != nil {
			return workOrderAccess{}, err
		}
	}
	return access, nil
}

func (access workOrderAccess) apply(order *domain.WorkOrder) {
	if !access.offers {
		order.OfferID = nil
	}
	if !access.rates {
		order.AmountCents = nil
	}
	if !access.billing {
		order.BillingStatus = ""
	}
	if !access.budget {
		order.BudgetMinutes = nil
	}
	order.CanEdit = access.edit && order.Model != domain.WorkOrderModelInternal
	order.CanManageStatus = access.manageStatus && order.Model != domain.WorkOrderModelInternal
}

func workOrderPermissions(ctx context.Context, tx *sqlx.Tx, ws uuid.UUID, order *domain.WorkOrder) error {
	access, err := getWorkOrderAccess(ctx, tx, ws, order.ProjectID)
	if err != nil {
		return err
	}
	if !access.read {
		return ErrRoleGrant
	}
	access.apply(order)
	return nil
}

func (r *ClientRepository) ListWorkOrders(ctx context.Context, ws, project uuid.UUID) ([]domain.WorkOrder, error) {
	orders := []domain.WorkOrder{}
	list := func(tx *sqlx.Tx) error {
		var rows []domain.WorkOrder
		if err := tx.SelectContext(ctx, &rows, workOrderSelect+`
			WHERE o.workspace_id=$1 AND ($2::uuid IS NULL OR o.project_id=$2) AND `+
			projectVisible(ctx, "p.workspace_id", "p.team_id")+`
			ORDER BY lower(o.code),o.id`, ws, uuid.NullUUID{UUID: project, Valid: project != uuid.Nil}); err != nil {
			return err
		}
		permissions := make(map[uuid.UUID]workOrderAccess)
		for _, order := range rows {
			access, cached := permissions[order.ProjectID]
			if !cached {
				var err error
				access, err = getWorkOrderAccess(ctx, tx, ws, order.ProjectID)
				if err != nil {
					return err
				}
				permissions[order.ProjectID] = access
			}
			if access.read {
				access.apply(&order)
				orders = append(orders, order)
			}
		}
		return populateWorkOrderProgress(ctx, tx, ws, orders)
	}
	if project != uuid.Nil {
		err := r.commercialTx(ctx, ws, project, "work:read", list)
		return orders, err
	}
	access, ok := domain.AccessFromContext(ctx)
	if !ok || access.WorkspaceID != ws || access.UserID == uuid.Nil || access.TokenScopes != nil {
		return nil, ErrRoleGrant
	}
	tx, err := beginRoleChange(ctx, r.db, ws)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	if err := lockConversationPrivacy(ctx, tx); err != nil {
		return nil, err
	}
	if err := list(tx); err != nil {
		return nil, err
	}
	return orders, tx.Commit()
}

func (r *ClientRepository) GetWorkOrder(ctx context.Context, ws, id uuid.UUID) (domain.WorkOrder, error) {
	var order domain.WorkOrder
	project, err := workOrderProject(ctx, r.db, ws, id)
	if err != nil {
		return order, err
	}
	err = r.commercialTx(ctx, ws, project, "work:read", func(tx *sqlx.Tx) error {
		current, err := getWorkOrder(ctx, tx, ws, id)
		if err != nil {
			return err
		}
		if err := workOrderPermissions(ctx, tx, ws, &current); err != nil {
			return err
		}
		rows := []domain.WorkOrder{current}
		if err := populateWorkOrderProgress(ctx, tx, ws, rows); err != nil {
			return err
		}
		order = rows[0]
		return nil
	})
	return order, err
}

func workOrderClient(ctx context.Context, tx *sqlx.Tx, ws uuid.UUID, order *domain.WorkOrder, newClient bool) error {
	return tx.GetContext(ctx, &order.ClientName, `SELECT name FROM commercial_clients
		WHERE workspace_id=$1 AND id=$2 AND (NOT $3 OR active) FOR SHARE`, ws, order.ClientID, newClient)
}

func verifyWorkOrderOffer(ctx context.Context, tx *sqlx.Tx, ws uuid.UUID, order domain.WorkOrder) error {
	if order.OfferID == nil {
		return nil
	}
	shared, err := managementAllows(ctx, tx, ws, uuid.Nil, "offers:read")
	if err != nil {
		return err
	}
	if !shared {
		var linked []uuid.UUID
		if err := tx.SelectContext(ctx, &linked, `SELECT project_id FROM `+commercialOfferLinks+` l
			WHERE workspace_id=$1 AND offer_id=$2 ORDER BY project_id`, ws, order.OfferID); err != nil {
			return err
		}
		for _, project := range linked {
			shared, err = managementAllows(ctx, tx, ws, project, "offers:read")
			if err != nil {
				return err
			}
			if shared {
				break
			}
		}
	}
	if !shared {
		return sql.ErrNoRows
	}
	var id uuid.UUID
	return tx.GetContext(ctx, &id, `SELECT id FROM commercial_offers
		WHERE workspace_id=$1 AND client_id=$2 AND id=$3 FOR SHARE`, ws, order.ClientID, order.OfferID)
}

// The workspace role lock held by commercialTx serializes automatic allocation
// and manual writes, so a manually reserved serial can be skipped safely.
func allocateWorkOrderCode(ctx context.Context, tx *sqlx.Tx, ws uuid.UUID) (string, error) {
	year := time.Now().UTC().Year()
	for {
		var serial int64
		if err := tx.GetContext(ctx, &serial, `INSERT INTO commercial_work_order_sequences(workspace_id,year,last_number)
			VALUES ($1,$2,1) ON CONFLICT (workspace_id,year)
			DO UPDATE SET last_number=commercial_work_order_sequences.last_number+1 RETURNING last_number`, ws, year); err != nil {
			return "", err
		}
		code := fmt.Sprintf("COM-%04d-%04d", year, serial)
		var taken bool
		if err := tx.GetContext(ctx, &taken, `SELECT EXISTS (SELECT FROM commercial_work_orders
			WHERE workspace_id=$1 AND lower(code)=lower($2))`, ws, code); err != nil {
			return "", err
		}
		if !taken {
			return code, nil
		}
	}
}

func (r *ClientRepository) CreateWorkOrder(ctx context.Context, ws uuid.UUID, order domain.WorkOrder) (domain.WorkOrder, error) {
	err := r.commercialTx(ctx, ws, order.ProjectID, "rates:write", func(tx *sqlx.Tx) error {
		if err := requireCommercialProject(ctx, tx, ws, order.ProjectID); err != nil {
			return err
		}
		if err := workOrderClient(ctx, tx, ws, &order, true); err != nil {
			return err
		}
		if err := verifyWorkOrderOffer(ctx, tx, ws, order); err != nil {
			return err
		}
		if order.Code == "" {
			var err error
			order.Code, err = allocateWorkOrderCode(ctx, tx, ws)
			if err != nil {
				return err
			}
		}
		if _, err := tx.ExecContext(ctx, `INSERT INTO commercial_work_orders
			(id,workspace_id,project_id,client_id,offer_id,code,description,starts_on,due_on,model,amount_cents,budget_minutes)
			VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12)`,
			order.ID, ws, order.ProjectID, order.ClientID, order.OfferID, order.Code, order.Description,
			order.StartsOn, order.DueOn, order.Model, order.AmountCents, order.BudgetMinutes); err != nil {
			return err
		}
		order.BillingStatus = domain.WorkOrderUnbilled
		return workOrderPermissions(ctx, tx, ws, &order)
	})
	return order, err
}

func (r *ClientRepository) UpdateWorkOrder(ctx context.Context, ws, id uuid.UUID, change func(*domain.WorkOrder) error) (domain.WorkOrder, error) {
	var order domain.WorkOrder
	project, err := workOrderProject(ctx, r.db, ws, id)
	if err != nil {
		return order, err
	}
	err = r.commercialTx(ctx, ws, project, "rates:write", func(tx *sqlx.Tx) error {
		if err := tx.GetContext(ctx, &order, workOrderSelect+` WHERE o.workspace_id=$1 AND o.id=$2 FOR UPDATE OF o`, ws, id); err != nil {
			return err
		}
		if order.Model == domain.WorkOrderModelInternal {
			return ErrInternalProjectCommercial
		}
		previous := order
		if err := change(&order); err != nil {
			return err
		}
		newClient := !sameUUIDPointer(previous.ClientID, order.ClientID)
		if err := workOrderClient(ctx, tx, ws, &order, newClient); err != nil {
			return err
		}
		if order.OfferID != nil && (newClient || previous.OfferID == nil || *previous.OfferID != *order.OfferID) {
			if err := verifyWorkOrderOffer(ctx, tx, ws, order); err != nil {
				return err
			}
		}
		if _, err := tx.ExecContext(ctx, `UPDATE commercial_work_orders
			SET client_id=$3,offer_id=$4,code=$5,description=$6,starts_on=$7,due_on=$8,model=$9,amount_cents=$10,budget_minutes=$11
			WHERE workspace_id=$1 AND id=$2`, ws, id, order.ClientID, order.OfferID, order.Code,
			order.Description, order.StartsOn, order.DueOn, order.Model, order.AmountCents, order.BudgetMinutes); err != nil {
			return err
		}
		return workOrderPermissions(ctx, tx, ws, &order)
	})
	return order, err
}
