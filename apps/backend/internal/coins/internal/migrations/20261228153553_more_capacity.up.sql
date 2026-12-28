ALTER TYPE item ADD VALUE IF NOT EXISTS 'enclose_capacity';
ALTER TYPE item ADD VALUE IF NOT EXISTS 'refill_capacity';
ALTER TYPE item ADD VALUE IF NOT EXISTS 'virus_capacity';
ALTER TYPE item ADD VALUE IF NOT EXISTS 'trap_capacity';
ALTER TYPE item ADD VALUE IF NOT EXISTS 'bomb_capacity';
ALTER TYPE item ADD VALUE IF NOT EXISTS 'mine_capacity';

UPDATE rules SET rules = jsonb_set(rules, '{offers}', coalesce(rules->'offers', '[]'::jsonb) || '[
    {"capacity": {"kind": "BONUS_KIND_ENCLOSE_CLICKS", "level": 1}, "price": "300"},
    {"capacity": {"kind": "BONUS_KIND_REFILL", "level": 1}, "price": "1500"},
    {"capacity": {"kind": "BONUS_KIND_VIRUS", "level": 1}, "price": "1200"},
    {"capacity": {"kind": "BONUS_KIND_TRAP", "level": 1}, "price": "300"},
    {"capacity": {"kind": "BONUS_KIND_BOMB", "level": 1}, "price": "1200"},
    {"capacity": {"kind": "BONUS_KIND_MINE", "level": 1}, "price": "300"}
]'::jsonb);
