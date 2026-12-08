ALTER TABLE nations ADD COLUMN shields smallint NOT NULL DEFAULT 0 CHECK (shields BETWEEN 0 AND 255);
UPDATE nations SET shields = s.shields FROM shields s WHERE s.room = nations.room AND s.tile = nations.capital;
DROP TABLE shields;

ALTER TABLE bots DROP COLUMN shields;
ALTER TABLE players DROP COLUMN shields;
ALTER TABLE room_loot DROP COLUMN box_shield, DROP COLUMN shield_held, DROP COLUMN shield_per_box,
    DROP COLUMN shield_per_tile;
ALTER TABLE rules DROP COLUMN box_shield, DROP COLUMN shield_held, DROP COLUMN shield_per_box,
    DROP COLUMN shield_per_tile;
