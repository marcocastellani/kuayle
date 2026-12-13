CREATE TABLE commercial_clients (
 id uuid PRIMARY KEY, workspace_id uuid NOT NULL REFERENCES workspaces(id) ON DELETE CASCADE,
 name text NOT NULL CHECK (length(trim(name)) > 0), active boolean NOT NULL DEFAULT true,
 code text, vat_number text, notes text
);
CREATE INDEX commercial_clients_workspace_idx ON commercial_clients(workspace_id);
