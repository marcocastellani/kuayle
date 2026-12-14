package repository

import (
	"context"
	"database/sql"
	"errors"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"
	"github.com/kuayle/kuayle-backend/internal/domain"
)

type ProjectRepository struct {
	db *sqlx.DB
}

func NewProjectRepository(db *sqlx.DB) *ProjectRepository {
	return &ProjectRepository{db: db}
}

func (r *ProjectRepository) Create(ctx context.Context, project *domain.Project) error {
	if !project.IsInternal {
		return insertProject(ctx, r.db, project)
	}
	actor, ok := domain.AccessFromContext(ctx)
	if !ok || actor.UserID == uuid.Nil || actor.WorkspaceID != project.WorkspaceID || actor.TokenScopes != nil {
		return ErrRoleGrant
	}
	tx, err := beginRoleChange(ctx, r.db, project.WorkspaceID)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if err := lockConversationPrivacy(ctx, tx); err != nil {
		return err
	}
	var allowed bool
	if err := tx.GetContext(ctx, &allowed,
		`SELECT kuayle_role_allows($1,$2,$3,$4)`, project.WorkspaceID, actor.UserID, project.TeamID, domain.PermProjectManage); err != nil {
		return err
	}
	if !allowed {
		return ErrRoleGrant
	}
	if err := insertProject(ctx, tx, project); err != nil {
		return err
	}
	code, err := allocateWorkOrderCode(ctx, tx, project.WorkspaceID)
	if err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `INSERT INTO commercial_work_orders
		(id,workspace_id,project_id,code,description,model,status)
		VALUES ($1,$2,$3,$4,$5,$6,$7)`, uuid.New(), project.WorkspaceID, project.ID, code, project.Name,
		domain.WorkOrderModelInternal, domain.WorkOrderActive); err != nil {
		return err
	}
	return tx.Commit()
}

func insertProject(ctx context.Context, db sqlx.QueryerContext, project *domain.Project) error {
	query := `INSERT INTO projects (id, workspace_id, team_id, name, description, status, lead_id, start_date, target_date, sort_order, color, icon, is_internal)
		SELECT $1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13 WHERE ` + projectVisible(ctx, "CAST($2 AS uuid)", "CAST($3 AS uuid)") +
		` AND ` + optionalWorkspaceMember("CAST($2 AS uuid)", "CAST($7 AS uuid)") + ` RETURNING created_at, updated_at`
	return db.QueryRowxContext(ctx, query, project.ID, project.WorkspaceID, project.TeamID, project.Name, project.Description, project.Status,
		project.LeadID, project.StartDate, project.TargetDate, project.SortOrder, project.Color, project.Icon, project.IsInternal).
		Scan(&project.CreatedAt, &project.UpdatedAt)
}

func (r *ProjectRepository) GetByID(ctx context.Context, id uuid.UUID) (*domain.Project, error) {
	var project domain.Project
	err := r.db.GetContext(ctx, &project, `SELECT * FROM projects WHERE id = $1 AND `+projectVisible(ctx, "projects.workspace_id", "projects.team_id"), id)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	return &project, err
}

func (r *ProjectRepository) ListByWorkspace(ctx context.Context, workspaceID uuid.UUID) ([]domain.Project, error) {
	var projects []domain.Project
	err := r.db.SelectContext(ctx, &projects, `SELECT * FROM projects WHERE workspace_id = $1 AND `+projectVisible(ctx, "projects.workspace_id", "projects.team_id")+` ORDER BY sort_order, name`, workspaceID)
	return projects, err
}

func (r *ProjectRepository) Update(ctx context.Context, project *domain.Project) error {
	query := `UPDATE projects SET name = $1, description = $2, status = $3, lead_id = $4, start_date = $5, target_date = $6, sort_order = $7, team_id = $8, color = $9, icon = $10, updated_at = NOW() WHERE id = $11 AND ` + projectVisible(ctx, "projects.workspace_id", "CAST($8 AS uuid)") + " AND " + projectVisible(ctx, "projects.workspace_id", "projects.team_id") + ` AND ` + compatibleTeams("projects.team_id", "CAST($8 AS uuid)") + ` AND ` + optionalWorkspaceMember("projects.workspace_id", "CAST($4 AS uuid)") + ` RETURNING updated_at`
	return r.db.QueryRowContext(ctx, query, project.Name, project.Description, project.Status, project.LeadID, project.StartDate, project.TargetDate, project.SortOrder, project.TeamID, project.Color, project.Icon, project.ID).Scan(&project.UpdatedAt)
}

func (r *ProjectRepository) ListByTeam(ctx context.Context, teamID uuid.UUID) ([]domain.Project, error) {
	var projects []domain.Project
	err := r.db.SelectContext(ctx, &projects, `SELECT * FROM projects WHERE team_id = $1 AND `+projectVisible(ctx, "projects.workspace_id", "projects.team_id")+` ORDER BY sort_order, name`, teamID)
	return projects, err
}

func (r *ProjectRepository) Delete(ctx context.Context, id uuid.UUID) error {
	_, err := r.db.ExecContext(ctx, `DELETE FROM projects WHERE id = $1 AND `+projectVisible(ctx, "projects.workspace_id", "projects.team_id"), id)
	return err
}

func (r *ProjectRepository) IssueStats(ctx context.Context, projectID uuid.UUID) (total int, completed int, cancelled int, err error) {
	err = r.db.QueryRowContext(ctx,
		`SELECT COUNT(*), COUNT(*) FILTER (WHERE status = 'done'), COUNT(*) FILTER (WHERE status = 'cancelled') FROM issues WHERE project_id = $1 AND `+teamVisible(ctx, "issues.team_id"),
		projectID,
	).Scan(&total, &completed, &cancelled)
	return
}
