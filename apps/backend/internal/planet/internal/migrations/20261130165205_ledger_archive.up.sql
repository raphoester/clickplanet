CREATE TABLE ledger_archive_orders (
    reset           text        NOT NULL PRIMARY KEY REFERENCES map_resets (id),
    before_position bigint      NOT NULL CHECK (before_position >= 0),
    ordered_at      timestamptz NOT NULL
);

CREATE TABLE ledger_archive_files (
    from_position   bigint NOT NULL PRIMARY KEY CHECK (from_position >= 0),
    before_position bigint NOT NULL CHECK (before_position > from_position),
    object_key      text   NOT NULL CHECK (object_key <> ''),
    rows            bigint NOT NULL CHECK (rows >= 0)
);
