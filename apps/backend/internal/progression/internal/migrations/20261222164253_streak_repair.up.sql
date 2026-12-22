-- Once a take starts a new streak the old run can no longer be inferred from the current or best one.
ALTER TABLE stats
    ADD COLUMN streak_lost_on date,
    ADD COLUMN streak_lost_last_day date,
    ADD COLUMN streak_lost_days bigint NOT NULL DEFAULT 0,
    ADD CONSTRAINT valid_streak_loss CHECK (
        (streak_lost_on IS NULL AND streak_lost_last_day IS NULL AND streak_lost_days = 0)
        OR (streak_lost_on IS NOT NULL AND streak_lost_last_day IS NOT NULL
            AND streak_lost_on >= streak_lost_last_day + 2 AND streak_lost_days >= 2)
    ) NOT VALID;

-- A grant can be retried after a refusal, a later loss or account deletion.
CREATE TABLE paid_streak_repairs (
    grant_id text PRIMARY KEY,
    repaired boolean NOT NULL
);
