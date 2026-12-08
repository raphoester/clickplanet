-- The end planet keeps for each arena opened: told at the open, and each time the battle's end moved sooner since. An
-- arena opened before this column has none, and is told its end once again.
ALTER TABLE opened_arenas ADD COLUMN ends_at timestamptz;
