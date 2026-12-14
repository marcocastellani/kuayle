CREATE OR REPLACE FUNCTION preserve_commercial_document_scope() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
 IF OLD.team_id IS NOT NULL THEN
  INSERT INTO commercial_document_team_history(workspace_id,offer_id,team_id)
  SELECT a.workspace_id,a.offer_id,OLD.team_id
  FROM commercial_agreements a
  JOIN commercial_offers o ON (o.workspace_id,o.id)=(a.workspace_id,a.offer_id)
  JOIN workspaces w ON w.id=a.workspace_id
  WHERE a.project_id=OLD.id
  ON CONFLICT DO NOTHING;
 END IF;
 RETURN OLD;
END;
$$;
DROP TRIGGER capture_work_order_document_scope ON commercial_work_orders;
DROP FUNCTION preserve_work_order_document_scope();
DROP TABLE commercial_work_order_sequences;
DROP TABLE commercial_work_orders;
ALTER TABLE commercial_offers DROP CONSTRAINT commercial_offers_workspace_id_client_id_id_key;
