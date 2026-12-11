DELETE FROM outbox WHERE event IN ('shop.v1.PaymentTaken', 'shop.v1.PaymentTakenBack', 'shop.v1.PaymentRefused');

ALTER TYPE outbox_event RENAME TO outbox_event_old;

CREATE TYPE outbox_event AS ENUM ('flags.v1.GrantTime', 'flags.v1.TakeBackTime');

ALTER TABLE outbox ALTER COLUMN event TYPE outbox_event USING event::text::outbox_event;

DROP TYPE outbox_event_old;

UPDATE payments SET state = 'paid' WHERE state = 'refused';

ALTER TYPE payment_state RENAME TO payment_state_old;

CREATE TYPE payment_state AS ENUM ('paid', 'taken_back');

ALTER TABLE payments ALTER COLUMN state TYPE payment_state USING state::text::payment_state;

DROP TYPE payment_state_old;
