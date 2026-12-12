-- Only a reservation with no hosted URL can be discarded. All sessions and payment records are retained.
DELETE FROM checkouts WHERE session_id IS NULL;
DROP INDEX checkouts_buyer_target;
ALTER TABLE checkouts DROP CONSTRAINT checkouts_session_id_key,
    DROP COLUMN price_id, DROP COLUMN coupon_id, DROP COLUMN expired_at,
    ADD PRIMARY KEY (session_id);
ALTER TABLE payments DROP COLUMN granted_at, DROP COLUMN subscription_id;
