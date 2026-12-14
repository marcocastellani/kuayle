ALTER TABLE projects ADD COLUMN is_internal boolean NOT NULL DEFAULT false;

ALTER TABLE commercial_work_orders
    ALTER COLUMN client_id DROP NOT NULL,
    ALTER COLUMN amount_cents DROP NOT NULL,
    DROP CONSTRAINT commercial_work_orders_model_check,
    ADD CONSTRAINT commercial_work_orders_model_check CHECK (model IN ('fixed', 'hourly', 'internal')),
    ADD CONSTRAINT commercial_work_orders_internal_terms_check CHECK (
        (model = 'internal' AND client_id IS NULL AND offer_id IS NULL AND amount_cents IS NULL AND status = 'active')
        OR (model <> 'internal' AND client_id IS NOT NULL AND amount_cents IS NOT NULL)
    );

CREATE UNIQUE INDEX commercial_work_orders_internal_project_idx
    ON commercial_work_orders (workspace_id, project_id) WHERE model = 'internal';

-- Standard issue creation, sub-issues, and project reassignment all use the
-- same default order when the selected project is internal.
CREATE FUNCTION assign_internal_project_work_order() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
    IF NEW.project_id IS NOT NULL AND NEW.work_order_id IS NULL THEN
        SELECT id INTO NEW.work_order_id
        FROM commercial_work_orders
        WHERE workspace_id=NEW.workspace_id AND project_id=NEW.project_id AND model='internal';
    END IF;
    RETURN NEW;
END $$;

CREATE TRIGGER assign_internal_project_work_order
    BEFORE INSERT OR UPDATE OF project_id ON issue_records
    FOR EACH ROW EXECUTE FUNCTION assign_internal_project_work_order();

-- The ledger is shared with customer work orders. Internal minutes cannot
-- become billed time through any ledger write or transfer.
CREATE FUNCTION prevent_internal_work_order_billing() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
    IF NEW.billed_minutes > 0 AND EXISTS (
        SELECT FROM commercial_work_orders
        WHERE (workspace_id,project_id,id)=(NEW.workspace_id,NEW.project_id,NEW.work_order_id)
          AND model='internal'
    ) THEN
        RAISE EXCEPTION 'An internal work order cannot be billed' USING ERRCODE='23514';
    END IF;
    RETURN NEW;
END $$;

CREATE TRIGGER prevent_internal_work_order_billing
    BEFORE INSERT OR UPDATE OF billed_minutes,work_order_id ON commercial_time_entries
    FOR EACH ROW EXECUTE FUNCTION prevent_internal_work_order_billing();
