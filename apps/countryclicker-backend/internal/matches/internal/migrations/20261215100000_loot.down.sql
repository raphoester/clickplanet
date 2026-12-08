DROP TABLE viruses;
DROP TABLE boxes;
ALTER TABLE bots DROP COLUMN spread_clicks, DROP COLUMN enclosures, DROP COLUMN viruses;
ALTER TABLE players DROP COLUMN spread_clicks, DROP COLUMN enclosures, DROP COLUMN viruses;

ALTER TABLE rooms ADD COLUMN bomb_every interval NOT NULL DEFAULT interval '2 minutes';
ALTER TABLE rooms ADD COLUMN bomb_rings real NOT NULL DEFAULT 6;
ALTER TABLE rooms ADD COLUMN bombs_held integer NOT NULL DEFAULT 1;
UPDATE rooms SET bombs_held = l.bombs_held FROM room_loot l WHERE l.room = rooms.id;
ALTER TABLE rooms ALTER COLUMN bomb_every DROP DEFAULT, ALTER COLUMN bomb_rings DROP DEFAULT,
    ALTER COLUMN bombs_held DROP DEFAULT;
DROP TABLE room_loot;

ALTER TABLE rules DROP COLUMN box_every, DROP COLUMN boxes_max, DROP COLUMN box_front_share, DROP COLUMN box_spread,
    DROP COLUMN box_enclose, DROP COLUMN box_virus, DROP COLUMN box_bomb, DROP COLUMN spread_held,
    DROP COLUMN spread_per_box, DROP COLUMN spread_rings, DROP COLUMN enclose_held, DROP COLUMN enclose_per_box,
    DROP COLUMN enclose_max_tiles, DROP COLUMN virus_held, DROP COLUMN virus_every, DROP COLUMN virus_infections,
    DROP COLUMN bomb_range;
ALTER TABLE rules DROP CONSTRAINT rules_bomb_rings_steps;
ALTER TABLE rules ALTER COLUMN bomb_rings TYPE real USING 6;
ALTER TABLE rules ADD COLUMN bomb_every interval NOT NULL DEFAULT interval '2 minutes' CHECK (bomb_every > interval '0');
ALTER TABLE rules ALTER COLUMN bomb_every DROP DEFAULT;
