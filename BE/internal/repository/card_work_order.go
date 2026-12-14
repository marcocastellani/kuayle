package repository

import (
	"context"
	"database/sql"
	"errors"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"
	"github.com/kuayle/kuayle-backend/internal/domain"
)

var (
	ErrCardWorkOrderInactive = errors.New("the work order is not active")
	ErrCardWorkOrderAssigned = errors.New("the card already has a current work order")
	ErrCardWorkOrderProject  = errors.New("a work order requires a project on the card")
)

func lockCardWorkOrderProject(ctx context.Context, tx *sqlx.Tx, ws, project, cardTeam uuid.UUID) error {
	var visible uuid.UUID
	err := tx.GetContext(ctx, &visible, `SELECT p.id FROM projects p
		WHERE p.workspace_id=$1 AND p.id=$2 AND `+projectVisible(ctx, "p.workspace_id", "p.team_id")+" AND "+compatibleTeams("p.team_id", "$3::uuid")+" FOR SHARE", ws, project, cardTeam)
	if err != nil {
		return err
	}
	if err = lockCommercialMembership(ctx, tx, `SELECT team_id FROM projects WHERE workspace_id=$1 AND id=$2`, ws, project); err != nil {
		return err
	}
	return lockCommercialMembership(ctx, tx, `SELECT id FROM teams WHERE workspace_id=$1 AND id=$2`, ws, cardTeam)
}

func cardQueuePermission(ctx context.Context, tx *sqlx.Tx, ws, team uuid.UUID, perm string) (bool, error) {
	actor, ok := domain.AccessFromContext(ctx)
	if !ok || actor.UserID == uuid.Nil || actor.WorkspaceID != ws || actor.TokenScopes != nil {
		return false, nil
	}
	var allowed bool
	err := tx.GetContext(ctx, &allowed,
		`SELECT kuayle_role_allows($1,$2,$3,$4) AND `+teamVisible(ctx, "$3"), ws, actor.UserID, team, perm)
	return allowed, err
}

func requireActiveCardWorkOrder(ctx context.Context, tx *sqlx.Tx, ws, project, order uuid.UUID) error {
	status, err := lockWorkOrderStatus(ctx, tx, ws, project, order)
	if err != nil {
		return err
	}
	if status != domain.WorkOrderActive {
		return ErrCardWorkOrderInactive
	}
	return nil
}

// Lock the management and project scope before CreateNumberedIssue takes the
// team number lock. Status changes wait until the card and its link commit.
func lockWorkOrderForNewCard(ctx context.Context, tx *sqlx.Tx, issue *domain.Issue) error {
	actor, ok := domain.AccessFromContext(ctx)
	if !ok || actor.UserID == uuid.Nil || actor.WorkspaceID != issue.WorkspaceID || actor.TokenScopes != nil {
		return ErrRoleGrant
	}
	if issue.ProjectID == nil {
		return ErrCardWorkOrderProject
	}
	if err := lockRoleChange(ctx, tx, issue.WorkspaceID); err != nil {
		return err
	}
	if err := lockConversationPrivacy(ctx, tx); err != nil {
		return err
	}
	if err := lockCardWorkOrderProject(ctx, tx, issue.WorkspaceID, *issue.ProjectID, issue.TeamID); err != nil {
		return err
	}
	allowed, err := cardQueuePermission(ctx, tx, issue.WorkspaceID, issue.TeamID, domain.PermIssueCreate)
	if err != nil {
		return err
	}
	if !allowed {
		return ErrRoleGrant
	}
	allowed, err = managementAllows(ctx, tx, issue.WorkspaceID, *issue.ProjectID, domain.PermWorkOrderAssign)
	if err != nil {
		return err
	}
	if !allowed {
		return ErrRoleGrant
	}
	return requireActiveCardWorkOrder(ctx, tx, issue.WorkspaceID, *issue.ProjectID, *issue.WorkOrderID)
}

type cardWorkOrderScope struct {
	TeamID      uuid.UUID  `db:"team_id"`
	ProjectID   *uuid.UUID `db:"project_id"`
	WorkOrderID *uuid.UUID `db:"work_order_id"`
}

// WorkOrderForCard reads the public commercial reference for a visible card.
// Setting destination assigns an unassigned card in the same transaction.
func (r *IssueRepository) WorkOrderForCard(ctx context.Context, ws, issueID uuid.UUID, destination *uuid.UUID) (domain.CardWorkOrder, error) {
	var result domain.CardWorkOrder
	tx, err := beginRoleChange(ctx, r.db, ws)
	if err != nil {
		return result, err
	}
	defer tx.Rollback()
	if err = lockConversationPrivacy(ctx, tx); err != nil {
		return result, err
	}
	query := `SELECT team_id, project_id, work_order_id FROM issues WHERE workspace_id=$1 AND id=$2 AND ` + teamVisible(ctx, "issues.team_id")
	var card cardWorkOrderScope
	if err := tx.GetContext(ctx, &card, query, ws, issueID); err != nil {
		return result, err
	}
	if card.ProjectID != nil {
		if err = lockCardWorkOrderProject(ctx, tx, ws, *card.ProjectID, card.TeamID); err != nil {
			return result, err
		}
	}
	// Project deletion takes the project lock first. Match it, then only lock
	// the card if the scope we selected is still the card's current scope.
	suffix := " FOR SHARE"
	if destination != nil {
		suffix = " FOR UPDATE"
	}
	if err = tx.GetContext(ctx, &card, query+` AND team_id=$3 AND project_id IS NOT DISTINCT FROM $4::uuid`+suffix,
		ws, issueID, card.TeamID, card.ProjectID); err != nil {
		return result, err
	}
	visible, err := cardQueuePermission(ctx, tx, ws, card.TeamID, domain.PermIssuesRead)
	if err != nil {
		return result, err
	}
	if !visible {
		return result, sql.ErrNoRows
	}
	if card.ProjectID == nil {
		if destination != nil {
			return result, ErrCardWorkOrderProject
		}
		return result, tx.Commit()
	}
	canRead, err := managementAllows(ctx, tx, ws, *card.ProjectID, "work:read")
	if err != nil {
		return result, err
	}
	if !canRead {
		return result, ErrRoleGrant
	}
	canAssign, err := managementAllows(ctx, tx, ws, *card.ProjectID, domain.PermWorkOrderAssign)
	if err != nil {
		return result, err
	}
	if canAssign {
		canAssign, err = cardQueuePermission(ctx, tx, ws, card.TeamID, domain.PermIssueUpdate)
		if err != nil {
			return result, err
		}
	}
	if destination != nil {
		if !canAssign {
			return result, ErrRoleGrant
		}
		if card.WorkOrderID != nil && *card.WorkOrderID != *destination {
			return result, ErrCardWorkOrderAssigned
		}
		if card.WorkOrderID == nil {
			if err = requireActiveCardWorkOrder(ctx, tx, ws, *card.ProjectID, *destination); err != nil {
				return result, err
			}
			watch, err := watchForecast(ctx, tx, ws, *card.ProjectID, *destination, issueID)
			if err != nil {
				return result, err
			}
			if _, err = tx.ExecContext(ctx, `UPDATE issues SET work_order_id=$3, updated_at=now()
				WHERE workspace_id=$1 AND id=$2`, ws, issueID, destination); err != nil {
				return result, err
			}
			if err = watch.notify(ctx, tx); err != nil {
				return result, err
			}
			card.WorkOrderID = destination
		}
	}
	if card.WorkOrderID != nil {
		var order domain.WorkOrderReference
		if err = tx.GetContext(ctx, &order, `
			SELECT o.id,o.code,o.client_id,coalesce(c.name, '') AS client_name,o.description,o.status
			FROM commercial_work_orders o
			LEFT JOIN commercial_clients c ON (o.workspace_id,o.client_id)=(c.workspace_id,c.id)
			WHERE o.workspace_id=$1 AND o.project_id=$2 AND o.id=$3`,
			ws, card.ProjectID, card.WorkOrderID); err != nil {
			return result, err
		}
		result.WorkOrder = &order
	}
	result.CanAssign = canAssign && card.WorkOrderID == nil
	result.CanTransfer = canAssign && card.WorkOrderID != nil
	return result, tx.Commit()
}
