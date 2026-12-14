CREATE TABLE commercial_time_entries (
    id uuid PRIMARY KEY,
    workspace_id uuid NOT NULL,
    project_id uuid NOT NULL,
    issue_id uuid REFERENCES issue_records (id) ON DELETE SET NULL,
    team_id uuid NOT NULL,
    work_order_id uuid NOT NULL,
    author_id uuid NOT NULL,
    request_id uuid,
    worked_on date NOT NULL,
    minutes integer NOT NULL CHECK (minutes BETWEEN 1 AND 1440),
    billed_minutes integer NOT NULL DEFAULT 0 CHECK (billed_minutes BETWEEN 0 AND minutes),
    note text NOT NULL DEFAULT '',
    created_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (workspace_id, issue_id, author_id, request_id),
    FOREIGN KEY (workspace_id, project_id) REFERENCES projects (workspace_id, id) ON DELETE CASCADE,
    FOREIGN KEY (workspace_id, project_id, work_order_id) REFERENCES commercial_work_orders (workspace_id, project_id, id)
);

CREATE INDEX commercial_time_entries_order_idx
    ON commercial_time_entries (workspace_id, work_order_id, worked_on, id);
CREATE INDEX commercial_time_entries_card_idx
    ON commercial_time_entries (issue_id) WHERE issue_id IS NOT NULL;
