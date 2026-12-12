ALTER TABLE cosmetic_items DROP CONSTRAINT cosmetic_items_no_nameplate;

-- Restore only surviving grants and reservations. A discarded second worn choice is lost.
UPDATE cosmetic_items i SET slot = 'nameplate' FROM cosmetic_orders o
WHERE o.id = i.order_id AND i.slot = 'frame'
  AND o.items @> jsonb_build_array(jsonb_build_object('item_id', i.item_id, 'slot', 'nameplate'));

INSERT INTO cosmetic_items (account_id, item_id, slot, order_id)
SELECT f.account_id, 'nameplate.pl', 'nameplate', f.order_id
FROM cosmetic_items f JOIN cosmetic_orders o ON o.id = f.order_id
WHERE f.item_id = 'frame.pl' AND f.slot = 'frame'
  AND o.items @> '[{"item_id":"nameplate.pl","slot":"nameplate"}]';
