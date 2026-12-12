-- An older writer would treat live orders as sandbox orders.
DO $$
BEGIN
    IF EXISTS (SELECT FROM cosmetic_orders WHERE checkout_live) THEN
        RAISE EXCEPTION 'Cannot remove checkout mode from live cosmetic orders';
    END IF;
END $$;
ALTER TABLE cosmetic_orders DROP COLUMN checkout_live;
