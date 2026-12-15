CREATE TYPE season_move_progress AS ENUM ('pending', 'applied', 'dropped');

ALTER TABLE season_moves
    ADD COLUMN progress season_move_progress NOT NULL DEFAULT 'applied',
    ADD COLUMN scope text,
    ADD COLUMN apply_by timestamptz;
ALTER TABLE season_moves ALTER COLUMN progress DROP DEFAULT;

-- The caller's address is kept only while its move waits: the ledger keeps it 72 hours.
ALTER TABLE season_moves ADD CONSTRAINT season_moves_scope_while_pending CHECK (progress = 'pending' OR scope IS NULL);
ALTER TABLE season_moves ADD CONSTRAINT season_moves_pending_has_a_day
    CHECK (progress <> 'pending' OR (season_id IS NOT NULL AND apply_by IS NOT NULL));

CREATE INDEX season_moves_pending ON season_moves (moved_at) WHERE progress = 'pending';
