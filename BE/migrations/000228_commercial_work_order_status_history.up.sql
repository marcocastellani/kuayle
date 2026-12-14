CREATE TABLE commercial_work_order_status_history (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    workspace_id uuid NOT NULL,
    work_order_id uuid NOT NULL,
    previous_status text NOT NULL CHECK (previous_status IN ('draft', 'active', 'suspended', 'closed')),
    status text NOT NULL CHECK (status IN ('active', 'suspended', 'closed')),
    actor_id uuid NOT NULL,
    changed_at timestamptz NOT NULL DEFAULT clock_timestamp(),
    FOREIGN KEY (workspace_id, work_order_id) REFERENCES commercial_work_orders(workspace_id, id) ON DELETE CASCADE,
    CHECK (previous_status <> status)
);
CREATE INDEX commercial_work_order_status_history_order_idx
    ON commercial_work_order_status_history (workspace_id, work_order_id, id);
