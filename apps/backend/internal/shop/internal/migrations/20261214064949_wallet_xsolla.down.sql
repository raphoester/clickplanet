LOCK TABLE wallet_orders IN ACCESS EXCLUSIVE MODE;
DO $$
BEGIN
    IF EXISTS (SELECT FROM wallet_orders WHERE payment_method <> 'card') THEN
        RAISE EXCEPTION 'Cannot remove card-free Shekel orders';
    END IF;
END $$;

ALTER TABLE journey_events DROP COLUMN method;
DROP TABLE wallet_xsolla_payments;
ALTER TABLE wallet_orders DROP CONSTRAINT wallet_order_mode;
CREATE UNIQUE INDEX wallet_open_quote ON wallet_orders (account_id, quantity, cents, sku)
    WHERE kind = 'topup' AND state IN ('pending', 'processing');
DROP INDEX wallet_open_card_quote;
DROP TRIGGER wallet_route ON wallet_orders;
ALTER TABLE wallet_orders
    DROP CONSTRAINT wallet_tax_code,
    ADD CONSTRAINT wallet_tax_code CHECK (
        (kind = 'spend' AND tax_code = '') OR
        (kind = 'topup' AND ((NOT livemode AND tax_code = '') OR tax_code ~ '^txcd_[0-9]{8}$'))
    ),
    DROP CONSTRAINT wallet_card_free,
    DROP COLUMN buyer_country,
    DROP COLUMN payment_method;
DROP TYPE wallet_payment_method;
