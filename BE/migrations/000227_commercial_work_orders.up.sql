ALTER TABLE commercial_offers ADD UNIQUE (workspace_id, client_id, id);

CREATE TABLE commercial_work_orders (
 id uuid PRIMARY KEY,
 workspace_id uuid NOT NULL,
 project_id uuid NOT NULL,
 client_id uuid NOT NULL,
 offer_id uuid,
 code text NOT NULL CHECK (length(trim(code)) BETWEEN 1 AND 100),
 description text NOT NULL CHECK (length(trim(description)) BETWEEN 1 AND 4000),
 starts_on date,
 due_on date,
 model text NOT NULL CHECK (model IN ('fixed', 'hourly')),
 amount_cents bigint NOT NULL CHECK (amount_cents > 0),
 budget_minutes bigint CHECK (budget_minutes >= 0),
 status text NOT NULL DEFAULT 'draft' CHECK (status IN ('draft', 'active', 'suspended', 'closed')),
 CHECK (starts_on IS NULL OR due_on IS NULL OR starts_on <= due_on),
 UNIQUE (workspace_id, id),
 UNIQUE (workspace_id, project_id, id),
 FOREIGN KEY (workspace_id, project_id) REFERENCES projects(workspace_id, id) ON DELETE CASCADE,
 FOREIGN KEY (workspace_id, client_id) REFERENCES commercial_clients(workspace_id, id),
 FOREIGN KEY (workspace_id, client_id, offer_id) REFERENCES commercial_offers(workspace_id, client_id, id)
);

CREATE UNIQUE INDEX commercial_work_orders_code_idx ON commercial_work_orders(workspace_id, lower(code));
CREATE INDEX commercial_work_orders_client_idx ON commercial_work_orders(workspace_id, client_id);
CREATE INDEX commercial_work_orders_offer_idx ON commercial_work_orders(workspace_id, offer_id) WHERE offer_id IS NOT NULL;

CREATE TABLE commercial_work_order_sequences (
 workspace_id uuid NOT NULL REFERENCES workspaces(id) ON DELETE CASCADE,
 year integer NOT NULL,
 last_number bigint NOT NULL CHECK (last_number > 0),
 PRIMARY KEY (workspace_id, year)
);

CREATE OR REPLACE FUNCTION preserve_commercial_document_scope() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
 IF OLD.team_id IS NOT NULL THEN
  INSERT INTO commercial_document_team_history(workspace_id,offer_id,team_id)
  SELECT link.workspace_id,link.offer_id,OLD.team_id
  FROM (
   SELECT workspace_id,offer_id FROM commercial_agreements WHERE project_id=OLD.id
   UNION
   SELECT workspace_id,offer_id FROM commercial_work_orders WHERE project_id=OLD.id AND offer_id IS NOT NULL
  ) link
  JOIN workspaces w ON w.id=link.workspace_id
  ON CONFLICT DO NOTHING;
 END IF;
 RETURN OLD;
END;
$$;

CREATE FUNCTION preserve_work_order_document_scope() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
 IF OLD.offer_id IS NOT NULL AND (TG_OP = 'DELETE' OR NEW.offer_id IS DISTINCT FROM OLD.offer_id) THEN
  INSERT INTO commercial_document_team_history(workspace_id,offer_id,team_id)
  SELECT OLD.workspace_id,OLD.offer_id,p.team_id
  FROM projects p
  JOIN workspaces w ON w.id=p.workspace_id
  WHERE (p.workspace_id,p.id)=(OLD.workspace_id,OLD.project_id)
    AND p.team_id IS NOT NULL
    AND EXISTS (SELECT FROM commercial_documents d WHERE (d.workspace_id,d.offer_id)=(OLD.workspace_id,OLD.offer_id))
  ON CONFLICT DO NOTHING;
 END IF;
 RETURN OLD;
END;
$$;

CREATE TRIGGER capture_work_order_document_scope
AFTER DELETE OR UPDATE OF offer_id ON commercial_work_orders
FOR EACH ROW EXECUTE FUNCTION preserve_work_order_document_scope();
