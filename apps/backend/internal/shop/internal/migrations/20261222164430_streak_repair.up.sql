ALTER TABLE wallet_orders
    ADD COLUMN repair_day text NOT NULL DEFAULT '',
    ADD COLUMN repair_expires_at timestamptz,
    ADD COLUMN credited_at timestamptz,
    ADD CONSTRAINT wallet_repair_terms CHECK (
        (sku = 'repair') = (repair_day <> '')
        AND (sku = 'repair' AND kind = 'spend') = (repair_expires_at IS NOT NULL)
        AND (repair_expires_at IS NULL OR agreed_at < repair_expires_at)
    ) NOT VALID;

CREATE TRIGGER wallet_repair_terms BEFORE UPDATE OF repair_day, repair_expires_at ON wallet_orders
    FOR EACH ROW EXECUTE FUNCTION keep_wallet_history();

CREATE UNIQUE INDEX wallet_open_repair_quote ON wallet_orders (account_id, quantity, cents, sku, repair_day)
    WHERE kind = 'topup' AND state IN ('pending', 'processing') AND payment_method = 'card';
DROP INDEX wallet_open_card_quote;
