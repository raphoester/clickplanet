DELETE FROM outbox WHERE event = 'antibot.v1.BanChanged';

ALTER TYPE outbox_event RENAME TO outbox_event_old;

CREATE TYPE outbox_event AS ENUM ('planet.v1.RefuseCaller', 'planet.v1.AdmitCaller');

ALTER TABLE outbox ALTER COLUMN event TYPE outbox_event USING event::text::outbox_event;

DROP TYPE outbox_event_old;
