ALTER TABLE cosmetic_items DROP CONSTRAINT cosmetic_items_slot_check,
    ADD CONSTRAINT cosmetic_items_slot_check CHECK (slot IN ('frame', 'emote_pack', 'badge', 'effect'));

-- A surviving pack reservation becomes a grant on payment and disappears on reversal.
-- Leave the original checkout snapshot and the player's worn choices alone.
INSERT INTO cosmetic_items (account_id, item_id, slot, order_id)
SELECT f.account_id, 'effect.pl', 'effect', f.order_id
FROM cosmetic_items f JOIN cosmetic_orders o ON o.id = f.order_id
WHERE o.product_id = 'pack.pl' AND o.state IN ('paid', 'pending', 'processing')
  AND f.item_id = 'frame.pl' AND f.slot = 'frame'
ON CONFLICT (account_id, item_id) DO NOTHING;
