CREATE TYPE lobby_phase AS ENUM (
    'open', 'locking', 'reopening', 'locked', 'playing', 'settling', 'finished', 'cancelling', 'cancelled'
);

CREATE TYPE cancel_reason AS ENUM ('organiser_left', 'match_lost', 'planet_refused', 'operator', 'switched_off');

-- A lobby, from its opening to its end. Its id is the minigame's match id and planet's transfer id.
CREATE TABLE lobbies (
    lobby_id       uuid          PRIMARY KEY,
    version        bigint        NOT NULL CHECK (version > 0),
    organiser_id   uuid          NOT NULL,
    board          text          NOT NULL CHECK (board <> ''),
    province_id    integer       NOT NULL CHECK (province_id >= 0),
    centre_tile_id integer       NOT NULL CHECK (centre_tile_id > 0),
    team_size      integer       NOT NULL CHECK (team_size > 0),
    phase          lobby_phase   NOT NULL,
    round          integer       NOT NULL CHECK (round >= 0),
    opened_at      timestamptz   NOT NULL,
    -- Set once every bet is locked: the battle counts in the day's free battles from then, unless cancelled.
    locked_at      timestamptz,
    starts_at      timestamptz,
    ended_at       timestamptz,
    cancel_reason  cancel_reason,
    -- The minigame's countries, first to last.
    ranking        text[]        NOT NULL DEFAULT '{}',
    CHECK ((phase IN ('finished', 'cancelled')) = (ended_at IS NOT NULL)),
    CHECK ((cancel_reason IS NOT NULL) = (phase IN ('cancelling', 'cancelled')))
);

CREATE INDEX lobbies_driven ON lobbies (opened_at)
    WHERE phase IN ('locking', 'reopening', 'locked', 'playing', 'settling', 'cancelling');
CREATE INDEX lobbies_ended_at ON lobbies (ended_at) WHERE ended_at IS NOT NULL;
CREATE INDEX lobbies_organiser_locked_at ON lobbies (organiser_id, locked_at) WHERE locked_at IS NOT NULL;

-- A lobby's players in the order they came. waiting is true while the lobby is not over: an account waits or plays in
-- one lobby at a time.
CREATE TABLE players (
    lobby_id          uuid    NOT NULL REFERENCES lobbies ON DELETE CASCADE,
    account_id        uuid    NOT NULL,
    seat              integer NOT NULL CHECK (seat >= 0),
    country_id        text    NOT NULL CHECK (country_id <> ''),
    epicentre_tile_id integer NOT NULL CHECK (epicentre_tile_id >= 0),
    count             integer NOT NULL CHECK (count BETWEEN 0 AND 1000),
    ready             boolean NOT NULL,
    short             boolean NOT NULL,
    waiting           boolean NOT NULL,
    PRIMARY KEY (lobby_id, account_id),
    UNIQUE (lobby_id, seat)
);

CREATE UNIQUE INDEX players_one_lobby ON players (account_id) WHERE waiting;
CREATE INDEX players_account ON players (account_id);

-- The players an organiser kicked: none comes back into that lobby.
CREATE TABLE kicks (
    lobby_id   uuid NOT NULL REFERENCES lobbies ON DELETE CASCADE,
    account_id uuid NOT NULL,
    PRIMARY KEY (lobby_id, account_id)
);

-- Each bet's lock, per lock round, kept before planet is asked: a lock planet made is given back even when its answer
-- was lost.
CREATE TABLE bet_locks (
    lock_id    uuid      PRIMARY KEY,
    lobby_id   uuid      NOT NULL REFERENCES lobbies ON DELETE CASCADE,
    account_id uuid      NOT NULL,
    round      integer   NOT NULL CHECK (round > 0),
    tiles      integer[] NOT NULL,
    locked     boolean   NOT NULL,
    freed      boolean   NOT NULL
);

-- A lock planet refused, its tiles changed hands since the pick, is freed and picked again in the same round.
CREATE UNIQUE INDEX bet_locks_one_held ON bet_locks (lobby_id, account_id, round) WHERE NOT freed;

-- The tiles each winner takes, planned before planet moves them.
CREATE TABLE awards (
    lobby_id   uuid      NOT NULL REFERENCES lobbies ON DELETE CASCADE,
    account_id uuid      NOT NULL,
    tiles      integer[] NOT NULL,
    PRIMARY KEY (lobby_id, account_id)
);

-- Who gave how many tiles to whom.
CREATE TABLE gifts (
    lobby_id        uuid    NOT NULL REFERENCES lobbies ON DELETE CASCADE,
    from_account_id uuid    NOT NULL,
    to_account_id   uuid    NOT NULL,
    tiles           integer NOT NULL CHECK (tiles > 0),
    PRIMARY KEY (lobby_id, from_account_id, to_account_id)
);

-- The battles' knobs, one document the operator edits, a lobbies.v1.Rules as protojson.
CREATE TABLE rules (
    singleton boolean PRIMARY KEY DEFAULT true CHECK (singleton),
    rules     jsonb   NOT NULL CHECK (jsonb_typeof(rules) = 'object')
);

INSERT INTO rules (rules) VALUES ('{"organiserLevel": 12, "regionSharePercent": 50, "leastRegionTiles": 200,
    "mostBet": 1000, "mostTeamSize": 5, "mostCountries": 4, "freeOrganised": 3, "freeJoined": 10,
    "startDelayMs": 5000}');

-- What the lobbies tell on Redis: a lobby opened and a battle ended, for the chat's lines.
CREATE TYPE outbox_event AS ENUM ('lobbies.v1.LobbyCreated', 'lobbies.v1.BattleEnded');

CREATE TABLE outbox (
    position bigserial    PRIMARY KEY,
    event    outbox_event NOT NULL,
    payload  bytea        NOT NULL
);
