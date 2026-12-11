DELETE FROM outbox WHERE event = 'support.v1.DecideReport';

ALTER TYPE outbox_event RENAME TO outbox_event_old;

CREATE TYPE outbox_event AS ENUM ('chat.v1.AccountMuted', 'chat.v1.ReportJudged');

ALTER TABLE outbox ALTER COLUMN event TYPE outbox_event USING event::text::outbox_event;

DROP TYPE outbox_event_old;
