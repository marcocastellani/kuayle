ALTER TABLE projects ADD COLUMN operating_budget_minutes bigint CHECK (operating_budget_minutes >= 0);

CREATE TABLE commercial_work_order_budget_revisions (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    workspace_id uuid NOT NULL,
    project_id uuid NOT NULL,
    work_order_id uuid NOT NULL,
    previous_minutes bigint CHECK (previous_minutes >= 0),
    budget_minutes bigint CHECK (budget_minutes >= 0),
    reason text NOT NULL CHECK (trim(reason) <> ''),
    actor_id uuid NOT NULL,
    recorded_at timestamptz NOT NULL DEFAULT now(),
    CHECK (previous_minutes IS DISTINCT FROM budget_minutes),
    FOREIGN KEY (workspace_id, project_id) REFERENCES projects (workspace_id, id) ON DELETE CASCADE,
    FOREIGN KEY (workspace_id, project_id, work_order_id) REFERENCES commercial_work_orders (workspace_id, project_id, id)
);

CREATE INDEX commercial_work_order_budget_revisions_order_idx
    ON commercial_work_order_budget_revisions (workspace_id, work_order_id, id);
