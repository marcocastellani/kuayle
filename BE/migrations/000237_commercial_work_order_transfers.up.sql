-- One row per card each time it is assigned or moved to a work order. The
-- ledger rows themselves move with the card; this keeps who, when, how and why.
CREATE TABLE commercial_work_order_transfers (
    id uuid PRIMARY KEY,
    workspace_id uuid NOT NULL,
    project_id uuid NOT NULL,
    issue_id uuid NOT NULL REFERENCES issue_records (id) ON DELETE CASCADE,
    team_id uuid NOT NULL,
    source_work_order_id uuid,
    destination_work_order_id uuid NOT NULL,
    mode text NOT NULL CHECK (mode IN ('remaining', 'unbilled')),
    transferred_minutes bigint NOT NULL CHECK (transferred_minutes >= 0),
    retained_minutes bigint NOT NULL CHECK (retained_minutes >= 0),
    reason text NOT NULL DEFAULT '' CHECK (length(reason) <= 2000),
    actor_id uuid NOT NULL,
    changed_at timestamptz NOT NULL DEFAULT now(),
    CHECK (source_work_order_id IS DISTINCT FROM destination_work_order_id),
    FOREIGN KEY (workspace_id, project_id) REFERENCES projects (workspace_id, id) ON DELETE CASCADE,
    FOREIGN KEY (workspace_id, project_id, source_work_order_id)
        REFERENCES commercial_work_orders (workspace_id, project_id, id) ON DELETE CASCADE,
    FOREIGN KEY (workspace_id, project_id, destination_work_order_id)
        REFERENCES commercial_work_orders (workspace_id, project_id, id) ON DELETE CASCADE
);

CREATE INDEX commercial_work_order_transfers_card_idx
    ON commercial_work_order_transfers (issue_id, changed_at);

-- Moving the unbilled part of a partly billed record splits it. The moved part
-- remembers its origin so that retrying the original request still matches it.
ALTER TABLE commercial_time_entries
    ADD COLUMN split_from uuid REFERENCES commercial_time_entries (id) ON DELETE SET NULL;
