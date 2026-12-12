ALTER TABLE stripe_events DROP COLUMN session_id, DROP COLUMN checkout_id, DROP COLUMN outcome, DROP COLUMN reversed_intent;
ALTER TABLE payments DROP COLUMN checkout_id;
ALTER TABLE checkouts DROP CONSTRAINT checkout_order, DROP COLUMN checkout_id, DROP COLUMN account_id, DROP COLUMN plan;
