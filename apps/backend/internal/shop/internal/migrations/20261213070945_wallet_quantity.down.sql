-- Validating the old limit refuses rollback if any larger order exists.
ALTER TABLE wallet_orders DROP CONSTRAINT wallet_orders_quantity_check,
    ADD CONSTRAINT wallet_orders_quantity_check CHECK (quantity BETWEEN 1 AND 1875);
