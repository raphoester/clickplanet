CREATE TYPE revert_state AS ENUM ('waiting', 'running', 'done', 'failed', 'stopped');

CREATE TABLE reverts (
    id          uuid         PRIMARY KEY,
    kind        caller_kind  NOT NULL,
    -- NULL once it names nobody: the account deleted, or the address past the ledger's retention.
    caller      text         CHECK (caller <> ''),
    dry_run     boolean      NOT NULL,
    -- NULL for a call on the console listener, and once the operator's account is deleted.
    operator_id uuid,
    client      text         NOT NULL,
    state       revert_state NOT NULL,
    asked_at    timestamptz  NOT NULL,
    changed_at  timestamptz  NOT NULL,
    touched     integer      NOT NULL CHECK (touched >= 0),
    held        integer      NOT NULL CHECK (held >= 0),
    restored    integer      NOT NULL CHECK (restored >= 0),
    shields     integer      NOT NULL CHECK (shields >= 0)
);

CREATE INDEX reverts_unended ON reverts (asked_at, id) WHERE state IN ('waiting', 'running');
CREATE INDEX reverts_of ON reverts (kind, caller, asked_at DESC);
