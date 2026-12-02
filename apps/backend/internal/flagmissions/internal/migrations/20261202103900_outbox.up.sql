-- What the flag missions send: scoring's grants and their events. A grant or a word the missions module recorded and
-- had not sent moves here with its place, the old event under its new name, which reads the same.
CREATE TYPE outbox_event AS ENUM ('scoring.v1.GrantPoints', 'flagmissions.v1.FlagMissionDone');

CREATE TABLE outbox (
    position bigserial    PRIMARY KEY,
    event    outbox_event NOT NULL,
    payload  bytea        NOT NULL
);

DO $$
BEGIN
    IF to_regclass('missions.outbox') IS NOT NULL THEN
        WITH moved AS (
            DELETE FROM missions.outbox
            WHERE event::text IN ('scoring.v1.GrantPoints', 'missions.v1.FlagMissionDone')
            RETURNING position, event::text AS event, payload
        )
        INSERT INTO outbox (event, payload)
        SELECT CASE event WHEN 'missions.v1.FlagMissionDone' THEN 'flagmissions.v1.FlagMissionDone' ELSE event END::outbox_event,
            payload
        FROM moved ORDER BY position;
    END IF;
END $$;
