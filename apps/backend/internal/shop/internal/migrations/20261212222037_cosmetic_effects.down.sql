-- Older readers cannot decode an effect in a checkout snapshot, even after a refund.
DO $$
BEGIN
    IF EXISTS (SELECT FROM cosmetic_orders WHERE items @> '[{"slot":"effect"}]') THEN
        RAISE EXCEPTION 'Cannot remove effects from cosmetic orders';
    END IF;
END $$;

DELETE FROM cosmetic_items i USING cosmetic_orders o
WHERE o.id = i.order_id AND o.product_id = 'pack.pl' AND i.item_id = 'effect.pl' AND i.slot = 'effect';

ALTER TABLE cosmetic_items DROP CONSTRAINT cosmetic_items_slot_check,
    ADD CONSTRAINT cosmetic_items_slot_check CHECK (slot IN ('nameplate', 'frame', 'emote_pack', 'badge'));
