CREATE TYPE clash_phase AS ENUM (
    'open', 'locking', 'reopening', 'locked', 'playing', 'settling', 'finished', 'cancelling', 'cancelled'
);

CREATE TYPE cancel_reason AS ENUM ('organiser_left', 'match_lost', 'planet_refused', 'operator', 'switched_off');

-- A clash, from its opening to its end. Its id is the minigame's match id and planet's transfer id.
CREATE TABLE clashes (
    clash_id       uuid          PRIMARY KEY,
    version        bigint        NOT NULL CHECK (version > 0),
    organiser_id   uuid          NOT NULL,
    board          text          NOT NULL CHECK (board <> ''),
    province_id    integer       NOT NULL CHECK (province_id >= 0),
    centre_tile_id integer       NOT NULL CHECK (centre_tile_id > 0),
    team_size      integer       NOT NULL CHECK (team_size > 0),
    phase          clash_phase   NOT NULL,
    round          integer       NOT NULL CHECK (round >= 0),
    opened_at      timestamptz   NOT NULL,
    -- Set once every bet is locked: the clash counts in the day's free clashes from then, unless cancelled.
    locked_at      timestamptz,
    starts_at      timestamptz,
    ended_at       timestamptz,
    cancel_reason  cancel_reason,
    -- Cancelled while its match might play: the minigame is told to stop it before the bets unlock.
    stop_match     boolean       NOT NULL DEFAULT false,
    -- The minigame's countries, first to last.
    ranking        text[]        NOT NULL DEFAULT '{}',
    CHECK ((phase IN ('finished', 'cancelled')) = (ended_at IS NOT NULL)),
    CHECK ((cancel_reason IS NOT NULL) = (phase IN ('cancelling', 'cancelled'))),
    CHECK (NOT stop_match OR phase = 'cancelling')
);

CREATE INDEX clashes_driven ON clashes (opened_at)
    WHERE phase IN ('locking', 'reopening', 'locked', 'playing', 'settling', 'cancelling');
CREATE INDEX clashes_ended_at ON clashes (ended_at) WHERE ended_at IS NOT NULL;
CREATE INDEX clashes_organiser_locked_at ON clashes (organiser_id, locked_at) WHERE locked_at IS NOT NULL;

-- A clash's players in the order they came. waiting is true while the clash is not over: an account waits or plays in
-- one clash at a time. stake is the tiles its bet would lock, picked when the bet was set and again at the lock, for
-- the page to paint: fewer than count when the player held fewer, then short. level is the player's when it sat, for
-- the page's badge.
CREATE TABLE players (
    clash_id          uuid    NOT NULL REFERENCES clashes ON DELETE CASCADE,
    account_id        uuid    NOT NULL,
    seat              integer NOT NULL CHECK (seat >= 0),
    country_id        text    NOT NULL CHECK (country_id <> ''),
    level             integer NOT NULL CHECK (level >= 0),
    epicentre_tile_id integer NOT NULL CHECK (epicentre_tile_id >= 0),
    count             integer NOT NULL CHECK (count BETWEEN 0 AND 1000),
    stake             integer[] NOT NULL CHECK (cardinality(stake) <= count),
    ready             boolean NOT NULL,
    short             boolean NOT NULL,
    waiting           boolean NOT NULL,
    PRIMARY KEY (clash_id, account_id),
    UNIQUE (clash_id, seat)
);

CREATE UNIQUE INDEX players_one_clash ON players (account_id) WHERE waiting;
CREATE INDEX players_account ON players (account_id);

-- The players an organiser kicked: none comes back into that clash.
CREATE TABLE kicks (
    clash_id   uuid NOT NULL REFERENCES clashes ON DELETE CASCADE,
    account_id uuid NOT NULL,
    PRIMARY KEY (clash_id, account_id)
);

-- Each bet's lock, per lock round, kept before planet is asked: a lock planet made is given back even when its answer
-- was lost.
CREATE TABLE bet_locks (
    lock_id    uuid      PRIMARY KEY,
    clash_id   uuid      NOT NULL REFERENCES clashes ON DELETE CASCADE,
    account_id uuid      NOT NULL,
    round      integer   NOT NULL CHECK (round > 0),
    tiles      integer[] NOT NULL,
    locked     boolean   NOT NULL,
    freed      boolean   NOT NULL
);

-- A lock planet refused, its tiles changed hands since the pick, is freed and picked again in the same round.
CREATE UNIQUE INDEX bet_locks_one_held ON bet_locks (clash_id, account_id, round) WHERE NOT freed;

-- The tiles each winner takes, planned before planet moves them.
CREATE TABLE awards (
    clash_id   uuid      NOT NULL REFERENCES clashes ON DELETE CASCADE,
    account_id uuid      NOT NULL,
    tiles      integer[] NOT NULL,
    PRIMARY KEY (clash_id, account_id)
);

-- Who gave how many tiles to whom.
CREATE TABLE gifts (
    clash_id        uuid    NOT NULL REFERENCES clashes ON DELETE CASCADE,
    from_account_id uuid    NOT NULL,
    to_account_id   uuid    NOT NULL,
    tiles           integer NOT NULL CHECK (tiles > 0),
    PRIMARY KEY (clash_id, from_account_id, to_account_id)
);

-- The clashes' knobs, one document the operator edits, a clashes.v1.Rules as protojson.
CREATE TABLE rules (
    singleton boolean PRIMARY KEY DEFAULT true CHECK (singleton),
    rules     jsonb   NOT NULL CHECK (jsonb_typeof(rules) = 'object')
);

INSERT INTO rules (rules) VALUES ('{"organiserLevel": 12, "regionSharePercent": 50, "leastRegionTiles": 200,
    "mostBet": 1000, "mostTeamSize": 5, "mostCountries": 4, "freeOrganised": 3, "freeJoined": 10,
    "startDelayMs": 5000}');

-- What the clashes tell on Redis: a clash opened and a clash ended, for the chat's lines.
CREATE TYPE outbox_event AS ENUM ('clashes.v1.ClashOpened', 'clashes.v1.ClashEnded');

CREATE TABLE outbox (
    position bigserial    PRIMARY KEY,
    event    outbox_event NOT NULL,
    payload  bytea        NOT NULL
);
