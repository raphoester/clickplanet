CREATE TABLE wallets (
    account_id uuid   PRIMARY KEY,
    balance    bigint NOT NULL CHECK (balance >= 0)
);

CREATE TYPE mission_kind AS ENUM (
    'take_for', 'take_from', 'take_in', 'take_from_in', 'catch_boxes', 'answer_quizzes', 'bomb_in', 'shield_tiles',
    'fortify_tiles'
);

CREATE TABLE paid_goals (
    account_id uuid         NOT NULL,
    kind       mission_kind NOT NULL,
    goals      bigint       NOT NULL CHECK (goals > 0),
    PRIMARY KEY (account_id, kind)
);

CREATE TYPE entry_source AS ENUM ('missions', 'operator');

CREATE TABLE ledger (
    id               uuid         PRIMARY KEY,
    account_id       uuid         NOT NULL,
    coins            bigint       NOT NULL CHECK (coins <> 0),
    source           entry_source NOT NULL,
    at               timestamptz  NOT NULL,
    operator_account uuid,
    operator_client  text         NOT NULL,
    reason           text         NOT NULL
);

CREATE INDEX ledger_by_account ON ledger (account_id, at DESC);
