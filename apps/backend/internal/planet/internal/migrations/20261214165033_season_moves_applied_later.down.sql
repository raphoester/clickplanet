DO $$
BEGIN
    IF EXISTS (SELECT FROM season_moves WHERE progress = 'pending') THEN
        RAISE EXCEPTION 'Cannot drop seasonal moves that wait to be applied';
    END IF;
END $$;
DROP INDEX season_moves_pending;
ALTER TABLE season_moves
    DROP CONSTRAINT season_moves_pending_has_a_day,
    DROP CONSTRAINT season_moves_scope_while_pending,
    DROP COLUMN apply_by,
    DROP COLUMN scope,
    DROP COLUMN progress;
DROP TYPE season_move_progress;
