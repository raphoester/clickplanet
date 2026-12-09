-- The refill: the first refill a guest uses.
ALTER TYPE step ADD VALUE IF NOT EXISTS 'refill_used';
