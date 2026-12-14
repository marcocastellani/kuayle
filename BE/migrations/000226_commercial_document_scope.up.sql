-- Keep the scope of a removed project for files that may still mention it.
CREATE TABLE commercial_document_team_history (
 workspace_id uuid NOT NULL,
 offer_id uuid NOT NULL,
 team_id uuid NOT NULL,
 PRIMARY KEY (workspace_id,offer_id,team_id),
 FOREIGN KEY (workspace_id,offer_id) REFERENCES commercial_offers(workspace_id,id) ON DELETE CASCADE
);

CREATE FUNCTION preserve_commercial_document_scope() RETURNS trigger LANGUAGE plpgsql AS $$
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

CREATE TRIGGER capture_commercial_document_scope
BEFORE DELETE ON projects
FOR EACH ROW EXECUTE FUNCTION preserve_commercial_document_scope();

ALTER TABLE commercial_changes ADD COLUMN request_id uuid, ADD UNIQUE(project_id, request_id);
