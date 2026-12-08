CREATE TYPE push_ask_step AS ENUM ('shown', 'yes', 'no');

CREATE TYPE device AS ENUM ('android', 'iphone', 'desktop', 'other');

CREATE TABLE push_asks (
    id         uuid          PRIMARY KEY,
    account_id uuid,
    step       push_ask_step NOT NULL,
    device     device        NOT NULL,
    taken_at   timestamptz   NOT NULL
);

CREATE INDEX push_asks_account_id ON push_asks (account_id);
