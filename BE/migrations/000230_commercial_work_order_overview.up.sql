CREATE TABLE commercial_work_order_documents (
 id uuid PRIMARY KEY,
 workspace_id uuid NOT NULL,
 work_order_id uuid NOT NULL,
 filename text NOT NULL CHECK (length(trim(filename)) BETWEEN 1 AND 240),
 body bytea NOT NULL CHECK (octet_length(body) BETWEEN 1 AND 10485760),
 uploaded_at timestamptz NOT NULL DEFAULT clock_timestamp(),
 FOREIGN KEY (workspace_id,work_order_id) REFERENCES commercial_work_orders(workspace_id,id) ON DELETE CASCADE
);

CREATE INDEX commercial_work_order_documents_order_idx ON commercial_work_order_documents(workspace_id,work_order_id,uploaded_at,id);

CREATE TABLE commercial_work_order_changes (
 id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
 workspace_id uuid NOT NULL,
 work_order_id uuid NOT NULL,
 previous_model text NOT NULL,
 model text NOT NULL,
 previous_amount_cents bigint NOT NULL,
 amount_cents bigint NOT NULL,
 actor_id uuid,
 changed_at timestamptz NOT NULL DEFAULT clock_timestamp(),
 FOREIGN KEY (workspace_id,work_order_id) REFERENCES commercial_work_orders(workspace_id,id) ON DELETE CASCADE
);

CREATE INDEX commercial_work_order_changes_order_idx ON commercial_work_order_changes(workspace_id,work_order_id,id);

CREATE FUNCTION record_work_order_terms_change() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
 INSERT INTO commercial_work_order_changes (
  workspace_id,work_order_id,previous_model,model,previous_amount_cents,amount_cents,actor_id
 )
 VALUES (
  NEW.workspace_id,NEW.id,OLD.model,NEW.model,OLD.amount_cents,NEW.amount_cents,
  NULLIF(current_setting('kuayle.management_actor',true),'')::uuid
 );
 RETURN NEW;
END;
$$;

CREATE TRIGGER record_work_order_terms_change
AFTER UPDATE OF model,amount_cents ON commercial_work_orders
FOR EACH ROW
WHEN ((NEW.model,NEW.amount_cents) IS DISTINCT FROM (OLD.model,OLD.amount_cents))
EXECUTE FUNCTION record_work_order_terms_change();
