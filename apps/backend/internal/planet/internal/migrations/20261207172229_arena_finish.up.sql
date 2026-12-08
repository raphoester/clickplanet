-- An arena whose game is over under its rules before the battle's end (arena.endsWhen): once, kept so a boot keeps its
-- map frozen.
CREATE TABLE finished_arenas (
    id          text        PRIMARY KEY CHECK (id <> '' AND length(id) <= 64),
    finished_at timestamptz NOT NULL
);

-- What may not be lost: a finish the gamemaster never hears leaves its battle running on a frozen map.
CREATE TYPE outbox_event AS ENUM ('planet.v1.ArenaFinished');

CREATE TABLE outbox (
    position bigserial    PRIMARY KEY,
    event    outbox_event NOT NULL,
    payload  bytea        NOT NULL
);

-- Every arena plays to its battle's end, unless its set says otherwise.
UPDATE rule_sets SET rules = jsonb_set(rules, '{arena,endsWhen}', '"ARENA_END_TIME"') WHERE name = 'default';
