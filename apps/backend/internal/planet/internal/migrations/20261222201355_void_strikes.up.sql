ALTER TYPE outbox_event ADD VALUE IF NOT EXISTS 'planet.v1.VoidStruck';

CREATE TABLE void_strikes (
    account_id uuid PRIMARY KEY,
    total bigint NOT NULL CHECK (total > 0),
    last_batch uuid NOT NULL,
    last_count bigint NOT NULL CHECK (last_count > 0)
);
