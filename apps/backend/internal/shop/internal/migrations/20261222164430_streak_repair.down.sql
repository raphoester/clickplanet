LOCK TABLE wallet_orders IN ACCESS EXCLUSIVE MODE;
DO $$
BEGIN
    IF EXISTS (SELECT FROM wallet_orders WHERE sku = 'repair') THEN
        RAISE EXCEPTION 'Cannot remove the streak repair terms of Shekel orders';
    END IF;
END $$;

CREATE UNIQUE INDEX wallet_open_card_quote ON wallet_orders (account_id, quantity, cents, sku)
    WHERE kind = 'topup' AND state IN ('pending', 'processing') AND payment_method = 'card';
DROP INDEX wallet_open_repair_quote;
DROP TRIGGER wallet_repair_terms ON wallet_orders;
ALTER TABLE wallet_orders
    DROP CONSTRAINT wallet_repair_terms,
    DROP COLUMN repair_day,
    DROP COLUMN repair_expires_at,
    DROP COLUMN credited_at;
