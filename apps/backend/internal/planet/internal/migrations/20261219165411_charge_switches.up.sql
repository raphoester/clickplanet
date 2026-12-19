-- Keep existing charges and any size or strength overrides. URF permits only bombs, spreads and enclosures.
UPDATE rule_sets
SET rules = jsonb_set(rules, '{charges}', COALESCE(rules->'charges', '{}'::jsonb) || (
    SELECT jsonb_object_agg(kind, COALESCE(rules->'charges'->kind, '{}'::jsonb) || jsonb_build_object('off', name = 'urf'))
    FROM unnest(ARRAY['refill', 'shield', 'virus', 'mine', 'trap']) AS kinds(kind)
))
WHERE name IN ('default', 'urf');
