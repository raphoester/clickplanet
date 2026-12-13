-- An older writer cannot reproduce the original Checkout parameters of these orders.
LOCK TABLE wallet_orders IN ACCESS EXCLUSIVE MODE;
DO $$
BEGIN
    IF EXISTS (SELECT FROM wallet_orders WHERE local_payments) THEN
        RAISE EXCEPTION 'Cannot remove local payment settings from Shekel orders';
    END IF;
END $$;

DROP TRIGGER wallet_payment_methods ON wallet_orders;
ALTER TABLE wallet_orders DROP COLUMN local_payments;
