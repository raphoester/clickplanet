-- Map sizes: a room plays the board of its size, and the two knobs that count tiles follow the board, never this table:
-- a capital's shields are Capital Siege's 50 on 27,259 tiles scaled by the board's tiles, rounded up, and a bomb's
-- rings clear about 600 km whatever the spacing (ground.CapitalShields, ground.BombRings). A room keeps the ones its
-- board gave it, in its rooms row.
ALTER TABLE rules DROP COLUMN capital_shields;
ALTER TABLE rules DROP COLUMN bomb_rings;
