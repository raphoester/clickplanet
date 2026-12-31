-- Keep the enum value for purchases already recorded.
UPDATE rules SET rules = jsonb_set(rules, '{offers}', (
    SELECT coalesce(jsonb_agg(offer ORDER BY position), '[]'::jsonb)
    FROM jsonb_array_elements(rules->'offers') WITH ORDINALITY AS listed (offer, position)
    WHERE offer #>> '{capacity,kind}' IS DISTINCT FROM 'BONUS_KIND_RALLY'
));
