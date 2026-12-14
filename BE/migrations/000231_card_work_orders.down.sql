DROP TRIGGER clear_deleted_project_work_order ON issue_records;
DROP FUNCTION clear_deleted_project_work_order();
DROP VIEW issues;
ALTER TABLE issue_records DROP COLUMN work_order_id;
CREATE VIEW issues AS
SELECT id, workspace_id, team_id, project_id, cycle_id, number, identifier_text,
       title, description, status, priority, creator_id, assignee_id, parent_id,
       due_date, sort_order, created_at, updated_at, triaged, status_id,
       started_at, completed_at, cancelled_at, triaged_at, version
FROM issue_records
WHERE deleted_at IS NULL;
