ALTER TABLE commercial_work_orders
    ADD COLUMN cost_cents bigint CHECK (cost_cents >= 0),
    ADD COLUMN billing_status text NOT NULL DEFAULT 'unbilled'
        CHECK (billing_status IN ('unbilled', 'partially_billed', 'billed'));
