CREATE TABLE tile_locks (
    id uuid PRIMARY KEY,
    holder uuid,
    locked_at timestamptz NOT NULL,
    freed_at timestamptz,
    CHECK (holder IS NOT NULL OR freed_at IS NOT NULL)
);

CREATE INDEX tile_locks_open ON tile_locks (id) WHERE freed_at IS NULL;

CREATE TABLE tile_transfers (
    id uuid PRIMARY KEY,
    moved integer NOT NULL CHECK (moved >= 0),
    transferred_at timestamptz NOT NULL
);
