CREATE TYPE room_phase AS ENUM ('countdown', 'playing');

-- The rooms still to play, kept every few seconds: a deploy pauses them, the next boot resumes them.
CREATE TABLE rooms (
    id                uuid           PRIMARY KEY,
    board             text           NOT NULL,
    phase             room_phase     NOT NULL,
    -- To the countdown's end, or to the match's: the clock pauses while the server is down.
    time_left         interval       NOT NULL CHECK (time_left >= interval '0'),
    version           bigint         NOT NULL CHECK (version >= 0),
    seats             integer        NOT NULL,
    seats_per_nation  integer        NOT NULL,
    match_length      interval       NOT NULL,
    countdown         interval       NOT NULL,
    clicks_per_second real           NOT NULL,
    click_burst       integer        NOT NULL,
    bot_difficulty    bot_difficulty NOT NULL,
    kept_at           timestamptz    NOT NULL
);

CREATE TABLE nations (
    room    uuid     NOT NULL REFERENCES rooms ON DELETE CASCADE,
    nation  smallint NOT NULL,
    flag    text     NOT NULL,
    capital integer  NOT NULL,
    PRIMARY KEY (room, nation)
);

CREATE TABLE players (
    room   uuid     NOT NULL REFERENCES rooms ON DELETE CASCADE,
    seat   smallint NOT NULL,
    name   text     NOT NULL,
    nation smallint NOT NULL,
    guest  uuid     NOT NULL,
    takes  integer  NOT NULL,
    clicks real     NOT NULL,
    PRIMARY KEY (room, seat)
);

CREATE TABLE bots (
    room   uuid     NOT NULL REFERENCES rooms ON DELETE CASCADE,
    seat   smallint NOT NULL,
    name   text     NOT NULL,
    nation smallint NOT NULL,
    takes  integer  NOT NULL,
    wait   interval NOT NULL,
    PRIMARY KEY (room, seat)
);

CREATE TABLE tiles (
    room uuid     NOT NULL REFERENCES rooms ON DELETE CASCADE,
    tile integer  NOT NULL,
    seat smallint NOT NULL,
    PRIMARY KEY (room, tile)
);
