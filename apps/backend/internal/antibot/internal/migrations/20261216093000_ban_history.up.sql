CREATE TYPE ban_caller AS ENUM ('scope', 'account');

CREATE TYPE ban_change AS ENUM ('given', 'lifted');

CREATE TABLE ban_history (
    id       bigserial   PRIMARY KEY,
    caller   ban_caller  NOT NULL,
    key      text        NOT NULL CHECK (key <> ''),
    at       timestamptz NOT NULL,
    change   ban_change  NOT NULL,
    offence  integer     NOT NULL CHECK (offence >= 0),
    until    timestamptz NOT NULL,
    cause    jsonb       NOT NULL,
    imported boolean     NOT NULL DEFAULT false
);

CREATE INDEX ban_history_key ON ban_history (key, at DESC);

CREATE INDEX ban_history_until ON ban_history (until);
