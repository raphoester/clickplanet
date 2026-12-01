-- The accounts that said no to the marketing emails, one row each: no row means in, the accounts from before this
-- table too. Auth and player never hear of it.
CREATE TABLE optouts (
    account_id   uuid        PRIMARY KEY,
    opted_out_at timestamptz NOT NULL
);

-- The key of each account's Unsubscribe link: random, one per account, drawn the first time a mail needs it, and
-- never expiring. The link names no account: the key is the proof.
CREATE TABLE keys (
    account_id uuid        PRIMARY KEY,
    key        text        NOT NULL UNIQUE CHECK (key ~ '^[0-9a-f]{32}$'),
    drawn_at   timestamptz NOT NULL
);

-- The latest of the leaving and the return player told of an account, by the time each was decided at: a player who
-- asked its account deleted gets no marketing mail.
CREATE TABLE departures (
    account_id uuid        PRIMARY KEY,
    leaving    boolean     NOT NULL,
    decided_at timestamptz NOT NULL
);
