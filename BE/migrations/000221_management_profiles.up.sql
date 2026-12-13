CREATE TABLE management_profiles (
    workspace_id uuid NOT NULL,
    user_id uuid NOT NULL,
    profile text NOT NULL,
    project_id uuid,
    FOREIGN KEY (workspace_id,user_id) REFERENCES workspace_members ON DELETE CASCADE,
    FOREIGN KEY (workspace_id,project_id) REFERENCES projects(workspace_id,id) ON DELETE CASCADE,
    UNIQUE NULLS NOT DISTINCT (workspace_id,user_id,profile,project_id),
    CHECK ((project_id IS NOT NULL AND profile IN ('pm','account')) OR
           (project_id IS NULL AND profile IN ('timesheets','personnel','commercial','send','confirm','backoffice','direction')))
);

-- Keep identifiers after the member or project is removed.
CREATE TABLE management_history (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    workspace_id uuid NOT NULL REFERENCES workspaces ON DELETE CASCADE,
    user_id uuid NOT NULL,
    profile text NOT NULL,
    project_id uuid,
    actor_id uuid,
    granted boolean NOT NULL,
    changed_at timestamptz NOT NULL DEFAULT clock_timestamp()
);
CREATE INDEX management_history_workspace ON management_history(workspace_id,id);

CREATE FUNCTION record_management_change() RETURNS trigger LANGUAGE plpgsql AS $$
DECLARE item management_profiles;
BEGIN
    IF TG_OP='INSERT' THEN item := NEW; ELSE item := OLD; END IF;
    INSERT INTO management_history(workspace_id,user_id,profile,project_id,actor_id,granted)
    SELECT item.workspace_id,item.user_id,item.profile,item.project_id,
        nullif(current_setting('kuayle.management_actor',true),'')::uuid,TG_OP='INSERT'
    WHERE EXISTS (SELECT FROM workspaces WHERE id=item.workspace_id);
    RETURN NULL;
END $$;
CREATE TRIGGER management_change AFTER INSERT OR DELETE ON management_profiles
    FOR EACH ROW EXECUTE FUNCTION record_management_change();

CREATE FUNCTION clear_guest_profiles() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
    DELETE FROM management_profiles WHERE workspace_id=NEW.workspace_id AND user_id=NEW.user_id;
    RETURN NULL;
END $$;
CREATE TRIGGER clear_guest_profiles AFTER UPDATE ON workspace_members
    FOR EACH ROW WHEN (NEW.role_key='guest' AND OLD.role_key<>'guest')
    EXECUTE FUNCTION clear_guest_profiles();
