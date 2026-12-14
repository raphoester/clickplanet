-- Earlier orders keep the Stripe card route. Method and country are part of the immutable terms.
CREATE TYPE wallet_payment_method AS ENUM ('card', 'paysafecard', 'phone_credit', 'epin');

ALTER TABLE wallet_orders
    ADD COLUMN payment_method wallet_payment_method NOT NULL DEFAULT 'card',
    ADD COLUMN buyer_country text NOT NULL DEFAULT '' CHECK (buyer_country ~ '^([A-Z]{2})?$'),
    ADD CONSTRAINT wallet_card_free CHECK (payment_method = 'card' OR (kind = 'topup' AND sku = '' AND tax_code = ''
        AND NOT local_payments AND buyer_country <> '' AND cents <= 2400)),
    DROP CONSTRAINT wallet_tax_code,
    ADD CONSTRAINT wallet_tax_code CHECK (
        (kind = 'spend' AND tax_code = '') OR
        (kind = 'topup' AND ((tax_code = '' AND (NOT livemode OR payment_method <> 'card')) OR tax_code ~ '^txcd_[0-9]{8}$'))
    );

CREATE TRIGGER wallet_route BEFORE UPDATE OF payment_method, buyer_country ON wallet_orders
    FOR EACH ROW EXECUTE FUNCTION keep_wallet_history();

-- Tabs share one open Stripe page per pack. Each card-free order is paid on its own Pay Station page.
CREATE UNIQUE INDEX wallet_open_card_quote ON wallet_orders (account_id, quantity, cents, sku)
    WHERE kind = 'topup' AND state IN ('pending', 'processing') AND payment_method = 'card';
DROP INDEX wallet_open_quote;

-- Xsolla sells these payments. Its notice states what the buyer paid, its fees and the payout, each in its own currency.
ALTER TABLE wallet_orders ADD CONSTRAINT wallet_order_mode UNIQUE (id, livemode);
CREATE TABLE wallet_xsolla_payments (
    order_id            uuid PRIMARY KEY,
    livemode            boolean NOT NULL,
    transaction_id      bigint NOT NULL CHECK (transaction_id > 0),
    payment_method_id   integer NOT NULL CHECK (payment_method_id > 0),
    payment_method_name text NOT NULL,
    payment             numeric(18, 4) NOT NULL,
    payment_currency    text NOT NULL CHECK (payment_currency ~ '^[A-Z]{3}$'),
    payout              numeric(18, 4) NOT NULL,
    payout_currency     text NOT NULL CHECK (payout_currency ~ '^[A-Z]{3}$'),
    xsolla_fee          numeric(18, 4) NOT NULL,
    xsolla_fee_currency text NOT NULL CHECK (xsolla_fee_currency ~ '^[A-Z]{3}$'),
    method_fee          numeric(18, 4) NOT NULL,
    method_fee_currency text NOT NULL CHECK (method_fee_currency ~ '^[A-Z]{3}$'),
    recorded_at         timestamptz NOT NULL,
    FOREIGN KEY (order_id, livemode) REFERENCES wallet_orders (id, livemode),
    UNIQUE (livemode, transaction_id)
);
CREATE TRIGGER wallet_xsolla_payments_kept BEFORE UPDATE OR DELETE ON wallet_xsolla_payments
    FOR EACH ROW EXECUTE FUNCTION keep_wallet_history();

ALTER TABLE journey_events ADD COLUMN method wallet_payment_method;
