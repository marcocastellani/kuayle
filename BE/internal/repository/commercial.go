package repository

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"
	"github.com/kuayle/kuayle-backend/internal/domain"
	"github.com/lib/pq"
)

var ErrCommercialTerms = errors.New("change is incompatible with the commercial agreement")

// Use the same lock as profile changes. Every project operation also checks
// the project's current team visibility under the transaction.
func (r *ClientRepository) commercialTx(ctx context.Context, ws, project uuid.UUID, permission string, run func(*sqlx.Tx) error) error {
	tx, err := beginRoleChange(ctx, r.db, ws)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if project != uuid.Nil {
		var id uuid.UUID
		if err := tx.GetContext(ctx, &id, `SELECT id FROM projects WHERE workspace_id=$1 AND id=$2 AND `+projectVisible(ctx, "workspace_id", "team_id")+` FOR SHARE`, ws, project); err != nil {
			return err
		}
	}
	allowed, err := managementAllows(ctx, tx, ws, project, permission)
	if err != nil {
		return err
	}
	if !allowed {
		return ErrRoleGrant
	}
	if err = run(tx); err != nil {
		return err
	}
	return tx.Commit()
}

const offerColumns = `id,client_id,code,accepted_on::text AS accepted_on,purchase_order`

func (r *ClientRepository) CreateOffer(ctx context.Context, ws uuid.UUID, offer domain.CommercialOffer) error {
	return r.commercialTx(ctx, ws, uuid.Nil, "offers:write", func(tx *sqlx.Tx) error {
		var id uuid.UUID
		return tx.GetContext(ctx, &id, `INSERT INTO commercial_offers(id,workspace_id,client_id,code,accepted_on,purchase_order)
   SELECT $2,workspace_id,id,$4,$5,$6 FROM commercial_clients WHERE workspace_id=$1 AND id=$3 AND active RETURNING id`,
			ws, offer.ID, offer.ClientID, offer.Code, offer.AcceptedOn, offer.PurchaseOrder)
	})
}

func (r *ClientRepository) ListOffers(ctx context.Context, ws uuid.UUID) ([]domain.CommercialOffer, error) {
	offers := []domain.CommercialOffer{}
	err := r.commercialTx(ctx, ws, uuid.Nil, "offers:read", func(tx *sqlx.Tx) error {
		return tx.SelectContext(ctx, &offers, `SELECT `+offerColumns+` FROM commercial_offers WHERE workspace_id=$1 ORDER BY accepted_on DESC,code,id`, ws)
	})
	return offers, err
}

func (r *ClientRepository) CreateAgreement(ctx context.Context, ws, project uuid.UUID, agreement domain.CommercialAgreement) error {
	return r.commercialTx(ctx, ws, project, "rates:write", func(tx *sqlx.Tx) error {
		allowed, err := managementAllows(ctx, tx, ws, project, "offers:write")
		if err != nil {
			return err
		}
		if !allowed {
			return ErrRoleGrant
		}
		var id uuid.UUID
		return tx.GetContext(ctx, &id, `INSERT INTO commercial_agreements(workspace_id,project_id,offer_id,model,amount_cents,budget_minutes,division_id,primary_contact_id,other_contact_ids)
    SELECT o.workspace_id,$2,o.id,$4,$5,$6,$7,$8,$9 FROM commercial_offers o WHERE o.workspace_id=$1 AND o.id=$3
    AND ($7::uuid IS NULL OR EXISTS (SELECT 1 FROM commercial_divisions d WHERE (d.workspace_id,d.client_id,d.id)=(o.workspace_id,o.client_id,$7)))
    AND ($8::uuid IS NULL OR EXISTS (SELECT 1 FROM commercial_contacts c WHERE (c.workspace_id,c.client_id,c.id)=(o.workspace_id,o.client_id,$8)))
    AND NOT EXISTS (SELECT FROM unnest($9::uuid[]) AS other(id) WHERE NOT EXISTS (SELECT 1 FROM commercial_contacts c WHERE (c.workspace_id,c.client_id,c.id)=(o.workspace_id,o.client_id,other.id)))
    RETURNING project_id`,
			ws, project, agreement.OfferID, agreement.Model, agreement.AmountCents, agreement.BudgetMinutes, agreement.DivisionID, agreement.PrimaryContactID, pq.Array(agreement.OtherContactIDs))
	})
}

func commercialTerms(ctx context.Context, tx *sqlx.Tx, ws, project uuid.UUID, lock bool) (domain.CommercialTerms, error) {
	var terms domain.CommercialTerms
	var row struct {
		domain.CommercialAgreement
		OtherContacts []byte `db:"other_contacts"`
	}
	query := `SELECT offer_id,model,amount_cents,budget_minutes,division_id,primary_contact_id,to_json(other_contact_ids) AS other_contacts FROM commercial_agreements WHERE workspace_id=$1 AND project_id=$2`
	if lock {
		query += " FOR UPDATE"
	}
	if err := tx.GetContext(ctx, &row, query, ws, project); err != nil {
		return terms, err
	}
	terms.CommercialAgreement = row.CommercialAgreement
	if err := tx.GetContext(ctx, &terms.Offer, `SELECT `+offerColumns+` FROM commercial_offers WHERE workspace_id=$1 AND id=$2`, ws, terms.OfferID); err != nil {
		return terms, err
	}
	if err := json.Unmarshal(row.OtherContacts, &terms.OtherContactIDs); err != nil {
		return terms, err
	}
	terms.Changes = []domain.CommercialChange{}
	if err := tx.SelectContext(ctx, &terms.Changes, `SELECT approved_on::text AS approved_on,reference,description,amount_delta_cents,minutes_delta,rate_cents,effective_on::text AS effective_on,actor_id,recorded_at::text AS recorded_at FROM commercial_changes WHERE workspace_id=$1 AND project_id=$2 ORDER BY id`, ws, project); err != nil {
		return terms, err
	}
	terms.CurrentAmountCents = terms.AmountCents
	if terms.BudgetMinutes != nil {
		minutes := *terms.BudgetMinutes
		terms.CurrentBudgetMinutes = &minutes
	}
	latest := ""
	today := time.Now().UTC().Format(time.DateOnly)
	for _, change := range terms.Changes {
		if terms.Model == "fixed" {
			terms.CurrentAmountCents += change.AmountDeltaCents
		}
		if terms.CurrentBudgetMinutes != nil {
			*terms.CurrentBudgetMinutes += change.MinutesDelta
		}
		if change.EffectiveOn != nil && *change.EffectiveOn <= today && *change.EffectiveOn > latest {
			latest = *change.EffectiveOn
			terms.CurrentAmountCents = *change.RateCents
		}
	}
	return terms, nil
}

func (r *ClientRepository) GetTerms(ctx context.Context, ws, project uuid.UUID) (domain.CommercialTerms, error) {
	var terms domain.CommercialTerms
	err := r.commercialTx(ctx, ws, project, "rates:read", func(tx *sqlx.Tx) error {
		var err error
		terms, err = commercialTerms(ctx, tx, ws, project, false)
		return err
	})
	return terms, err
}

func (r *ClientRepository) AddChange(ctx context.Context, ws, project uuid.UUID, change domain.CommercialChange) (domain.CommercialChange, error) {
	err := r.commercialTx(ctx, ws, project, "rates:write", func(tx *sqlx.Tx) error {
		terms, err := commercialTerms(ctx, tx, ws, project, true)
		if err != nil {
			return err
		}
		if terms.Model == "fixed" && (change.RateCents != nil || terms.CurrentAmountCents+change.AmountDeltaCents <= 0) ||
			terms.Model == "hourly" && change.AmountDeltaCents != 0 ||
			change.MinutesDelta != 0 && (terms.CurrentBudgetMinutes == nil || *terms.CurrentBudgetMinutes+change.MinutesDelta < 0) {
			return ErrCommercialTerms
		}
		if change.EffectiveOn != nil {
			var accepted string
			if err := tx.GetContext(ctx, &accepted, `SELECT accepted_on::text FROM commercial_offers WHERE workspace_id=$1 AND id=$2`, ws, terms.OfferID); err != nil {
				return err
			}
			if *change.EffectiveOn < accepted {
				return ErrCommercialTerms
			}
		}
		access, _ := domain.AccessFromContext(ctx)
		change.ActorID = access.UserID
		return tx.GetContext(ctx, &change.RecordedAt, `INSERT INTO commercial_changes(workspace_id,project_id,approved_on,reference,description,amount_delta_cents,minutes_delta,rate_cents,effective_on,actor_id)
   VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,$10) RETURNING recorded_at::text`, ws, project, change.ApprovedOn, change.Reference, change.Description, change.AmountDeltaCents, change.MinutesDelta, change.RateCents, change.EffectiveOn, change.ActorID)
	})
	return change, err
}

// Shared bytes can mention any of the linked projects. A workspace grant alone
// cannot make an attachment available to someone excluded from one of them.
func accessibleOfferDocument(ctx context.Context, tx *sqlx.Tx, ws, offer, scope uuid.UUID) error {
	var id uuid.UUID
	if err := tx.GetContext(ctx, &id, `SELECT id FROM commercial_offers WHERE workspace_id=$1 AND id=$2`, ws, offer); err != nil {
		return err
	}
	var projects []uuid.UUID
	if err := tx.SelectContext(ctx, &projects, `SELECT p.id FROM commercial_agreements a JOIN projects p ON (p.workspace_id,p.id)=(a.workspace_id,a.project_id) WHERE a.workspace_id=$1 AND a.offer_id=$2 ORDER BY p.id FOR SHARE OF p`, ws, offer); err != nil {
		return err
	}
	linked := scope == uuid.Nil
	for _, project := range projects {
		if project == scope {
			linked = true
		}
		var visible bool
		a, _ := domain.AccessFromContext(ctx)
		if err := tx.GetContext(ctx, &visible, `SELECT EXISTS(SELECT 1 FROM projects p JOIN workspace_members m ON m.workspace_id=p.workspace_id AND m.user_id=$3 LEFT JOIN team_role_overrides o ON o.workspace_id=p.workspace_id AND o.team_id=p.team_id AND o.user_id=m.user_id JOIN workspace_roles r ON r.workspace_id=m.workspace_id AND r.key=coalesce(o.role_key,m.role_key) WHERE p.workspace_id=$1 AND p.id=$2 AND r.key<>'guest' AND 'projects:read'=ANY(r.permissions) AND `+projectVisible(ctx, "p.workspace_id", "p.team_id")+`)`, ws, project, a.UserID); err != nil {
			return err
		}
		if !visible {
			return sql.ErrNoRows
		}
	}
	if !linked {
		return sql.ErrNoRows
	}
	return nil
}
func (r *ClientRepository) PutDocument(ctx context.Context, ws, offer uuid.UUID, kind string, doc domain.CommercialDocument) error {
	return r.commercialTx(ctx, ws, uuid.Nil, "offers:write", func(tx *sqlx.Tx) error {
		if err := accessibleOfferDocument(ctx, tx, ws, offer, uuid.Nil); err != nil {
			return err
		}
		_, err := tx.ExecContext(ctx, `INSERT INTO commercial_documents(workspace_id,offer_id,kind,filename,body) VALUES($1,$2,$3,$4,$5)
    ON CONFLICT(workspace_id,offer_id,kind) DO UPDATE SET filename=excluded.filename,body=excluded.body`, ws, offer, kind, doc.Filename, doc.Body)
		return err
	})
}
func (r *ClientRepository) GetDocument(ctx context.Context, ws, offer, scope uuid.UUID, kind string) (domain.CommercialDocument, error) {
	var document domain.CommercialDocument
	err := r.commercialTx(ctx, ws, scope, "offers:read", func(tx *sqlx.Tx) error {
		if err := accessibleOfferDocument(ctx, tx, ws, offer, scope); err != nil {
			return err
		}
		return tx.GetContext(ctx, &document, `SELECT filename,body FROM commercial_documents WHERE workspace_id=$1 AND offer_id=$2 AND kind=$3`, ws, offer, kind)
	})
	return document, err
}

func (r *ClientRepository) CommercialAccess(ctx context.Context, ws, project uuid.UUID) (map[string]bool, error) {
	tx, err := beginRoleChange(ctx, r.db, ws)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	result := make(map[string]bool, 6)
	for _, permission := range []string{"clients:read", "clients:write", "offers:read", "offers:write", "rates:read", "rates:write"} {
		allowed, err := managementAllows(ctx, tx, ws, project, permission)
		if err != nil {
			return nil, err
		}
		result[strings.ReplaceAll(permission, ":", "_")] = allowed
	}
	return result, tx.Commit()
}
