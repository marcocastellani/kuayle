package repository

import (
	"context"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"
	"github.com/kuayle/kuayle-backend/internal/domain"
	"github.com/lib/pq"
)

func managementOwner(ctx context.Context, tx *sqlx.Tx, ws uuid.UUID) error {
	a, ok := domain.AccessFromContext(ctx)
	if !ok || a.WorkspaceID != ws || a.TokenScopes != nil || a.TeamID != uuid.Nil {
		return ErrRoleGrant
	}
	var owner uuid.UUID
	if err := tx.GetContext(ctx, &owner, `SELECT owner_id FROM workspaces WHERE id=$1 FOR SHARE`, ws); err != nil {
		return err
	}
	if owner != a.UserID {
		return ErrRoleGrant
	}
	return nil
}

func (r *WorkspaceRepository) SetManagementProfile(ctx context.Context, ws uuid.UUID, g domain.ManagementGrant, grant bool) error {
	if !g.Valid() {
		return ErrRoleGrant
	}
	tx, err := beginRoleChange(ctx, r.db, ws)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	if err = managementOwner(ctx, tx, ws); err != nil {
		return err
	}
	if grant {
		var role string
		if err = tx.GetContext(ctx, &role, `SELECT role_key FROM workspace_members WHERE workspace_id=$1 AND user_id=$2 FOR SHARE`, ws, g.UserID); err != nil {
			return err
		}
		if role == domain.RoleGuest {
			return ErrRoleGrant
		}
		if g.ProjectID != nil {
			var id uuid.UUID
			if err = tx.GetContext(ctx, &id, `SELECT id FROM projects WHERE workspace_id=$1 AND id=$2 AND `+projectVisible(ctx, "projects.workspace_id", "projects.team_id")+` FOR SHARE`, ws, g.ProjectID); err != nil {
				return err
			}
		}
		_, err = tx.ExecContext(ctx, `INSERT INTO management_profiles(workspace_id,user_id,profile,project_id) VALUES($1,$2,$3,$4) ON CONFLICT DO NOTHING`, ws, g.UserID, g.Profile, g.ProjectID)
	} else {
		_, err = tx.ExecContext(ctx, `DELETE FROM management_profiles WHERE workspace_id=$1 AND user_id=$2 AND profile=$3 AND project_id IS NOT DISTINCT FROM $4`, ws, g.UserID, g.Profile, g.ProjectID)
	}
	if err != nil {
		return err
	}
	return tx.Commit()
}

func (r *WorkspaceRepository) ManagementHistory(ctx context.Context, ws uuid.UUID) ([]domain.ManagementChange, error) {
	tx, err := r.db.BeginTxx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback() }()
	if err = managementOwner(ctx, tx, ws); err != nil {
		return nil, err
	}
	changes := []domain.ManagementChange{}
	err = tx.SelectContext(ctx, &changes, `SELECT user_id,profile,project_id,team_id,previous_role,next_role,actor_id,granted,changed_at FROM management_history WHERE workspace_id=$1 ORDER BY id`, ws)
	return changes, err
}

// ManagementAllows evaluates the current grants for one resource. Writers
// must use managementAllows inside their transaction after acquiring the
// workspace role lock, never cache a preflight result across a write.
func (r *WorkspaceRepository) ManagementAllows(ctx context.Context, ws, project uuid.UUID, permission string) (bool, error) {
	return managementAllows(ctx, r.db, ws, project, permission)
}

func managementAllows(ctx context.Context, q sqlx.QueryerContext, ws, project uuid.UUID, permission string) (bool, error) {
	a, ok := domain.AccessFromContext(ctx)
	profiles := domain.ManagementProfiles(permission, project != uuid.Nil)
	if !ok || a.UserID == uuid.Nil || ws == uuid.Nil || ws != a.WorkspaceID || a.TokenScopes != nil || len(profiles) == 0 {
		return false, nil
	}
	var allowed bool
	err := sqlx.GetContext(ctx, q, &allowed, `SELECT EXISTS (
    SELECT FROM workspace_members m
    LEFT JOIN projects p ON p.workspace_id=m.workspace_id AND p.id=$3
    LEFT JOIN team_role_overrides o ON o.workspace_id=m.workspace_id AND o.user_id=m.user_id AND o.team_id=p.team_id
    JOIN workspace_roles r ON r.workspace_id=m.workspace_id AND r.key=coalesce(o.role_key,m.role_key)
    WHERE m.workspace_id=$1 AND m.user_id=$2 AND m.role_key<>'guest' AND r.key<>'guest'
      AND ($3 IS NULL OR (p.id IS NOT NULL AND 'projects:read'=ANY(r.permissions) AND `+projectVisible(ctx, "p.workspace_id", "p.team_id")+`))
      AND ($4::uuid IS NULL OR p.team_id=$4)
      AND (NOT $5 OR 'issues:read'=ANY(r.permissions))
      AND ((r.key IN ('owner','admin','member') AND 'member'=ANY($6::text[]))
        OR EXISTS (SELECT FROM management_profiles g WHERE g.workspace_id=m.workspace_id AND g.user_id=m.user_id
                   AND g.profile=ANY($6) AND (g.project_id IS NULL OR g.project_id=p.id)))
 )`, ws, a.UserID, uuid.NullUUID{UUID: project, Valid: project != uuid.Nil}, uuid.NullUUID{UUID: a.TeamID, Valid: a.TeamID != uuid.Nil}, (permission == "work:read" || permission == domain.PermWorkOrderManageStatus || permission == domain.PermWorkOrderAssign), pq.Array(profiles))
	return allowed, err
}
