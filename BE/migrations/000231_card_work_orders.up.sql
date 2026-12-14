ALTER TABLE issue_records
    ADD COLUMN work_order_id uuid,
    ADD CONSTRAINT issue_records_work_order_project_required
        CHECK (work_order_id IS NULL OR project_id IS NOT NULL),
    ADD CONSTRAINT issue_records_work_order_fk
        FOREIGN KEY (workspace_id, project_id, work_order_id)
        REFERENCES commercial_work_orders (workspace_id, project_id, id)
        ON DELETE SET NULL (work_order_id);

CREATE INDEX issue_records_work_order_idx
    ON issue_records (workspace_id, project_id, work_order_id)
    WHERE work_order_id IS NOT NULL;

CREATE OR REPLACE VIEW issues AS
SELECT id, workspace_id, team_id, project_id, cycle_id, number, identifier_text,
       title, description, status, priority, creator_id, assignee_id, parent_id,
       due_date, sort_order, created_at, updated_at, triaged, status_id,
       started_at, completed_at, cancelled_at, triaged_at, version, work_order_id
FROM issue_records
WHERE deleted_at IS NULL;

-- Deleting a project clears its issue project references as before. Clear the
-- work order in the same row update if the project FK acts before the order FK.
CREATE FUNCTION clear_deleted_project_work_order() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
    IF NEW.project_id IS NULL AND OLD.work_order_id IS NOT NULL
       AND NOT EXISTS (SELECT FROM projects WHERE id=OLD.project_id) THEN
        NEW.work_order_id := NULL;
    END IF;
    RETURN NEW;
END $$;

CREATE TRIGGER clear_deleted_project_work_order
    BEFORE UPDATE OF project_id ON issue_records
    FOR EACH ROW WHEN (OLD.project_id IS DISTINCT FROM NEW.project_id)
    EXECUTE FUNCTION clear_deleted_project_work_order();
