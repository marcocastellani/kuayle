CREATE TABLE commercial_divisions (
 id uuid PRIMARY KEY,
 workspace_id uuid NOT NULL,
 client_id uuid NOT NULL,
 name text NOT NULL CHECK (trim(name) <> ''),
 description text NOT NULL DEFAULT '',
 UNIQUE(workspace_id,client_id,id),
 FOREIGN KEY(workspace_id,client_id) REFERENCES commercial_clients(workspace_id,id) ON DELETE CASCADE
);
CREATE TABLE commercial_contacts (
 id uuid PRIMARY KEY,
 workspace_id uuid NOT NULL,
 client_id uuid NOT NULL,
 division_id uuid,
 first_name text NOT NULL CHECK (trim(first_name) <> ''),
 last_name text NOT NULL CHECK (trim(last_name) <> ''),
 role text NOT NULL DEFAULT '',
 email text NOT NULL DEFAULT '',
 phone text NOT NULL DEFAULT '',
 UNIQUE(workspace_id,client_id,id),
 FOREIGN KEY(workspace_id,client_id) REFERENCES commercial_clients(workspace_id,id) ON DELETE CASCADE,
 FOREIGN KEY(workspace_id,client_id,division_id) REFERENCES commercial_divisions(workspace_id,client_id,id)
);
ALTER TABLE commercial_agreements
 ADD COLUMN division_id uuid REFERENCES commercial_divisions(id),
 ADD COLUMN primary_contact_id uuid REFERENCES commercial_contacts(id),
 ADD COLUMN other_contact_ids uuid[] NOT NULL DEFAULT '{}';
