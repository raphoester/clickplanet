ALTER TYPE outbox_event ADD VALUE 'flags.v1.TimeRefused';

ALTER TABLE time_takebacks DROP COLUMN refused;
