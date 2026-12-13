CREATE TYPE minigame AS ENUM ('planes');

CREATE TABLE matches (
    match_id    uuid        PRIMARY KEY,
    minigame    minigame    NOT NULL,
    board       text        NOT NULL,
    province_id integer     NOT NULL,
    seed        bigint      NOT NULL,
    started_at  timestamptz NOT NULL,
    ended_at    timestamptz NOT NULL
);

CREATE TABLE standings (
    match_id   uuid     NOT NULL REFERENCES matches (match_id) ON DELETE CASCADE,
    place      smallint NOT NULL,
    country_id text     NOT NULL,
    tiles      integer  NOT NULL,
    kills      integer  NOT NULL,
    deaths     integer  NOT NULL,
    forfeited  boolean  NOT NULL,
    PRIMARY KEY (match_id, place),
    UNIQUE (match_id, country_id)
);
