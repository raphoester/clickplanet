LOCK TABLE paid_streak_repairs IN ACCESS EXCLUSIVE MODE;
DO $$
BEGIN
    IF EXISTS (SELECT FROM paid_streak_repairs) THEN
        RAISE EXCEPTION 'Cannot remove decisions for paid streak repairs';
    END IF;
END $$;

DROP TABLE paid_streak_repairs;

ALTER TABLE stats
    DROP CONSTRAINT valid_streak_loss,
    DROP COLUMN streak_lost_on,
    DROP COLUMN streak_lost_last_day,
    DROP COLUMN streak_lost_days;
