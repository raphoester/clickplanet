-- An existing frame wins. Clear conflicts before moving either slot under cosmetic_worn.
UPDATE cosmetic_items p SET worn = false
WHERE p.slot = 'nameplate' AND p.worn AND EXISTS (
    SELECT FROM cosmetic_items f WHERE f.account_id = p.account_id AND f.slot = 'frame' AND f.worn
);

-- Only retire a plate paired with the frame in the same purchase, including unpaid reservations.
WITH paired AS (
    DELETE FROM cosmetic_items p USING cosmetic_items f
    WHERE p.slot = 'nameplate' AND p.item_id = 'nameplate.pl'
      AND f.order_id = p.order_id AND f.slot = 'frame' AND f.item_id = 'frame.pl'
    RETURNING p.order_id, p.worn
)
UPDATE cosmetic_items f SET worn = true FROM paired p
WHERE p.worn AND f.order_id = p.order_id AND f.item_id = 'frame.pl';

UPDATE cosmetic_items SET slot = 'frame' WHERE slot = 'nameplate';
ALTER TABLE cosmetic_items ADD CONSTRAINT cosmetic_items_no_nameplate CHECK (slot <> 'nameplate');
