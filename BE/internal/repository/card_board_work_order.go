package repository

import (
	"context"

	"github.com/google/uuid"
	"github.com/kuayle/kuayle-backend/internal/domain"
	"github.com/lib/pq"
)

func (r *IssueRepository) CardWorkOrderIndicators(ctx context.Context, ws uuid.UUID, ids []uuid.UUID) ([]domain.CardWorkOrderIndicator, error) {
	out := []domain.CardWorkOrderIndicator{}
	actor, ok := domain.AccessFromContext(ctx)
	if !ok || actor.UserID == uuid.Nil || actor.WorkspaceID != ws || actor.TokenScopes != nil {
		return out, ErrRoleGrant
	}
	actor.TeamPermission = domain.PermIssuesRead
	ctx = domain.WithAccess(ctx, actor)
	tx, err := beginRoleChange(ctx, r.db, ws)
	if err != nil {
		return out, err
	}
	defer tx.Rollback()
	if err := lockConversationPrivacy(ctx, tx); err != nil {
		return out, err
	}
	var member bool
	if err := tx.GetContext(ctx, &member, `SELECT EXISTS (SELECT FROM workspace_members
		WHERE workspace_id=$1 AND user_id=$2 AND role_key <> 'guest')`, ws, actor.UserID); err != nil {
		return out, err
	}
	if !member {
		return out, ErrRoleGrant
	}

	rows := []struct {
		CardID    uuid.UUID                 `db:"card_id"`
		ProjectID *uuid.UUID                `db:"project_id"`
		OrderID   *uuid.UUID                `db:"order_id"`
		Reference domain.WorkOrderReference `db:"reference"`
	}{}
	err = tx.SelectContext(ctx, &rows, `
		SELECT i.id AS card_id, i.project_id, o.id AS order_id,
		       coalesce(o.id,'00000000-0000-0000-0000-000000000000') AS "reference.id",
		       coalesce(o.code,'') AS "reference.code", o.client_id AS "reference.client_id",
		       coalesce(c.name,'') AS "reference.client_name", coalesce(o.description,'') AS "reference.description",
		       coalesce(o.status,'') AS "reference.status"
		FROM issues i
		LEFT JOIN projects p ON (p.workspace_id,p.id)=(i.workspace_id,i.project_id)
		LEFT JOIN commercial_work_orders o ON (o.workspace_id,o.project_id,o.id)=(i.workspace_id,i.project_id,i.work_order_id)
		LEFT JOIN commercial_clients c ON (c.workspace_id,c.id)=(o.workspace_id,o.client_id)
		WHERE i.workspace_id=$1 AND i.id=ANY($2::uuid[]) AND `+teamVisible(ctx, "i.team_id")+`
		  AND (i.project_id IS NULL OR (p.id IS NOT NULL AND `+projectVisible(ctx, "p.workspace_id", "p.team_id")+
		" AND "+compatibleTeams("i.team_id", "p.team_id")+`))
		ORDER BY i.id`, ws, pq.Array(ids))
	if err != nil {
		return out, err
	}
	visible := make(map[uuid.UUID]bool)
	for _, row := range rows {
		if row.ProjectID != nil {
			project := *row.ProjectID
			if _, checked := visible[project]; !checked {
				allowed, err := managementAllows(ctx, tx, ws, project, "work:read")
				if err != nil {
					return out, err
				}
				visible[project] = allowed
			}
			if !visible[project] {
				continue
			}
		}
		item := domain.CardWorkOrderIndicator{CardID: row.CardID}
		if row.OrderID != nil {
			item.WorkOrder = &row.Reference
		}
		out = append(out, item)
	}
	return out, tx.Commit()
}
