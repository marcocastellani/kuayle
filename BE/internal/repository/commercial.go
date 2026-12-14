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
var ErrInternalProjectCommercial = errors.New("an internal project does not have commercial terms")

func requireCommercialProject(ctx context.Context, tx *sqlx.Tx, ws, project uuid.UUID) error {
	var internal bool
	if err := tx.GetContext(ctx, &internal, `SELECT is_internal FROM projects WHERE workspace_id=$1 AND id=$2`, ws, project); err != nil {
		return err
	}
	if internal {
		return ErrInternalProjectCommercial
	}
	return nil
}

var ErrCommercialOfferNotLinked = errors.New("link the offer to a project before uploading documents")
var ErrCommercialReplay = errors.New("change request ID is already in use")

// Use the same lock as profile changes. Every project operation also checks
// the project's current team visibility under the transaction.
func (r *ClientRepository) commercialTx(ctx context.Context, ws, project uuid.UUID, permission string, run func(*sqlx.Tx) error) error {
	tx, err := beginRoleChange(ctx, r.db, ws)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if project != uuid.Nil || strings.HasPrefix(permission, "offers:") {
		if err := lockConversationPrivacy(ctx, tx); err != nil {
			return err
		}
	}
	if project != uuid.Nil {
		var id uuid.UUID
		if err := tx.GetContext(ctx, &id, `SELECT id FROM projects WHERE workspace_id=$1 AND id=$2 AND `+projectVisible(ctx, "workspace_id", "team_id")+` FOR SHARE`, ws, project); err != nil {
			return err
		}
		if err := lockCommercialMembership(ctx, tx, `SELECT team_id FROM projects WHERE workspace_id=$1 AND id=$2`, ws, project); err != nil {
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

const commercialOfferLinks = `(
	SELECT workspace_id,offer_id,project_id FROM commercial_agreements
	UNION
	SELECT workspace_id,offer_id,project_id FROM commercial_work_orders WHERE offer_id IS NOT NULL
)`

const offerColumns = `id,client_id,code,accepted_on::text AS accepted_on,purchase_order`

func (r *ClientRepository) CreateOffer(ctx context.Context, ws uuid.UUID, offer domain.CommercialOffer) error {
	return r.commercialTx(ctx, ws, uuid.Nil, "offers:write", func(tx *sqlx.Tx) error {
		return insertCommercialOffer(ctx, tx, ws, offer)
	})
}

func insertCommercialOffer(ctx context.Context, tx *sqlx.Tx, ws uuid.UUID, offer domain.CommercialOffer) error {
	var id uuid.UUID
	return tx.GetContext(ctx, &id, `INSERT INTO commercial_offers(id,workspace_id,client_id,code,accepted_on,purchase_order)
	SELECT $2,workspace_id,id,$4,$5,$6 FROM commercial_clients WHERE workspace_id=$1 AND id=$3 AND active RETURNING id`,
		ws, offer.ID, offer.ClientID, offer.Code, offer.AcceptedOn, offer.PurchaseOrder)
}

func (r *ClientRepository) ListOffers(ctx context.Context, ws, scope uuid.UUID) ([]domain.CommercialOffer, error) {
	offers := []domain.CommercialOffer{}
	err := r.commercialTx(ctx, ws, scope, "offers:read", func(tx *sqlx.Tx) error {
		global, err := managementAllows(ctx, tx, ws, uuid.Nil, "offers:read")
		if err != nil {
			return err
		}
		if global {
			return tx.SelectContext(ctx, &offers, `SELECT `+offerColumns+` FROM commercial_offers WHERE workspace_id=$1 ORDER BY accepted_on DESC,code,id`, ws)
		}
		var links []struct {
			OfferID   uuid.UUID `db:"offer_id"`
			ProjectID uuid.UUID `db:"project_id"`
		}
		if err := tx.SelectContext(ctx, &links, `SELECT offer_id,project_id FROM `+commercialOfferLinks+` l WHERE workspace_id=$1 ORDER BY project_id`, ws); err != nil {
			return err
		}
		seen := map[uuid.UUID]bool{}
		for _, link := range links {
			if seen[link.OfferID] {
				continue
			}
			allowed, err := managementAllows(ctx, tx, ws, link.ProjectID, "offers:read")
			if err != nil {
				return err
			}
			if !allowed {
				continue
			}
			var offer domain.CommercialOffer
			if err = tx.GetContext(ctx, &offer, `SELECT `+offerColumns+` FROM commercial_offers WHERE workspace_id=$1 AND id=$2`, ws, link.OfferID); err != nil {
				return err
			}
			offers = append(offers, offer)
			seen[link.OfferID] = true
		}
		return nil
	})
	return offers, err
}

func (r *ClientRepository) CreateAgreement(ctx context.Context, ws, project uuid.UUID, agreement domain.CommercialAgreement, newOffer *domain.CommercialOffer) error {
	return r.commercialTx(ctx, ws, project, "rates:write", func(tx *sqlx.Tx) error {
		if err := requireCommercialProject(ctx, tx, ws, project); err != nil {
			return err
		}
		allowed, err := managementAllows(ctx, tx, ws, project, "offers:write")
		if err != nil {
			return err
		}
		if !allowed {
			return ErrRoleGrant
		}
		if newOffer != nil {
			if err := insertCommercialOffer(ctx, tx, ws, *newOffer); err != nil {
				return err
			}
		} else {
			// A workspace commercial grant can choose from the shared catalog.
			// A project-only account can reuse offers from projects on which
			// it already has commercial access.
			shared, err := managementAllows(ctx, tx, ws, uuid.Nil, "offers:read")
			if err != nil {
				return err
			}
			if !shared {
				var linked []uuid.UUID
				if err := tx.SelectContext(ctx, &linked, `SELECT project_id FROM `+commercialOfferLinks+` l WHERE workspace_id=$1 AND offer_id=$2 ORDER BY project_id`, ws, agreement.OfferID); err != nil {
					return err
				}
				for _, source := range linked {
					shared, err = managementAllows(ctx, tx, ws, source, "offers:read")
					if err != nil {
						return err
					}
					if shared {
						break
					}
				}
				if !shared {
					return sql.ErrNoRows
				}
			}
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
		access, _ := domain.AccessFromContext(ctx)
		change.ActorID = access.UserID
		if change.RequestID != nil {
			var existing struct {
				Matches    bool   `db:"matches"`
				RecordedAt string `db:"recorded_at"`
			}
			err := tx.GetContext(ctx, &existing, `SELECT
			 ROW(approved_on,reference,description,amount_delta_cents,minutes_delta,rate_cents,effective_on,actor_id)
			 IS NOT DISTINCT FROM ROW($4::date,$5::text,$6::text,$7::bigint,$8::bigint,$9::bigint,$10::date,$11::uuid) AS matches,
			 recorded_at::text AS recorded_at FROM commercial_changes WHERE workspace_id=$1 AND project_id=$2 AND request_id=$3`,
				ws, project, change.RequestID, change.ApprovedOn, change.Reference, change.Description, change.AmountDeltaCents, change.MinutesDelta, change.RateCents, change.EffectiveOn, change.ActorID)
			if err == nil {
				if !existing.Matches {
					return ErrCommercialReplay
				}
				change.RecordedAt = existing.RecordedAt
				return nil
			}
			if !errors.Is(err, sql.ErrNoRows) {
				return err
			}
		}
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
		return tx.GetContext(ctx, &change.RecordedAt, `INSERT INTO commercial_changes(workspace_id,project_id,approved_on,reference,description,amount_delta_cents,minutes_delta,rate_cents,effective_on,actor_id,request_id)
   VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11) RETURNING recorded_at::text`, ws, project, change.ApprovedOn, change.Reference, change.Description, change.AmountDeltaCents, change.MinutesDelta, change.RateCents, change.EffectiveOn, change.ActorID, change.RequestID)
	})
	return change, err
}

// Shared bytes can mention any of the linked projects. A workspace grant alone
// cannot make an attachment available to someone excluded from one of them.
func lockCommercialMembership(ctx context.Context, tx *sqlx.Tx, teamsQuery string, workspace, target uuid.UUID) error {
	access, _ := domain.AccessFromContext(ctx)
	_, err := tx.ExecContext(ctx, `SELECT user_id FROM team_members
  WHERE user_id=$3 AND team_id IN (`+teamsQuery+`) ORDER BY team_id FOR SHARE`, workspace, target, access.UserID)
	return err
}

func accessibleOfferDocument(ctx context.Context, tx *sqlx.Tx, ws, offer, scope uuid.UUID, permission string) error {
	var projects []uuid.UUID
	if err := tx.SelectContext(ctx, &projects, `SELECT p.id FROM `+commercialOfferLinks+` a JOIN projects p ON (p.workspace_id,p.id)=(a.workspace_id,a.project_id) WHERE a.workspace_id=$1 AND a.offer_id=$2 ORDER BY p.id FOR SHARE OF p`, ws, offer); err != nil {
		return err
	}
	if err := lockCommercialMembership(ctx, tx, `SELECT p.team_id FROM `+commercialOfferLinks+` a JOIN projects p ON (p.workspace_id,p.id)=(a.workspace_id,a.project_id) WHERE a.workspace_id=$1 AND a.offer_id=$2
  UNION SELECT team_id FROM commercial_document_team_history WHERE workspace_id=$1 AND offer_id=$2`, ws, offer); err != nil {
		return err
	}
	// Re-read after locking the projects so a deletion that had already started
	// cannot remove the only live association and hide its retained restriction.
	var previous []uuid.UUID
	if err := tx.SelectContext(ctx, &previous, `SELECT team_id FROM commercial_document_team_history WHERE workspace_id=$1 AND offer_id=$2`, ws, offer); err != nil {
		return err
	}
	if len(projects) == 0 && len(previous) == 0 {
		if permission == "offers:write" && scope == uuid.Nil {
			// Only a workspace offer writer can learn that a known offer has no project.
			var id uuid.UUID
			if err := tx.GetContext(ctx, &id, `SELECT id FROM commercial_offers WHERE workspace_id=$1 AND id=$2`, ws, offer); err != nil {
				return err
			}
			return ErrCommercialOfferNotLinked
		}
		return sql.ErrNoRows
	}
	linked := scope == uuid.Nil
	for _, project := range projects {
		if project == scope {
			linked = true
		}
		allowed, err := managementAllows(ctx, tx, ws, project, permission)
		if err != nil {
			return err
		}
		if !allowed {
			return sql.ErrNoRows
		}
	}
	if !linked {
		return sql.ErrNoRows
	}
	if len(previous) > 0 {
		allowed, err := managementAllows(ctx, tx, ws, uuid.Nil, permission)
		if err != nil {
			return err
		}
		if !allowed {
			return sql.ErrNoRows
		}
	}
	actor, _ := domain.AccessFromContext(ctx)
	for _, team := range previous {
		var allowed bool
		if err := tx.GetContext(ctx, &allowed, `SELECT kuayle_team_access($1,$2,$3) AND kuayle_role_allows($3,$2,$1,'projects:read')`, team, actor.UserID, ws); err != nil {
			return err
		}
		if !allowed {
			return sql.ErrNoRows
		}
	}
	return nil
}
func (r *ClientRepository) PutDocument(ctx context.Context, ws, offer, scope uuid.UUID, kind string, doc domain.CommercialDocument) error {
	return r.commercialTx(ctx, ws, scope, "offers:write", func(tx *sqlx.Tx) error {
		if err := accessibleOfferDocument(ctx, tx, ws, offer, scope, "offers:write"); err != nil {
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
		if err := accessibleOfferDocument(ctx, tx, ws, offer, scope, "offers:read"); err != nil {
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
	result := make(map[string]bool, 7)
	for _, permission := range []string{"clients:read", "clients:write", "offers:read", "offers:write", "rates:read", "rates:write", domain.PermWorkOrderAssign} {
		allowed, err := managementAllows(ctx, tx, ws, project, permission)
		if err != nil {
			return nil, err
		}
		result[strings.ReplaceAll(permission, ":", "_")] = allowed
	}
	return result, tx.Commit()
}
