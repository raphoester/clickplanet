-- Dropping spent allowances would allow another move.
DO $$
BEGIN
    IF EXISTS (SELECT FROM season_moves WHERE season_id IS NOT NULL) THEN
        RAISE EXCEPTION 'Cannot remove spent seasonal moves';
    END IF;
END $$;
DROP TABLE season_moves;
