-- Loot: the boxes on the map and the four charges they hold (ClickPlanet's spread, enclose, virus and bomb), in tiles
-- and lattice steps, never km. A bomb comes from a box now, not every bomb_every: the timer goes. A blast is a disc of
-- bomb_rings rings (2: 19 tiles) within bomb_range steps (5) of the bomber's land, on every board.
ALTER TABLE rules DROP COLUMN bomb_every;
-- 20261215100000_map_sizes dropped the km-scaled bomb_rings: it comes back in tiles, the same on every board.
ALTER TABLE rules ADD COLUMN bomb_rings integer NOT NULL DEFAULT 2
    CONSTRAINT rules_bomb_rings_steps CHECK (bomb_rings BETWEEN 1 AND 3);
ALTER TABLE rules ALTER COLUMN bomb_rings DROP DEFAULT;
ALTER TABLE rules
    ADD COLUMN box_every         interval NOT NULL DEFAULT interval '5 seconds' CHECK (box_every > interval '0'),
    ADD COLUMN boxes_max         integer  NOT NULL DEFAULT 8 CHECK (boxes_max >= 0),
    ADD COLUMN box_front_share   real     NOT NULL DEFAULT 0.75 CHECK (box_front_share BETWEEN 0 AND 1),
    ADD COLUMN box_spread        integer  NOT NULL DEFAULT 3 CHECK (box_spread >= 0),
    ADD COLUMN box_enclose       integer  NOT NULL DEFAULT 2 CHECK (box_enclose >= 0),
    ADD COLUMN box_virus         integer  NOT NULL DEFAULT 1 CHECK (box_virus >= 0),
    ADD COLUMN box_bomb          integer  NOT NULL DEFAULT 1 CHECK (box_bomb >= 0),
    ADD COLUMN spread_held       integer  NOT NULL DEFAULT 8 CHECK (spread_held >= 0),
    ADD COLUMN spread_per_box    integer  NOT NULL DEFAULT 4 CHECK (spread_per_box >= 1),
    ADD COLUMN spread_rings      integer  NOT NULL DEFAULT 1 CHECK (spread_rings BETWEEN 1 AND 3),
    ADD COLUMN enclose_held      integer  NOT NULL DEFAULT 3 CHECK (enclose_held >= 0),
    ADD COLUMN enclose_per_box   integer  NOT NULL DEFAULT 3 CHECK (enclose_per_box >= 1),
    ADD COLUMN enclose_max_tiles integer  NOT NULL DEFAULT 30 CHECK (enclose_max_tiles >= 1),
    ADD COLUMN virus_held        integer  NOT NULL DEFAULT 1 CHECK (virus_held >= 0),
    ADD COLUMN virus_every       interval NOT NULL DEFAULT interval '10 seconds' CHECK (virus_every > interval '0'),
    ADD COLUMN virus_infections  integer  NOT NULL DEFAULT 32 CHECK (virus_infections >= 1),
    ADD COLUMN bomb_range        integer  NOT NULL DEFAULT 5 CHECK (bomb_range >= 1);
ALTER TABLE rules
    ALTER COLUMN box_every DROP DEFAULT, ALTER COLUMN boxes_max DROP DEFAULT, ALTER COLUMN box_front_share DROP DEFAULT,
    ALTER COLUMN box_spread DROP DEFAULT, ALTER COLUMN box_enclose DROP DEFAULT, ALTER COLUMN box_virus DROP DEFAULT,
    ALTER COLUMN box_bomb DROP DEFAULT, ALTER COLUMN spread_held DROP DEFAULT, ALTER COLUMN spread_per_box DROP DEFAULT,
    ALTER COLUMN spread_rings DROP DEFAULT, ALTER COLUMN enclose_held DROP DEFAULT,
    ALTER COLUMN enclose_per_box DROP DEFAULT, ALTER COLUMN enclose_max_tiles DROP DEFAULT,
    ALTER COLUMN virus_held DROP DEFAULT, ALTER COLUMN virus_every DROP DEFAULT,
    ALTER COLUMN virus_infections DROP DEFAULT, ALTER COLUMN bomb_range DROP DEFAULT;

-- Each match's loot rules, read as its room opened: one row a match, beside its rooms row.
CREATE TABLE room_loot (
    room              uuid     PRIMARY KEY REFERENCES rooms ON DELETE CASCADE,
    box_every         interval NOT NULL,
    boxes_max         integer  NOT NULL,
    box_front_share   real     NOT NULL,
    box_spread        integer  NOT NULL,
    box_enclose       integer  NOT NULL,
    box_virus         integer  NOT NULL,
    box_bomb          integer  NOT NULL,
    spread_held       integer  NOT NULL,
    spread_per_box    integer  NOT NULL,
    spread_rings      integer  NOT NULL,
    enclose_held      integer  NOT NULL,
    enclose_per_box   integer  NOT NULL,
    enclose_max_tiles integer  NOT NULL,
    virus_held        integer  NOT NULL,
    virus_every       interval NOT NULL,
    virus_infections  integer  NOT NULL,
    bombs_held        integer  NOT NULL,
    bomb_range        integer  NOT NULL,
    bomb_rings        integer  NOT NULL
);

-- A room kept before loot plays the defaults from the boot.
INSERT INTO room_loot
SELECT rooms.id, r.box_every, r.boxes_max, r.box_front_share, r.box_spread, r.box_enclose, r.box_virus, r.box_bomb,
       r.spread_held, r.spread_per_box, r.spread_rings, r.enclose_held, r.enclose_per_box, r.enclose_max_tiles,
       r.virus_held, r.virus_every, r.virus_infections, rooms.bombs_held, r.bomb_range, r.bomb_rings
FROM rooms, (SELECT * FROM rules WHERE name = 'default') AS r;

ALTER TABLE rooms DROP COLUMN bomb_every, DROP COLUMN bomb_rings, DROP COLUMN bombs_held;

-- The charges each seat holds, bombs beside them.
ALTER TABLE players
    ADD COLUMN spread_clicks smallint NOT NULL DEFAULT 0 CHECK (spread_clicks >= 0),
    ADD COLUMN enclosures    smallint NOT NULL DEFAULT 0 CHECK (enclosures >= 0),
    ADD COLUMN viruses       smallint NOT NULL DEFAULT 0 CHECK (viruses >= 0);
ALTER TABLE bots
    ADD COLUMN spread_clicks smallint NOT NULL DEFAULT 0 CHECK (spread_clicks >= 0),
    ADD COLUMN enclosures    smallint NOT NULL DEFAULT 0 CHECK (enclosures >= 0),
    ADD COLUMN viruses       smallint NOT NULL DEFAULT 0 CHECK (viruses >= 0);

-- The boxes on a match's map, written whole at each keep.
CREATE TABLE boxes (
    room uuid    NOT NULL REFERENCES rooms ON DELETE CASCADE,
    tile integer NOT NULL,
    PRIMARY KEY (room, tile)
);

-- The live viruses of a match, written whole at each keep: the tiles each infects, and the time to its next spread,
-- which pauses with the match's clock.
CREATE TABLE viruses (
    room       uuid      NOT NULL REFERENCES rooms ON DELETE CASCADE,
    virus      smallint  NOT NULL,
    seat       smallint  NOT NULL,
    tiles      integer[] NOT NULL,
    infections smallint  NOT NULL CHECK (infections >= 1),
    wait       interval  NOT NULL CHECK (wait >= interval '0'),
    PRIMARY KEY (room, virus)
);
