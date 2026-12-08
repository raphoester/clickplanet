-- What a knock-out does with the land of the nation it puts out: every tile but the capital goes blank (ClickPlanet's
-- rule, the default), or to the taker's nation. A room keeps its own in its rooms row; its owner picks it.
CREATE TYPE knock_out AS ENUM ('blank', 'taker');
ALTER TABLE rules ADD COLUMN knock_out knock_out NOT NULL DEFAULT 'blank';
ALTER TABLE rules ALTER COLUMN knock_out DROP DEFAULT;

-- A room kept before plays the default from the boot.
ALTER TABLE rooms ADD COLUMN knock_out knock_out NOT NULL DEFAULT 'blank';
ALTER TABLE rooms ALTER COLUMN knock_out DROP DEFAULT;
