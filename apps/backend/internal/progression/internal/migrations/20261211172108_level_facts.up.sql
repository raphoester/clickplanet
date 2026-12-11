DELETE FROM outbox WHERE event IN ('bonuses.v1.KeepUnlocks', 'bonuses.v1.PayLevelUp');

ALTER TYPE outbox_event RENAME TO outbox_event_old;

CREATE TYPE outbox_event AS ENUM ('progression.v1.KindsUnlocked', 'progression.v1.LevelRaised');

ALTER TABLE outbox ALTER COLUMN event TYPE outbox_event USING event::text::outbox_event;

DROP TYPE outbox_event_old;
