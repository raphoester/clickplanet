-- The fewest steps between the capital of a nation the draw adds and every other capital in the room: 6, where 2 was
-- the rule (two capitals that do not touch). docs/matches.md says why.
ALTER TABLE rules ADD COLUMN capitals_apart integer NOT NULL DEFAULT 6 CHECK (capitals_apart >= 2);
ALTER TABLE rules ALTER COLUMN capitals_apart DROP DEFAULT;

-- A room kept before draws its nations by the default from the boot.
ALTER TABLE rooms ADD COLUMN capitals_apart integer NOT NULL DEFAULT 6;
ALTER TABLE rooms ALTER COLUMN capitals_apart DROP DEFAULT;
