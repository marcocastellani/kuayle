CREATE TABLE commercial_documents (
 workspace_id uuid NOT NULL,
 offer_id uuid NOT NULL,
 kind text NOT NULL CHECK (kind IN ('offer','order')),
 filename text NOT NULL,
 body bytea NOT NULL CHECK (octet_length(body) BETWEEN 1 AND 10485760),
 PRIMARY KEY (workspace_id,offer_id,kind),
 FOREIGN KEY (workspace_id,offer_id) REFERENCES commercial_offers(workspace_id,id) ON DELETE CASCADE
);
