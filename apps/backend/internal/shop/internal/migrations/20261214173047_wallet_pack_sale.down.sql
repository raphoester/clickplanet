LOCK TABLE wallet_orders IN ACCESS EXCLUSIVE MODE;
DO $$
BEGIN
    IF EXISTS (SELECT FROM wallet_orders WHERE sale_percent_off IS NOT NULL) THEN
        RAISE EXCEPTION 'Cannot remove the sale terms of Shekel orders';
    END IF;
END $$;

DROP TRIGGER wallet_sale_terms ON wallet_orders;
ALTER TABLE wallet_orders
    DROP CONSTRAINT wallet_sale_terms,
    DROP COLUMN sale_percent_off,
    DROP COLUMN list_cents;
