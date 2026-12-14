DROP TRIGGER prevent_internal_work_order_billing ON commercial_time_entries;
DROP FUNCTION prevent_internal_work_order_billing();
DROP TRIGGER assign_internal_project_work_order ON issue_records;
DROP FUNCTION assign_internal_project_work_order();

-- The ledger and budget revision FKs deliberately stop a downgrade if it
-- would discard a work order that already has recorded movements.
DELETE FROM commercial_work_orders WHERE model = 'internal';
DROP INDEX commercial_work_orders_internal_project_idx;
ALTER TABLE commercial_work_orders
    DROP CONSTRAINT commercial_work_orders_internal_terms_check,
    DROP CONSTRAINT commercial_work_orders_model_check,
    ALTER COLUMN client_id SET NOT NULL,
    ALTER COLUMN amount_cents SET NOT NULL,
    ADD CONSTRAINT commercial_work_orders_model_check CHECK (model IN ('fixed', 'hourly'));
ALTER TABLE projects DROP COLUMN is_internal;
