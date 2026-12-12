-- Drain the old grant writer before migrating. It did not acknowledge successful delivery in Shop.
-- Only grandfather payments already present on those pages. A charge received later, even without
-- a receipt mode, must wait for its own grant. Do not invent a delivery time.
ALTER TABLE payments ADD COLUMN legacy_delivery boolean NOT NULL DEFAULT false;

UPDATE payments p SET legacy_delivery = true
FROM checkouts c
WHERE c.checkout_id = p.checkout_id AND c.price_id IS NULL
  AND p.state = 'paid' AND p.subscription_id IS NULL AND p.livemode IS NULL;
