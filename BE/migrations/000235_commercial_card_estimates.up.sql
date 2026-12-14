CREATE TABLE commercial_card_estimates (
    issue_id uuid PRIMARY KEY REFERENCES issue_records (id) ON DELETE CASCADE,
    estimate_minutes bigint NOT NULL CHECK (estimate_minutes >= 0)
);
