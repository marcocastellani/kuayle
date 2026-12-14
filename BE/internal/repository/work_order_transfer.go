package repository

import (
	"bytes"
	"context"
	"database/sql"
	"errors"
	"slices"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"
	"github.com/kuayle/kuayle-backend/internal/domain"
	"github.com/lib/pq"
)

// ErrWorkOrderTransferSame refuses a selection whose cards are all already on
// the destination; in a mixed selection those cards are skipped instead.
var ErrWorkOrderTransferSame = errors.New("the card is already on the destination work order")

func workOrderReference(ctx context.Context, tx *sqlx.Tx, ws, project, id uuid.UUID) (domain.WorkOrderReference, error) {
	var order domain.WorkOrderReference
	err := tx.GetContext(ctx, &order, `
		SELECT o.id,o.code,o.client_id,coalesce(c.name, '') AS client_name,o.description,o.status
		FROM commercial_work_orders o
		LEFT JOIN commercial_clients c ON (o.workspace_id,o.client_id)=(c.workspace_id,c.id)
		WHERE o.workspace_id=$1 AND o.project_id=$2 AND o.id=$3`, ws, project, id)
	return order, err
}

type transferCard struct {
	ID         uuid.UUID  `db:"id"`
	TeamID     uuid.UUID  `db:"team_id"`
	OrderID    *uuid.UUID `db:"work_order_id"`
	Identifier string     `db:"identifier_text"`
	Title      string     `db:"title"`
	Open       bool       `db:"open"`
}

// TransferCardsToWorkOrder assigns or moves cards of one project to an active
// work order of the same project. Every card is checked and changed in one
// transaction: a hidden or foreign card refuses the whole batch. Billed hours
// never move, and only hours booked on a card's current work order can follow
// it. A preview, or a refused overrun, leaves everything unchanged.
func (r *ClientRepository) TransferCardsToWorkOrder(ctx context.Context, ws, project uuid.UUID, input domain.WorkOrderTransferInput) (domain.WorkOrderTransferPlan, error) {
	plan := domain.WorkOrderTransferPlan{Mode: input.Mode, Cards: []domain.WorkOrderTransferCard{}, Skipped: []domain.WorkOrderTransferSkip{}}
	actor, err := cardTimeActor(ctx, ws)
	if err != nil {
		return plan, err
	}
	readCtx := cardTimeReadContext(ctx, actor)
	ids := slices.Clone(input.CardIDs)
	slices.SortFunc(ids, func(a, b uuid.UUID) int { return bytes.Compare(a[:], b[:]) })

	err = r.commercialTx(ctx, ws, project, domain.PermWorkOrderAssign, func(tx *sqlx.Tx) error {
		// Cards first, then the destination: time entries lock in this order.
		var locked []uuid.UUID
		if err := tx.SelectContext(readCtx, &locked, `SELECT id FROM issues
			WHERE workspace_id=$1 AND project_id=$2 AND id=ANY($3::uuid[]) AND `+teamVisible(readCtx, "team_id")+`
			ORDER BY id FOR UPDATE`, ws, project, pq.Array(ids)); err != nil {
			return err
		}
		if len(locked) != len(ids) {
			return sql.ErrNoRows
		}
		var cards []transferCard
		if err := tx.SelectContext(readCtx, &cards, `
			SELECT i.id,i.team_id,i.work_order_id,i.identifier_text,i.title,
				COALESCE(s.category NOT IN ('completed','cancelled'), true) AS open
			FROM issues i LEFT JOIN team_statuses s ON s.id=i.status_id AND s.team_id=i.team_id
			WHERE i.workspace_id=$1 AND i.project_id=$2 AND i.id=ANY($3::uuid[]) ORDER BY i.id`,
			ws, project, pq.Array(ids)); err != nil {
			return err
		}
		if len(cards) != len(ids) {
			return sql.ErrNoRows
		}
		for _, card := range cards {
			if err := lockCommercialMembership(ctx, tx, `SELECT team_id FROM issues WHERE workspace_id=$1 AND id=$2`, ws, card.ID); err != nil {
				return err
			}
			allowed, err := cardQueuePermission(ctx, tx, ws, card.TeamID, domain.PermIssueUpdate)
			if err != nil {
				return err
			}
			if !allowed {
				return ErrRoleGrant
			}
		}

		if err := requireActiveCardWorkOrder(ctx, tx, ws, project, input.DestinationID); err != nil {
			return err
		}
		if plan.Destination, err = workOrderReference(ctx, tx, ws, project, input.DestinationID); err != nil {
			return err
		}
		sources := map[uuid.UUID]*domain.WorkOrderReference{}
		var moving []transferCard
		for _, card := range cards {
			if card.OrderID != nil && *card.OrderID == input.DestinationID {
				plan.Skipped = append(plan.Skipped, domain.WorkOrderTransferSkip{CardID: card.ID, Identifier: card.Identifier, Title: card.Title})
				continue
			}
			moving = append(moving, card)
			item := domain.WorkOrderTransferCard{CardID: card.ID, Identifier: card.Identifier, Title: card.Title}
			if card.OrderID != nil {
				source, ok := sources[*card.OrderID]
				if !ok {
					reference, err := workOrderReference(ctx, tx, ws, project, *card.OrderID)
					if err != nil {
						return err
					}
					source = &reference
					sources[*card.OrderID] = source
				}
				item.Source = source
			}
			// The whole ledger of the card, independent of the reader's
			// visibility: moving hours must preserve the card's total.
			var minutes struct {
				Total  int64 `db:"total"`
				Source int64 `db:"source"`
				Billed int64 `db:"billed"`
			}
			if err := tx.GetContext(ctx, &minutes, `SELECT COALESCE(SUM(minutes),0)::bigint AS total,
				COALESCE(SUM(minutes) FILTER (WHERE work_order_id=$3::uuid),0)::bigint AS source,
				COALESCE(SUM(billed_minutes) FILTER (WHERE work_order_id=$3::uuid),0)::bigint AS billed
				FROM commercial_time_entries WHERE workspace_id=$1 AND issue_id=$2`,
				ws, card.ID, card.OrderID); err != nil {
				return err
			}
			if input.Mode == domain.WorkOrderTransferUnbilled {
				item.TransferredMinutes = minutes.Source - minutes.Billed
			}
			item.RetainedMinutes = minutes.Source - item.TransferredMinutes
			var estimate *int64
			err := tx.GetContext(ctx, &estimate, `SELECT estimate_minutes FROM commercial_card_estimates WHERE issue_id=$1`, card.ID)
			if err != nil && !errors.Is(err, sql.ErrNoRows) {
				return err
			}
			if card.Open && estimate != nil {
				item.RemainingMinutes = max(0, *estimate-minutes.Total)
			}
			plan.TransferredMinutes += item.TransferredMinutes
			plan.RetainedMinutes += item.RetainedMinutes
			plan.RemainingMinutes += item.RemainingMinutes
			plan.Cards = append(plan.Cards, item)
		}
		if len(moving) == 0 {
			return ErrWorkOrderTransferSame
		}
		plan.CommitmentMinutes = plan.TransferredMinutes + plan.RemainingMinutes

		var budget *int64
		if err := tx.GetContext(ctx, &budget, `SELECT budget_minutes FROM commercial_work_orders
			WHERE workspace_id=$1 AND project_id=$2 AND id=$3`, ws, project, input.DestinationID); err != nil {
			return err
		}
		needsConfirmation := false
		if budget != nil {
			rows := []domain.WorkOrder{{ID: input.DestinationID, BudgetMinutes: budget}}
			if err := populateWorkOrderProgress(ctx, tx, ws, rows); err != nil {
				return err
			}
			plan.AvailableMinutes = rows[0].AvailableMinutes
			after := *plan.AvailableMinutes - plan.CommitmentMinutes
			plan.OverrunMinutes = max(0, -after)
			needsConfirmation = plan.CommitmentMinutes > 0 && after < 0
		}
		if input.Preview {
			return nil
		}
		if needsConfirmation && !input.ConfirmOverrun {
			return &domain.WorkOrderOverrunError{Plan: plan}
		}

		watch, err := watchForecast(ctx, tx, ws, project, input.DestinationID, moving[0].ID)
		if err != nil {
			return err
		}
		for index, card := range moving {
			item := plan.Cards[index]
			if item.TransferredMinutes > 0 {
				if err := moveUnbilledTime(ctx, tx, ws, card.ID, *card.OrderID, input.DestinationID); err != nil {
					return err
				}
			}
			if _, err := tx.ExecContext(ctx, `UPDATE issues SET work_order_id=$3, updated_at=now()
				WHERE workspace_id=$1 AND id=$2`, ws, card.ID, input.DestinationID); err != nil {
				return err
			}
			if _, err := tx.ExecContext(ctx, `INSERT INTO commercial_work_order_transfers
				(id,workspace_id,project_id,issue_id,team_id,source_work_order_id,destination_work_order_id,
				 mode,transferred_minutes,retained_minutes,reason,actor_id)
				VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12)`,
				uuid.New(), ws, project, card.ID, card.TeamID, card.OrderID, input.DestinationID,
				input.Mode, item.TransferredMinutes, item.RetainedMinutes, input.Reason, actor.UserID); err != nil {
				return err
			}
		}
		plan.Applied = true
		return watch.notify(ctx, tx)
	})
	return plan, err
}

// moveUnbilledTime moves the unbilled part of a card's hours on one work order.
// A partly billed record is split so that its billed minutes stay behind.
func moveUnbilledTime(ctx context.Context, tx *sqlx.Tx, ws, card, source, destination uuid.UUID) error {
	const partlyBilled = `workspace_id=$1 AND issue_id=$2 AND work_order_id=$3 AND billed_minutes>0 AND billed_minutes<minutes`
	if _, err := tx.ExecContext(ctx, `INSERT INTO commercial_time_entries
		(id,workspace_id,project_id,issue_id,team_id,work_order_id,author_id,worked_on,minutes,note,created_at,split_from)
		SELECT gen_random_uuid(),workspace_id,project_id,issue_id,team_id,$4,author_id,worked_on,
			minutes-billed_minutes,note,created_at,COALESCE(split_from,id)
		FROM commercial_time_entries WHERE `+partlyBilled, ws, card, source, destination); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `UPDATE commercial_time_entries SET minutes=billed_minutes
		WHERE `+partlyBilled, ws, card, source); err != nil {
		return err
	}
	_, err := tx.ExecContext(ctx, `UPDATE commercial_time_entries SET work_order_id=$4
		WHERE workspace_id=$1 AND issue_id=$2 AND work_order_id=$3 AND billed_minutes=0`, ws, card, source, destination)
	return err
}

// CardWorkOrderTransfers lists a visible card's assignments and transfers.
func (r *ClientRepository) CardWorkOrderTransfers(ctx context.Context, ws, card uuid.UUID) ([]domain.WorkOrderTransferRecord, error) {
	records := []domain.WorkOrderTransferRecord{}
	actor, err := cardTimeActor(ctx, ws)
	if err != nil {
		return records, err
	}
	cardCtx := cardTimeReadContext(ctx, actor)
	project, err := r.cardTimeProject(cardCtx, ws, card)
	if err != nil || project == nil {
		return records, err
	}
	err = r.commercialTx(ctx, ws, *project, "work:read", func(tx *sqlx.Tx) error {
		if _, _, err := lockCardTimeScope(cardCtx, tx, ws, card, *project, false); err != nil {
			return err
		}
		return tx.SelectContext(ctx, &records, `
			SELECT t.id,t.issue_id,t.source_work_order_id,s.code AS source_code,t.destination_work_order_id,
				d.code AS destination_code,t.mode,t.transferred_minutes,t.retained_minutes,t.reason,t.actor_id,
				coalesce(u.name,'') AS actor_name,t.changed_at
			FROM commercial_work_order_transfers t
			JOIN commercial_work_orders d ON (d.workspace_id,d.id)=(t.workspace_id,t.destination_work_order_id)
			LEFT JOIN commercial_work_orders s ON (s.workspace_id,s.id)=(t.workspace_id,t.source_work_order_id)
			LEFT JOIN users u ON u.id=t.actor_id
			WHERE t.workspace_id=$1 AND t.issue_id=$2 AND t.project_id=$3
			ORDER BY t.changed_at,t.id`, ws, card, *project)
	})
	return records, err
}
