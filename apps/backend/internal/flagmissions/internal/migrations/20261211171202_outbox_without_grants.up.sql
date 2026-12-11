-- Each grant's FlagMissionDone was kept in its transaction, and the flag missions ask scoring for the points from it.
DELETE FROM outbox WHERE event = 'scoring.v1.GrantPoints';

ALTER TYPE outbox_event RENAME TO outbox_event_old;

CREATE TYPE outbox_event AS ENUM ('flagmissions.v1.FlagMissionDone');

ALTER TABLE outbox ALTER COLUMN event TYPE outbox_event USING event::text::outbox_event;

DROP TYPE outbox_event_old;
