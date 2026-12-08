ALTER TABLE rules ADD COLUMN capital_shields integer NOT NULL DEFAULT 32 CHECK (capital_shields BETWEEN 0 AND 255);
ALTER TABLE rules ADD COLUMN bomb_rings real NOT NULL DEFAULT 6 CHECK (bomb_rings > 0);
