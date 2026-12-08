CREATE TABLE guests (
    id         uuid        PRIMARY KEY,
    -- sha256 of the token the page keeps: a leaked table names no session.
    token_hash bytea       NOT NULL UNIQUE,
    name       text        NOT NULL,
    created_at timestamptz NOT NULL
);
