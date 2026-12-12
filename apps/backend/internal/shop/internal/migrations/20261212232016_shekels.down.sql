DO $$
BEGIN
    IF EXISTS (SELECT FROM wallet_orders) OR EXISTS (SELECT FROM wallet_reversals) THEN
        RAISE EXCEPTION 'Cannot remove Shekel orders or reversal evidence';
    END IF;
END $$;

ALTER TABLE cosmetic_items
    DROP CONSTRAINT cosmetic_items_one_source,
    DROP CONSTRAINT cosmetic_items_wallet_fk,
    DROP COLUMN wallet_order_id,
    ADD CONSTRAINT cosmetic_items_one_source CHECK ((order_id IS NULL) <> (gift_product_id IS NULL));
DROP TABLE wallet_entries, wallet_reversals, wallet_requests, wallet_rejections, wallet_orders;
DROP FUNCTION keep_wallet_history();
