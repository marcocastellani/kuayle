ALTER TABLE commercial_changes DROP COLUMN request_id;
DROP TRIGGER capture_commercial_document_scope ON projects;
DROP FUNCTION preserve_commercial_document_scope();
DROP TABLE commercial_document_team_history;
