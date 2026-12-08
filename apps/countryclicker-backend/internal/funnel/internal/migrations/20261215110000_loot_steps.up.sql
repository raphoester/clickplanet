-- Loot: box_looted, and the first use of each charge; a bomb is bomb_dropped.
ALTER TYPE step ADD VALUE IF NOT EXISTS 'box_looted';
ALTER TYPE step ADD VALUE IF NOT EXISTS 'spread_used';
ALTER TYPE step ADD VALUE IF NOT EXISTS 'enclose_used';
ALTER TYPE step ADD VALUE IF NOT EXISTS 'virus_used';
