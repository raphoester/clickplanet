DELETE FROM outbox WHERE event IN ('planet.v1.RefuseCaller', 'planet.v1.AdmitCaller');

ALTER TYPE outbox_event RENAME TO outbox_event_old;

CREATE TYPE outbox_event AS ENUM ('antibot.v1.BanChanged');

ALTER TABLE outbox ALTER COLUMN event TYPE outbox_event USING event::text::outbox_event;

DROP TYPE outbox_event_old;
