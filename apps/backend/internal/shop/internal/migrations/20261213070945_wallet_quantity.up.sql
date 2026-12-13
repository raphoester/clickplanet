-- Both the largest top-up and a year of flag time use this column.
ALTER TABLE wallet_orders DROP CONSTRAINT wallet_orders_quantity_check,
    ADD CONSTRAINT wallet_orders_quantity_check CHECK (quantity BETWEEN 1 AND 3000);
