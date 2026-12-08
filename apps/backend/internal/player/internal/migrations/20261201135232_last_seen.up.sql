CREATE TABLE last_seen (
    account_id uuid        PRIMARY KEY,
    seen_at    timestamptz NOT NULL
);
