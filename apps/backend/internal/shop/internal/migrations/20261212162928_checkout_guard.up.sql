-- A reservation exists before the Stripe call. No hosted URL is returned before the session is attached.
ALTER TABLE checkouts DROP CONSTRAINT checkouts_pkey,
    ALTER COLUMN session_id DROP NOT NULL,
    ADD UNIQUE (session_id),
    ADD COLUMN price_id text,
    ADD COLUMN coupon_id text,
    ADD COLUMN expired_at timestamptz,
    ADD CHECK (session_id IS NOT NULL OR (checkout_id IS NOT NULL AND price_id IS NOT NULL));
CREATE INDEX checkouts_buyer_target ON checkouts (account_id, target);

-- A settled payment can precede both delivery to flags and the first subscription event.
ALTER TABLE payments ADD COLUMN granted_at timestamptz, ADD COLUMN subscription_id text;
