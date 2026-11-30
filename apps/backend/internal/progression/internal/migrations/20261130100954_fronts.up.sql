CREATE TABLE fronts (
    account_id   uuid PRIMARY KEY,
    ledger_below bigint CHECK (ledger_below >= 0),
    heard_from   bigint CHECK (heard_from >= 0),
    settled      timestamptz
);

CREATE TABLE front_tiles (
    account_id    uuid   NOT NULL,
    country       text   NOT NULL,
    taken_for     bigint NOT NULL,
    taken_against bigint NOT NULL,
    PRIMARY KEY (account_id, country)
);

CREATE TABLE front_takes (
    account_id  uuid        NOT NULL,
    position    bigint      NOT NULL CHECK (position >= 0),
    first_index bigint      NOT NULL CHECK (first_index >= 0),
    taken_at    timestamptz NOT NULL,
    PRIMARY KEY (account_id, position, first_index)
);

CREATE TABLE front_forgotten (
    account_id uuid   NOT NULL,
    position   bigint NOT NULL CHECK (position >= 0),
    PRIMARY KEY (account_id, position)
);
