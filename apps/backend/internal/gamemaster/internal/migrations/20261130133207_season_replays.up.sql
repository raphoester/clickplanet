CREATE TYPE replay_part AS ENUM ('season', 'finale');

CREATE TABLE season_replays (
    season     bigint      NOT NULL REFERENCES seasons (number),
    part       replay_part NOT NULL,
    object_key text        NOT NULL CHECK (object_key <> ''),
    PRIMARY KEY (season, part)
);
