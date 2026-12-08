-- The board d100 replaces small, which renumbers every tile: the rooms kept on small do not restore, so they go.
DELETE FROM rooms;

-- How far apart two capitals may be and still be near: the bots' nations and Play's rooms are near the guests'.
ALTER TABLE rules ADD COLUMN near_km integer NOT NULL DEFAULT 1500 CHECK (near_km > 0);
ALTER TABLE rules ALTER COLUMN near_km DROP DEFAULT;
ALTER TABLE rooms ADD COLUMN near_km integer NOT NULL;
