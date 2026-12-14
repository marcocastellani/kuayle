package repository

import (
	"context"
	"database/sql"
	"errors"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"
	"github.com/kuayle/kuayle-backend/internal/domain"
)

var ErrWorkOrderInactive = errors.New("this card has no active work order")
var ErrCardTimeReplay = errors.New("time record request ID is already in use")

const cardTimeColumns = `id,work_order_id,worked_on::text AS worked_on,minutes,note`

func cardTimeActor(ctx context.Context, workspace uuid.UUID) (domain.Access, error) {
	actor, ok := domain.AccessFromContext(ctx)
	if !ok || actor.UserID == uuid.Nil || actor.WorkspaceID != workspace || actor.TokenScopes != nil {
		return domain.Access{}, ErrRoleGrant
	}
	return actor, nil
}

func cardTimeReadContext(ctx context.Context, actor domain.Access) context.Context {
	actor.TeamPermission = domain.PermIssuesRead
	return domain.WithAccess(ctx, actor)
}

func (r *ClientRepository) cardTimeProject(ctx context.Context, workspace, card uuid.UUID) (*uuid.UUID, error) {
	var project *uuid.UUID
	err := r.db.GetContext(ctx, &project, `SELECT project_id FROM issues WHERE workspace_id=$1 AND id=$2 AND `+teamVisible(ctx, "team_id"), workspace, card)
	return project, err
}

func lockCardTimeScope(ctx context.Context, tx *sqlx.Tx, workspace, card, project uuid.UUID, write bool) (*uuid.UUID, uuid.UUID, error) {
	var scope struct {
		Order *uuid.UUID `db:"work_order_id"`
		Team  uuid.UUID  `db:"team_id"`
	}
	if err := tx.GetContext(ctx, &scope, `SELECT work_order_id,team_id FROM issues
		WHERE workspace_id=$1 AND id=$2 AND project_id=$3 AND `+teamVisible(ctx, "team_id")+` FOR SHARE`,
		workspace, card, project); err != nil {
		return nil, uuid.Nil, err
	}
	if err := lockCommercialMembership(ctx, tx, `SELECT team_id FROM issues WHERE workspace_id=$1 AND id=$2`, workspace, card); err != nil {
		return nil, uuid.Nil, err
	}
	if err := requireVisible(ctx, tx, teamVisible(ctx, uuidSQL(scope.Team))); err != nil {
		return nil, uuid.Nil, err
	}
	if write {
		actor, _ := domain.AccessFromContext(ctx)
		actor.TeamPermission = domain.PermIssueUpdate
		writeCtx := domain.WithAccess(ctx, actor)
		err := requireVisible(writeCtx, tx, teamVisible(writeCtx, uuidSQL(scope.Team)))
		if errors.Is(err, sql.ErrNoRows) {
			return nil, uuid.Nil, ErrRoleGrant
		}
		if err != nil {
			return nil, uuid.Nil, err
		}
	}
	return scope.Order, scope.Team, nil
}

func (r *ClientRepository) ListCardTime(ctx context.Context, workspace, card uuid.UUID) ([]domain.CardTimeEntry, error) {
	entries := []domain.CardTimeEntry{}
	actor, err := cardTimeActor(ctx, workspace)
	if err != nil {
		return entries, err
	}
	cardCtx := cardTimeReadContext(ctx, actor)
	project, err := r.cardTimeProject(cardCtx, workspace, card)
	if err != nil || project == nil {
		return entries, err
	}
	err = r.commercialTx(ctx, workspace, *project, "work:read", func(tx *sqlx.Tx) error {
		if _, _, err := lockCardTimeScope(cardCtx, tx, workspace, card, *project, false); err != nil {
			return err
		}
		return tx.SelectContext(cardCtx, &entries, `SELECT `+cardTimeColumns+` FROM commercial_time_entries
			WHERE workspace_id=$1 AND issue_id=$2 AND author_id=$3 AND `+teamVisible(cardCtx, "team_id")+`
			ORDER BY worked_on DESC,created_at DESC,id`, workspace, card, actor.UserID)
	})
	return entries, err
}

func (r *ClientRepository) AddCardTime(ctx context.Context, workspace, card uuid.UUID, input domain.CardTimeInput) (domain.CardTimeEntry, error) {
	var entry domain.CardTimeEntry
	actor, err := cardTimeActor(ctx, workspace)
	if err != nil {
		return entry, err
	}
	cardCtx := cardTimeReadContext(ctx, actor)
	project, err := r.cardTimeProject(cardCtx, workspace, card)
	if err != nil {
		return entry, err
	}
	if project == nil {
		return entry, ErrWorkOrderInactive
	}

	err = r.commercialTx(ctx, workspace, *project, "work:read", func(tx *sqlx.Tx) error {
		order, team, err := lockCardTimeScope(cardCtx, tx, workspace, card, *project, true)
		if err != nil {
			return err
		}
		err = tx.GetContext(cardCtx, &entry, `SELECT `+cardTimeColumns+` FROM commercial_time_entries
			WHERE workspace_id=$1 AND issue_id=$2 AND author_id=$3 AND request_id=$4 AND `+teamVisible(cardCtx, "team_id"),
			workspace, card, actor.UserID, input.RequestID)
		if err == nil {
			// A transfer may have moved part of this record elsewhere.
			var moved int
			if err := tx.GetContext(ctx, &moved, `SELECT COALESCE(SUM(minutes),0) FROM commercial_time_entries
				WHERE workspace_id=$1 AND split_from=$2`, workspace, entry.ID); err != nil {
				return err
			}
			if entry.WorkedOn != input.WorkedOn || entry.Minutes+moved != input.Minutes || entry.Note != input.Note {
				return ErrCardTimeReplay
			}
			return updateTimeBudgetAlert(ctx, tx, workspace, *project, card, team, &entry, false)
		}
		if !errors.Is(err, sql.ErrNoRows) {
			return err
		}
		if order == nil {
			return ErrWorkOrderInactive
		}
		status, err := lockWorkOrderStatus(ctx, tx, workspace, *project, *order)
		if err != nil {
			return err
		}
		if status != domain.WorkOrderActive {
			return ErrWorkOrderInactive
		}
		if err := tx.GetContext(ctx, &entry, `INSERT INTO commercial_time_entries
			(id,workspace_id,project_id,issue_id,team_id,work_order_id,author_id,request_id,worked_on,minutes,note)
			VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11)
			RETURNING `+cardTimeColumns, uuid.New(), workspace, *project, card, team, *order, actor.UserID,
			input.RequestID, input.WorkedOn, input.Minutes, input.Note); err != nil {
			return err
		}
		return updateTimeBudgetAlert(ctx, tx, workspace, *project, card, team, &entry, true)
	})
	return entry, err
}
