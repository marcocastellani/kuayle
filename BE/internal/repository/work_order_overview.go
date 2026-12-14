package repository

import (
	"context"
	"database/sql"
	"errors"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"
	"github.com/kuayle/kuayle-backend/internal/domain"
)

func (r *ClientRepository) GetWorkOrderOverview(ctx context.Context, ws, id uuid.UUID) (domain.WorkOrderOverview, error) {
	var overview domain.WorkOrderOverview
	project, err := workOrderProject(ctx, r.db, ws, id)
	if err != nil {
		return overview, err
	}
	err = r.commercialTx(ctx, ws, project, "work:read", func(tx *sqlx.Tx) error {
		order, err := getWorkOrder(ctx, tx, ws, id)
		if err != nil {
			return err
		}
		access, err := getWorkOrderAccess(ctx, tx, ws, project)
		if err != nil {
			return err
		}
		if !access.read {
			return ErrRoleGrant
		}
		access.apply(&order)
		rows := []domain.WorkOrder{order}
		if err := populateWorkOrderProgress(ctx, tx, ws, rows); err != nil {
			return err
		}
		overview.CanReadEconomics = access.rates || access.billing
		overview.Order = rows[0]
		if err := tx.GetContext(ctx, &overview.ProjectName, `SELECT name FROM projects WHERE workspace_id=$1 AND id=$2`, ws, project); err != nil {
			return err
		}
		overview.Managers, err = workOrderManagers(ctx, tx, ws, project)
		if err != nil {
			return err
		}
		if access.offers {
			if err := loadWorkOrderDocuments(ctx, tx, ws, &overview); err != nil {
				return err
			}
		}
		if access.rates {
			changes := []domain.WorkOrderTermsChange{}
			if err := tx.SelectContext(ctx, &changes, `SELECT c.previous_model,c.model,c.previous_amount_cents,c.amount_cents,
				u.name AS actor_name,c.changed_at FROM commercial_work_order_changes c LEFT JOIN users u ON u.id=c.actor_id
				WHERE c.workspace_id=$1 AND c.work_order_id=$2 ORDER BY c.id DESC`, ws, id); err != nil {
				return err
			}
			overview.Changes = &changes
		}
		return nil
	})
	return overview, err
}

func workOrderManagers(ctx context.Context, tx *sqlx.Tx, ws, project uuid.UUID) ([]domain.WorkOrderManager, error) {
	managers := []domain.WorkOrderManager{}
	err := tx.SelectContext(ctx, &managers, `
		SELECT u.name,a.profile FROM projects p
		JOIN LATERAL (
			SELECT g.user_id,g.profile FROM management_profiles g WHERE (g.workspace_id,g.project_id)=(p.workspace_id,p.id)
			UNION ALL SELECT p.lead_id,'lead'::text WHERE p.lead_id IS NOT NULL
		) a ON TRUE
		JOIN workspace_members m ON (m.workspace_id,m.user_id)=(p.workspace_id,a.user_id)
		JOIN users u ON u.id=a.user_id
		WHERE p.workspace_id=$1 AND p.id=$2 AND m.role_key<>'guest'
			AND kuayle_role_allows(p.workspace_id,a.user_id,p.team_id,'projects:read')
			AND (p.team_id IS NULL OR kuayle_team_access(p.team_id,a.user_id,p.workspace_id))
		ORDER BY a.profile,lower(u.name),u.id`, ws, project)
	return managers, err
}

func loadWorkOrderDocuments(ctx context.Context, tx *sqlx.Tx, ws uuid.UUID, overview *domain.WorkOrderOverview) error {
	order := overview.Order
	attachments := []domain.WorkOrderAttachment{}
	if err := tx.SelectContext(ctx, &attachments, `SELECT id,filename,uploaded_at FROM commercial_work_order_documents
		WHERE workspace_id=$1 AND work_order_id=$2 ORDER BY uploaded_at DESC,id`, ws, order.ID); err != nil {
		return err
	}
	overview.Attachments = &attachments
	var err error
	overview.CanAttach, err = managementAllows(ctx, tx, ws, order.ProjectID, "offers:write")
	if err != nil || order.OfferID == nil {
		return err
	}
	var offer domain.CommercialOffer
	if err := tx.GetContext(ctx, &offer, `SELECT `+offerColumns+` FROM commercial_offers WHERE workspace_id=$1 AND id=$2`, ws, order.OfferID); err != nil {
		return err
	}
	overview.Offer = &offer
	if err := accessibleOfferDocument(ctx, tx, ws, *order.OfferID, order.ProjectID, "offers:read"); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil
		}
		return err
	}
	return tx.SelectContext(ctx, &overview.SharedDocuments, `SELECT kind FROM commercial_documents
		WHERE workspace_id=$1 AND offer_id=$2 ORDER BY kind`, ws, order.OfferID)
}

func (r *ClientRepository) workOrderDocumentTx(ctx context.Context, ws, orderID uuid.UUID, permission string, run func(*sqlx.Tx) error) error {
	project, err := workOrderProject(ctx, r.db, ws, orderID)
	if err != nil {
		return err
	}
	return r.commercialTx(ctx, ws, project, permission, func(tx *sqlx.Tx) error {
		allowed, err := managementAllows(ctx, tx, ws, project, "work:read")
		if err != nil {
			return err
		}
		if !allowed {
			return ErrRoleGrant
		}
		// All work-order writes, including draft deletion, take the workspace
		// role lock. Re-check the row after obtaining it before adding a file.
		if _, err := workOrderProject(ctx, tx, ws, orderID); err != nil {
			return err
		}
		return run(tx)
	})
}

func (r *ClientRepository) AddWorkOrderDocument(ctx context.Context, ws, id uuid.UUID, doc domain.CommercialDocument) (domain.WorkOrderAttachment, error) {
	var attachment domain.WorkOrderAttachment
	err := r.workOrderDocumentTx(ctx, ws, id, "offers:write", func(tx *sqlx.Tx) error {
		return tx.GetContext(ctx, &attachment, `INSERT INTO commercial_work_order_documents (id,workspace_id,work_order_id,filename,body)
			VALUES ($1,$2,$3,$4,$5) RETURNING id,filename,uploaded_at`, uuid.New(), ws, id, doc.Filename, doc.Body)
	})
	return attachment, err
}

func (r *ClientRepository) GetWorkOrderDocument(ctx context.Context, ws, id, documentID uuid.UUID) (domain.CommercialDocument, error) {
	var document domain.CommercialDocument
	err := r.workOrderDocumentTx(ctx, ws, id, "offers:read", func(tx *sqlx.Tx) error {
		return tx.GetContext(ctx, &document, `SELECT filename,body FROM commercial_work_order_documents
			WHERE workspace_id=$1 AND work_order_id=$2 AND id=$3`, ws, id, documentID)
	})
	return document, err
}
