-- War: the shields each capital starts with, a bomb for every seat each bomb_every of the match, a circle of
-- bomb_rings tile spacings, bombs_held at most. 10 shields: Capital Siege's 50 on 27,259 tiles is 8.5 on small's
-- 4,641, rounded up.
ALTER TABLE rules ADD COLUMN capital_shields integer NOT NULL DEFAULT 10 CHECK (capital_shields BETWEEN 0 AND 255);
ALTER TABLE rules ADD COLUMN bomb_every interval NOT NULL DEFAULT interval '2 minutes'
    CHECK (bomb_every > interval '0');
ALTER TABLE rules ADD COLUMN bomb_rings real NOT NULL DEFAULT 3 CHECK (bomb_rings > 0);
ALTER TABLE rules ADD COLUMN bombs_held integer NOT NULL DEFAULT 1 CHECK (bombs_held >= 0);
ALTER TABLE rules ALTER COLUMN capital_shields DROP DEFAULT;
ALTER TABLE rules ALTER COLUMN bomb_every DROP DEFAULT;
ALTER TABLE rules ALTER COLUMN bomb_rings DROP DEFAULT;
ALTER TABLE rules ALTER COLUMN bombs_held DROP DEFAULT;

-- A room kept before war plays it from the boot: its capitals with no shield, its seats with no bomb.
ALTER TABLE rooms ADD COLUMN capital_shields integer NOT NULL DEFAULT 10;
ALTER TABLE rooms ADD COLUMN bomb_every interval NOT NULL DEFAULT interval '2 minutes';
ALTER TABLE rooms ADD COLUMN bomb_rings real NOT NULL DEFAULT 3;
ALTER TABLE rooms ADD COLUMN bombs_held integer NOT NULL DEFAULT 1;
ALTER TABLE rooms ALTER COLUMN capital_shields DROP DEFAULT;
ALTER TABLE rooms ALTER COLUMN bomb_every DROP DEFAULT;
ALTER TABLE rooms ALTER COLUMN bomb_rings DROP DEFAULT;
ALTER TABLE rooms ALTER COLUMN bombs_held DROP DEFAULT;

-- Why an ended match ended: its time ran out, or one nation stood alone.
CREATE TYPE end_reason AS ENUM ('time_up', 'last_standing');
ALTER TABLE rooms ADD COLUMN end_reason end_reason;

-- The shields its capital holds.
ALTER TABLE nations ADD COLUMN shields smallint NOT NULL DEFAULT 0 CHECK (shields BETWEEN 0 AND 255);
ALTER TABLE players ADD COLUMN bombs smallint NOT NULL DEFAULT 0 CHECK (bombs >= 0);
ALTER TABLE bots ADD COLUMN bombs smallint NOT NULL DEFAULT 0 CHECK (bombs >= 0);

-- A tile a bomb blanked has no seat: it is neutral, a capital among them too.
ALTER TABLE tiles ALTER COLUMN seat DROP NOT NULL;
