CREATE TYPE stake_state AS ENUM ('open', 'released', 'settled', 'voided');

CREATE TABLE stakes (
    id uuid PRIMARY KEY,
    state stake_state NOT NULL,
    winner text NOT NULL,
    moved integer NOT NULL CHECK (moved >= 0),
    changed_at timestamptz NOT NULL
);

CREATE INDEX stakes_open ON stakes (id) WHERE state = 'open';

CREATE TABLE stake_bets (
    stake uuid NOT NULL REFERENCES stakes (id),
    account uuid NOT NULL,
    epicentre integer NOT NULL CHECK (epicentre > 0),
    tiles integer[] NOT NULL,
    PRIMARY KEY (stake, account)
);
