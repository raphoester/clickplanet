-- Shields: ClickPlanet's fifth charge. A box holds 1 to shield_per_box, a seat holds shield_held at most, and a
-- placement puts one on a tile of the placer's nation, shield_per_tile on it at most. docs/rules.md says why each value.
ALTER TABLE rules
    ADD COLUMN box_shield      integer NOT NULL DEFAULT 3 CHECK (box_shield >= 0),
    ADD COLUMN shield_held     integer NOT NULL DEFAULT 15 CHECK (shield_held >= 0),
    ADD COLUMN shield_per_box  integer NOT NULL DEFAULT 5 CHECK (shield_per_box >= 1),
    ADD COLUMN shield_per_tile integer NOT NULL DEFAULT 5 CHECK (shield_per_tile BETWEEN 1 AND 255);
ALTER TABLE rules
    ALTER COLUMN box_shield DROP DEFAULT, ALTER COLUMN shield_held DROP DEFAULT,
    ALTER COLUMN shield_per_box DROP DEFAULT, ALTER COLUMN shield_per_tile DROP DEFAULT;

-- A room kept before shields plays them from the boot, with the defaults.
ALTER TABLE room_loot
    ADD COLUMN box_shield      integer NOT NULL DEFAULT 3,
    ADD COLUMN shield_held     integer NOT NULL DEFAULT 15,
    ADD COLUMN shield_per_box  integer NOT NULL DEFAULT 5,
    ADD COLUMN shield_per_tile integer NOT NULL DEFAULT 5;
ALTER TABLE room_loot
    ALTER COLUMN box_shield DROP DEFAULT, ALTER COLUMN shield_held DROP DEFAULT,
    ALTER COLUMN shield_per_box DROP DEFAULT, ALTER COLUMN shield_per_tile DROP DEFAULT;

ALTER TABLE players ADD COLUMN shields smallint NOT NULL DEFAULT 0 CHECK (shields >= 0);
ALTER TABLE bots ADD COLUMN shields smallint NOT NULL DEFAULT 0 CHECK (shields >= 0);

-- The shields on a match's tiles, a capital's and the placed ones, written whole at each keep: a tile of any nation
-- can hold some now, not only a capital.
CREATE TABLE shields (
    room    uuid     NOT NULL REFERENCES rooms ON DELETE CASCADE,
    tile    integer  NOT NULL,
    shields smallint NOT NULL CHECK (shields BETWEEN 1 AND 255),
    PRIMARY KEY (room, tile)
);
INSERT INTO shields (room, tile, shields) SELECT room, capital, shields FROM nations WHERE shields > 0;
ALTER TABLE nations DROP COLUMN shields;
