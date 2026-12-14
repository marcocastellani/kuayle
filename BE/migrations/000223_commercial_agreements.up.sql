ALTER TABLE commercial_clients ADD UNIQUE (workspace_id, id);
CREATE TABLE commercial_offers (
 id uuid PRIMARY KEY,
 workspace_id uuid NOT NULL,
 client_id uuid NOT NULL,
 code text NOT NULL CHECK (trim(code) <> ''),
 accepted_on date NOT NULL,
 purchase_order text NOT NULL DEFAULT '',
 UNIQUE (workspace_id, id),
 UNIQUE (workspace_id, client_id, code),
 FOREIGN KEY (workspace_id, client_id) REFERENCES commercial_clients(workspace_id, id) ON DELETE CASCADE
);
CREATE TABLE commercial_agreements (
 workspace_id uuid NOT NULL,
 project_id uuid PRIMARY KEY,
 offer_id uuid NOT NULL,
 model text NOT NULL CHECK (model IN ('fixed', 'hourly')),
 amount_cents bigint NOT NULL CHECK (amount_cents > 0),
 budget_minutes bigint CHECK (budget_minutes >= 0),
 UNIQUE(workspace_id,project_id),
 FOREIGN KEY (workspace_id, project_id) REFERENCES projects(workspace_id, id) ON DELETE CASCADE,
 FOREIGN KEY (workspace_id, offer_id) REFERENCES commercial_offers(workspace_id, id)
);
CREATE INDEX commercial_agreements_offer_idx ON commercial_agreements(workspace_id, offer_id);
CREATE TABLE commercial_changes (
 id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
 workspace_id uuid NOT NULL,
 project_id uuid NOT NULL,
 approved_on date NOT NULL,
 reference text NOT NULL,
 description text NOT NULL,
 amount_delta_cents bigint NOT NULL,
 minutes_delta bigint NOT NULL,
 rate_cents bigint CHECK (rate_cents > 0),
 effective_on date,
 actor_id uuid NOT NULL,
 recorded_at timestamptz NOT NULL DEFAULT now(),
 CHECK ((rate_cents IS NULL) = (effective_on IS NULL)),
 FOREIGN KEY(workspace_id, project_id) REFERENCES commercial_agreements(workspace_id, project_id) ON DELETE CASCADE,
 UNIQUE(project_id,effective_on)
);
CREATE INDEX commercial_changes_project_idx ON commercial_changes(workspace_id,project_id,id);
