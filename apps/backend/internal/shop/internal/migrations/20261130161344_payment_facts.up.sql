-- The shop's own facts, which its subscribers hear to call the flags module, and a payment the flags module refused.
-- Enum values alone: postgres uses a new value only once the migration that adds it is committed. The flags' commands
-- stay in outbox_event, as postgres drops no value: the relay sends what was kept of them at the deploy.
ALTER TYPE outbox_event ADD VALUE 'shop.v1.PaymentReceived';
ALTER TYPE outbox_event ADD VALUE 'shop.v1.PaymentTakenBack';
ALTER TYPE outbox_event ADD VALUE 'shop.v1.PaymentRefused';
ALTER TYPE payment_state ADD VALUE 'refused';
