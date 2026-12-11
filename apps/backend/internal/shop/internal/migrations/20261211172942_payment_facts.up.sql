-- The flags module refused the payment's time for good: it bought nothing, and it is refunded.
ALTER TYPE payment_state ADD VALUE 'refused';

DELETE FROM outbox WHERE event IN ('flags.v1.GrantTime', 'flags.v1.TakeBackTime');

ALTER TYPE outbox_event RENAME TO outbox_event_old;

-- What the shop tells of its payments, kept in the transaction of the payment and sent by the relay.
CREATE TYPE outbox_event AS ENUM ('shop.v1.PaymentTaken', 'shop.v1.PaymentTakenBack', 'shop.v1.PaymentRefused');

ALTER TABLE outbox ALTER COLUMN event TYPE outbox_event USING event::text::outbox_event;

DROP TYPE outbox_event_old;
