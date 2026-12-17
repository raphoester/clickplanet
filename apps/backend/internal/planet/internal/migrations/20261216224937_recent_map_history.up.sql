CREATE TABLE recent_map_history (
    singleton boolean PRIMARY KEY DEFAULT true CHECK (singleton),
    until_at timestamptz NOT NULL,
    forgotten bigint NOT NULL,
    resets bigint NOT NULL,
    reset_at timestamptz NOT NULL,
    board smallint NOT NULL,
    started_at timestamptz NOT NULL,
    before_position bigint NOT NULL CHECK (before_position >= 0),
    erasure bytea NOT NULL,
    answer bytea NOT NULL
);
