-- The board each match started on (match_started's match): the room's map size, which its owner may change.
CREATE TABLE match_boards (
    match_id uuid PRIMARY KEY,
    board    text        NOT NULL,
    at       timestamptz NOT NULL
);
