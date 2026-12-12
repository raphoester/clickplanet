CREATE TABLE cosmetic_gifts (
    account_id uuid NOT NULL,
    product_id text NOT NULL,
    granted_at timestamptz NOT NULL DEFAULT now(),
    reason     text NOT NULL,
    PRIMARY KEY (account_id, product_id)
);

-- A gift grants its items immediately. Only an order can reserve an item before payment.
ALTER TABLE cosmetic_items
    ADD COLUMN gift_product_id text,
    ALTER COLUMN order_id DROP NOT NULL,
    ADD CONSTRAINT cosmetic_items_gift_fk FOREIGN KEY (account_id, gift_product_id)
        REFERENCES cosmetic_gifts (account_id, product_id),
    ADD CONSTRAINT cosmetic_items_one_source CHECK ((order_id IS NULL) <> (gift_product_id IS NULL));
