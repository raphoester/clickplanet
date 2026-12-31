ALTER TYPE item ADD VALUE IF NOT EXISTS 'rally_capacity';

UPDATE rules SET rules = jsonb_set(rules, '{offers}', coalesce(rules->'offers', '[]'::jsonb) || '[
    {"capacity": {"kind": "BONUS_KIND_RALLY", "level": 1}, "price": "300"}
]'::jsonb);
