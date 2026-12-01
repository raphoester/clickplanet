CREATE TYPE move_offer_state AS ENUM ('waiting', 'moved', 'kept', 'empty');

CREATE TABLE move_offers (
    account_id uuid             NOT NULL,
    flag       text             NOT NULL CHECK (flag <> ''),
    state      move_offer_state NOT NULL,
    decided_at timestamptz      NOT NULL,
    PRIMARY KEY (account_id, flag)
);

CREATE INDEX move_offers_waiting ON move_offers (account_id, decided_at) WHERE state = 'waiting';
