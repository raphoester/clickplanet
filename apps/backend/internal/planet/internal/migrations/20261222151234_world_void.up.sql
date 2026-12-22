-- Only the persistent world can host an eruption. The payload is the
-- private, versioned engine checkpoint. Claims stay in tiles.
CREATE TABLE world_void (
    map text PRIMARY KEY CHECK (map = 'world'),
    board smallint NOT NULL REFERENCES boards(id),
    state bytea NOT NULL
);
