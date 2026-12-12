DO $$
BEGIN
    IF EXISTS (SELECT FROM cosmetic_gifts) THEN
        RAISE EXCEPTION 'Cannot remove cosmetic gifts';
    END IF;
END $$;

ALTER TABLE cosmetic_items
    DROP CONSTRAINT cosmetic_items_one_source,
    DROP CONSTRAINT cosmetic_items_gift_fk,
    ALTER COLUMN order_id SET NOT NULL,
    DROP COLUMN gift_product_id;
DROP TABLE cosmetic_gifts;
