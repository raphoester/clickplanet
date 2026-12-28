ALTER TYPE item ADD VALUE IF NOT EXISTS 'shield_capacity';
ALTER TYPE item ADD VALUE IF NOT EXISTS 'spread_capacity';

UPDATE rules SET rules = jsonb_set(rules, '{offers}', coalesce(rules->'offers', '[]'::jsonb) || '[
    {"capacity": {"kind": "BONUS_KIND_SHIELDS", "level": 1}, "price": "150"},
    {"capacity": {"kind": "BONUS_KIND_SHIELDS", "level": 2}, "price": "300"},
    {"capacity": {"kind": "BONUS_KIND_SHIELDS", "level": 3}, "price": "600"},
    {"capacity": {"kind": "BONUS_KIND_SPREAD_CLICKS", "level": 1}, "price": "300"},
    {"capacity": {"kind": "BONUS_KIND_SPREAD_CLICKS", "level": 2}, "price": "600"}
]'::jsonb);
