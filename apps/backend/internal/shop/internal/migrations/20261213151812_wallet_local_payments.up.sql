-- Existing reservations must keep the original card-only Checkout parameters.
ALTER TABLE wallet_orders
    ADD COLUMN local_payments boolean NOT NULL DEFAULT false,
    ADD CONSTRAINT wallet_local_payments CHECK (kind='topup' OR NOT local_payments);

CREATE TRIGGER wallet_payment_methods BEFORE UPDATE OF local_payments ON wallet_orders
    FOR EACH ROW EXECUTE FUNCTION keep_wallet_history();
