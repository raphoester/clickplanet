-- bomb_dropped: a guest's first bomb in a match. knocked_out: the guest's nation was wiped out. ended_last_standing:
-- the match ended at once, one nation standing alone; a match without it ran its time.
ALTER TYPE step ADD VALUE IF NOT EXISTS 'bomb_dropped';
ALTER TYPE step ADD VALUE IF NOT EXISTS 'knocked_out';
ALTER TYPE step ADD VALUE IF NOT EXISTS 'ended_last_standing';
