UPDATE rules SET rules = (rules - 'bonuses') || jsonb_build_object('offers', (
    SELECT coalesce(jsonb_agg(jsonb_build_object(
        'charges', jsonb_build_object('kind', bonus->'kind', 'quantity', bonus->'quantity'),
        'price', bonus->'price'
    ) ORDER BY position), '[]'::jsonb) || '[{"streakFreezes": {"quantity": 1}, "price": "100"}]'::jsonb
    FROM jsonb_array_elements(coalesce(rules->'bonuses', '[]'::jsonb)) WITH ORDINALITY AS listed (bonus, position)
));

ALTER TYPE bonus_kind RENAME TO item;
ALTER TYPE item ADD VALUE 'streak_freeze';
ALTER TABLE purchases RENAME COLUMN kind TO item;

ALTER TYPE outbox_event ADD VALUE 'coins.v1.OfferBought';
