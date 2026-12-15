-- A top-up agreed during a sale keeps the list price it was cut from and the cut. Both are null at the list price.
ALTER TABLE wallet_orders
    ADD COLUMN list_cents integer,
    ADD COLUMN sale_percent_off smallint,
    ADD CONSTRAINT wallet_sale_terms CHECK (
        (list_cents IS NULL AND sale_percent_off IS NULL) OR
        (kind = 'topup' AND payment_method = 'card' AND sale_percent_off BETWEEN 1 AND 99 AND list_cents > cents)
    );

CREATE TRIGGER wallet_sale_terms BEFORE UPDATE OF list_cents, sale_percent_off ON wallet_orders
    FOR EACH ROW EXECUTE FUNCTION keep_wallet_history();
