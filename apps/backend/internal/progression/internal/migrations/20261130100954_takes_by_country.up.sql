CREATE TABLE takes_by_country (
    account_id    uuid   NOT NULL,
    country       text   NOT NULL,
    taken_for     bigint NOT NULL,
    taken_against bigint NOT NULL,
    PRIMARY KEY (account_id, country)
);

CREATE TABLE takes_by_country_bounds (
    account_id   uuid PRIMARY KEY,
    heard_from   bigint CHECK (heard_from >= 0),
    ledger_below bigint CHECK (ledger_below >= 0)
);

CREATE TABLE takes_by_country_takes (
    account_id  uuid        NOT NULL,
    position    bigint      NOT NULL CHECK (position >= 0),
    first_index bigint      NOT NULL CHECK (first_index >= 0),
    taken_at    timestamptz NOT NULL,
    PRIMARY KEY (account_id, position, first_index)
);

CREATE TABLE takes_by_country_forgotten (
    account_id uuid   NOT NULL,
    position   bigint NOT NULL CHECK (position >= 0),
    PRIMARY KEY (account_id, position)
);
