DELETE FROM outbox WHERE event = 'chat.v1.ReportJudged';

ALTER TYPE outbox_event RENAME TO outbox_event_old;

CREATE TYPE outbox_event AS ENUM ('support.v1.DecideReport', 'chat.v1.AccountMuted');

ALTER TABLE outbox ALTER COLUMN event TYPE outbox_event USING event::text::outbox_event;

DROP TYPE outbox_event_old;
