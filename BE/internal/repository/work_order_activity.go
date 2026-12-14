package repository

import (
	"context"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"
	"github.com/kuayle/kuayle-backend/internal/domain"
)

func commercialIssueTeamReadable(ctx context.Context, workspace, team string) string {
	actor, ok := domain.AccessFromContext(ctx)
	if !ok || actor.UserID == uuid.Nil || actor.TokenScopes != nil {
		return "FALSE"
	}
	return "(" + teamVisible(ctx, team) + " AND kuayle_role_allows(" + workspace + "," +
		uuidSQL(actor.UserID) + "," + team + ",'issues:read'))"
}

// commercialTimeVisible requires a left join of the ledger's issue_id to
// issue_records in the same workspace. A moved or soft-deleted card retains
// both its original team restrictions and its current team's restrictions.
func commercialTimeVisible(ctx context.Context, entryAlias, issueAlias string) string {
	return commercialIssueTeamReadable(ctx, entryAlias+".workspace_id", entryAlias+".team_id") +
		" AND (" + entryAlias + ".issue_id IS NULL OR (" + issueAlias + ".id=" + entryAlias + ".issue_id AND " +
		commercialIssueTeamReadable(ctx, issueAlias+".workspace_id", issueAlias+".team_id") + "))"
}

func (r *ClientRepository) workOrderReadTx(ctx context.Context, ws, id uuid.UUID, run func(*sqlx.Tx, uuid.UUID) error) error {
	project, err := workOrderProject(ctx, r.db, ws, id)
	if err != nil {
		return err
	}
	return r.commercialTx(ctx, ws, project, "work:read", func(tx *sqlx.Tx) error {
		if _, err := workOrderProject(ctx, tx, ws, id); err != nil {
			return err
		}
		return run(tx, project)
	})
}

func (r *ClientRepository) ListWorkOrderActivities(ctx context.Context, ws, id uuid.UUID) ([]domain.WorkOrderActivity, error) {
	activities := []domain.WorkOrderActivity{}
	err := r.workOrderReadTx(ctx, ws, id, func(tx *sqlx.Tx, project uuid.UUID) error {
		return tx.SelectContext(ctx, &activities, `
			SELECT i.id,i.identifier_text AS identifier,i.title,COALESCE(s.name,i.status) AS status
			FROM issues i
			LEFT JOIN team_statuses s ON (s.team_id,s.id)=(i.team_id,i.status_id)
			WHERE i.workspace_id=$1 AND i.project_id=$2 AND i.work_order_id=$3 AND `+
			commercialIssueTeamReadable(ctx, "i.workspace_id", "i.team_id")+`
			ORDER BY i.identifier_text,i.id`, ws, project, id)
	})
	return activities, err
}

func (r *ClientRepository) GetWorkOrderActuals(ctx context.Context, ws, id uuid.UUID, from, to string) (domain.WorkOrderActuals, error) {
	report := domain.WorkOrderActuals{People: []domain.WorkOrderPersonHours{}}
	err := r.workOrderReadTx(ctx, ws, id, func(tx *sqlx.Tx, project uuid.UUID) error {
		if err := tx.SelectContext(ctx, &report.People, `
			SELECT t.author_id,COALESCE(u.name,'') AS author_name,sum(t.minutes) AS minutes
			FROM commercial_time_entries t
			LEFT JOIN issue_records i ON (i.workspace_id,i.id)=(t.workspace_id,t.issue_id)
			LEFT JOIN users u ON u.id=t.author_id
			WHERE t.workspace_id=$1 AND t.project_id=$2 AND t.work_order_id=$3
			  AND (NULLIF($4,'') IS NULL OR t.worked_on>=NULLIF($4,'')::date)
			  AND (NULLIF($5,'') IS NULL OR t.worked_on<=NULLIF($5,'')::date)
			  AND `+commercialTimeVisible(ctx, "t", "i")+`
			GROUP BY t.author_id,u.name
			ORDER BY lower(COALESCE(u.name,'')),t.author_id`, ws, project, id, from, to); err != nil {
			return err
		}
		for _, person := range report.People {
			report.TotalMinutes += person.Minutes
		}
		return nil
	})
	return report, err
}
