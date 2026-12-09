-- The refill: ClickPlanet's charge that fills the clicks a seat holds. A box holds one at the weight box_refill, and a
-- seat holds refill_held at most. docs/rules.md says why each value.
ALTER TABLE rules
    ADD COLUMN box_refill  integer NOT NULL DEFAULT 2 CHECK (box_refill >= 0),
    ADD COLUMN refill_held integer NOT NULL DEFAULT 1 CHECK (refill_held >= 0);
ALTER TABLE rules ALTER COLUMN box_refill DROP DEFAULT, ALTER COLUMN refill_held DROP DEFAULT;

-- A room kept before the refill plays it from the boot, with the defaults.
ALTER TABLE room_loot
    ADD COLUMN box_refill  integer NOT NULL DEFAULT 2,
    ADD COLUMN refill_held integer NOT NULL DEFAULT 1;
ALTER TABLE room_loot ALTER COLUMN box_refill DROP DEFAULT, ALTER COLUMN refill_held DROP DEFAULT;

ALTER TABLE players ADD COLUMN refills smallint NOT NULL DEFAULT 0 CHECK (refills >= 0);
ALTER TABLE bots ADD COLUMN refills smallint NOT NULL DEFAULT 0 CHECK (refills >= 0);
