-- Older pages carried no reference or buyer. They cannot be confirmed from a return URL.
ALTER TABLE checkouts
    ADD COLUMN checkout_id uuid UNIQUE,
    ADD COLUMN account_id uuid,
    ADD COLUMN plan plan,
    ADD CONSTRAINT checkout_order CHECK (num_nonnulls(checkout_id, account_id, plan) IN (0, 3));

-- A webhook may be received before the page is saved. Link at read time, without a foreign key.
ALTER TABLE payments ADD COLUMN checkout_id uuid;
CREATE INDEX payments_checkout ON payments (checkout_id) WHERE checkout_id IS NOT NULL;

-- Only a signed notice can confirm an unsuccessful checkout or a reversal that precedes its payment.
ALTER TABLE stripe_events
    ADD COLUMN session_id text,
    ADD COLUMN checkout_id uuid,
    ADD COLUMN outcome text CHECK (outcome IN ('failed', 'expired')),
    ADD COLUMN reversed_intent bytea;
CREATE INDEX stripe_events_checkout ON stripe_events (checkout_id) WHERE checkout_id IS NOT NULL;
CREATE INDEX stripe_events_reversal ON stripe_events (reversed_intent) WHERE reversed_intent IS NOT NULL;
