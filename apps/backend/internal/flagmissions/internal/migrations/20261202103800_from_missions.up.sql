-- The flags' missions were the missions module's until 2026-12-02: their days, their missions and the numbers they are
-- drawn with move here, rows, indexes and constraints with them, so nothing is copied and nothing is lost. A database
-- with no missions schema, as a test's, makes them.
DO $$
DECLARE
    moved text;
BEGIN
    IF to_regtype('missions.flag_mission_kind') IS NOT NULL THEN
        EXECUTE format('ALTER TYPE missions.flag_mission_kind SET SCHEMA %I', current_schema());
    END IF;
    FOREACH moved IN ARRAY ARRAY['flag_days', 'flag_missions', 'rules'] LOOP
        IF to_regclass('missions.' || moved) IS NOT NULL THEN
            EXECUTE format('ALTER TABLE missions.%I SET SCHEMA %I', moved, current_schema());
        END IF;
    END LOOP;
END $$;

DO $$
BEGIN
    CREATE TYPE flag_mission_kind AS ENUM ('take_in', 'break_shields');
EXCEPTION WHEN duplicate_object THEN NULL;
END $$;

-- What all the players of a flag did in a day: what sizes the next day's goal, and the ledger marks of what counted.
-- takes_from_flags is NULL for a day counted before the count existed (2026-11-30).
CREATE TABLE IF NOT EXISTS flag_days (
    day                         text    NOT NULL CHECK (day <> ''),
    flag                        text    NOT NULL CHECK (flag <> ''),
    takes                       bigint  NOT NULL CHECK (takes >= 0),
    counted_takes_below         bigint  NOT NULL CHECK (counted_takes_below >= 0),
    counted_takes_below_index   integer NOT NULL CHECK (counted_takes_below_index >= 0),
    strikes                     bigint  NOT NULL CHECK (strikes >= 0),
    counted_strikes_below       bigint  NOT NULL CHECK (counted_strikes_below >= 0),
    counted_strikes_below_index integer NOT NULL CHECK (counted_strikes_below_index >= 0),
    takes_from_flags            bigint  CHECK (takes_from_flags >= 0),
    PRIMARY KEY (day, flag)
);

-- A flag's mission of the day. A day with no mission has no row.
CREATE TABLE IF NOT EXISTS flag_missions (
    day        text              NOT NULL,
    flag       text              NOT NULL,
    mission_id uuid              NOT NULL UNIQUE,
    kind       flag_mission_kind NOT NULL,
    payload    jsonb             NOT NULL CHECK (jsonb_typeof(payload) = 'object'),
    points     integer           NOT NULL CHECK (points > 0),
    progress   integer           NOT NULL CHECK (progress >= 0),
    done       boolean           NOT NULL,
    PRIMARY KEY (day, flag),
    FOREIGN KEY (day, flag) REFERENCES flag_days ON DELETE CASCADE
);

-- The numbers a flag's mission is drawn with, one document the operator edits, a flagmissions.v1.Rules as protojson.
CREATE TABLE IF NOT EXISTS rules (
    singleton boolean PRIMARY KEY DEFAULT true CHECK (singleton),
    rules     jsonb   NOT NULL CHECK (jsonb_typeof(rules) = 'object')
);

-- The document was missions.v1.Rules, which held them under "flagMissions".
UPDATE rules SET rules = rules -> 'flagMissions' WHERE rules ? 'flagMissions';

INSERT INTO rules (rules) VALUES
    ('{"goalPercent": 30, "leastGoal": 250, "mostGoal": 5000, "fewestPoints": 3, "mostPoints": 10}')
ON CONFLICT (singleton) DO NOTHING;

-- Each day the gamemaster told, which a flag's day names by its round id. The missions module keeps its own for its
-- players' missions until they leave the days: each day it kept is copied, and the next told ones heard here.
CREATE TABLE days (
    day_id    text        PRIMARY KEY CHECK (day_id <> ''),
    book_id   text        NOT NULL CHECK (book_id <> ''),
    season    integer     NOT NULL CHECK (season >= 0),
    number    integer     NOT NULL CHECK (number > 0),
    starts_at timestamptz NOT NULL,
    ends_at   timestamptz NOT NULL CHECK (ends_at > starts_at),
    UNIQUE (season, number)
);

DO $$
BEGIN
    IF to_regclass('missions.mission_days') IS NOT NULL THEN
        INSERT INTO days (day_id, book_id, season, number, starts_at, ends_at)
        SELECT day_id, book_id, season, number, starts_at, ends_at FROM missions.mission_days;
    END IF;
END $$;
