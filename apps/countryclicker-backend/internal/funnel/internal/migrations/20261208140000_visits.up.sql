CREATE TABLE arrivals (
    id       bigserial PRIMARY KEY,
    guest    uuid        NOT NULL,
    at       timestamptz NOT NULL,
    host     text        NOT NULL,
    source   text        NOT NULL,
    referrer text        NOT NULL,
    -- The guest's first arrival.
    first    boolean     NOT NULL
);

CREATE INDEX arrivals_guest ON arrivals (guest, at);
CREATE INDEX arrivals_at ON arrivals (at);

CREATE TABLE beats (
    guest uuid        NOT NULL,
    at    timestamptz NOT NULL
);

CREATE INDEX beats_guest ON beats (guest, at);
CREATE INDEX beats_at ON beats (at);

CREATE TYPE step AS ENUM ('first_click', 'ten_clicks', 'match_started', 'match_finished');

-- A guest's steps in one match: each once.
CREATE TABLE steps (
    guest    uuid        NOT NULL,
    step     step        NOT NULL,
    match_id uuid        NOT NULL,
    at       timestamptz NOT NULL,
    PRIMARY KEY (guest, step, match_id)
);

CREATE INDEX steps_at ON steps (at);
