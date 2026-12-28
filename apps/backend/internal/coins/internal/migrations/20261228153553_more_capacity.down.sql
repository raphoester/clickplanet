-- Keep the enum values for purchases already recorded.
UPDATE rules SET rules = jsonb_set(rules, '{offers}', (
    SELECT coalesce(jsonb_agg(offer ORDER BY position), '[]'::jsonb)
    FROM jsonb_array_elements(rules->'offers') WITH ORDINALITY AS listed (offer, position)
    WHERE coalesce(offer #>> '{capacity,kind}', '') NOT IN (
        'BONUS_KIND_ENCLOSE_CLICKS', 'BONUS_KIND_REFILL', 'BONUS_KIND_VIRUS',
        'BONUS_KIND_TRAP', 'BONUS_KIND_BOMB', 'BONUS_KIND_MINE'
    )
));
