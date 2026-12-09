ALTER TABLE bots DROP COLUMN refills;
ALTER TABLE players DROP COLUMN refills;
ALTER TABLE room_loot DROP COLUMN box_refill, DROP COLUMN refill_held;
ALTER TABLE rules DROP COLUMN box_refill, DROP COLUMN refill_held;
