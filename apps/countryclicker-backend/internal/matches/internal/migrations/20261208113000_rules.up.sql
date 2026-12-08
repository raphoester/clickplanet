CREATE TYPE bot_difficulty AS ENUM ('easy', 'normal', 'hard');

-- The knobs a new room reads, edited by hand in SQL: one row, the set in force.
CREATE TABLE rules (
    name              text           PRIMARY KEY CHECK (name = 'default'),
    seats             integer        NOT NULL CHECK (seats > 0),
    seats_per_nation  integer        NOT NULL CHECK (seats_per_nation > 0),
    match_length      interval       NOT NULL CHECK (match_length > interval '0'),
    countdown         interval       NOT NULL CHECK (countdown >= interval '0'),
    -- An anti-script cap on each guest's clicks: a bucket that refills this fast, and holds click_burst.
    clicks_per_second real           NOT NULL CHECK (clicks_per_second > 0),
    click_burst       integer        NOT NULL CHECK (click_burst > 0),
    bot_difficulty    bot_difficulty NOT NULL,
    CHECK (seats % seats_per_nation = 0 AND seats / seats_per_nation >= 2)
);

INSERT INTO rules (name, seats, seats_per_nation, match_length, countdown, clicks_per_second, click_burst, bot_difficulty)
VALUES ('default', 12, 3, interval '10 minutes', interval '60 seconds', 4, 8, 'normal');
