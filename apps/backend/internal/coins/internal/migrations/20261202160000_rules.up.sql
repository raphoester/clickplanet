ALTER TABLE rates RENAME TO rules;
ALTER TABLE rules RENAME COLUMN rates TO rules;

UPDATE rules SET rules = jsonb_set(rules, '{bonuses}', '[
    {"kind": "BONUS_KIND_REFILL", "quantity": 1, "price": "25"},
    {"kind": "BONUS_KIND_SPREAD_CLICKS", "quantity": 4, "price": "25"},
    {"kind": "BONUS_KIND_SHIELDS", "quantity": 20, "price": "25"},
    {"kind": "BONUS_KIND_ENCLOSE_CLICKS", "quantity": 3, "price": "50"},
    {"kind": "BONUS_KIND_BOMB", "quantity": 1, "price": "50"},
    {"kind": "BONUS_KIND_VIRUS", "quantity": 1, "price": "100"},
    {"kind": "BONUS_KIND_MINE", "quantity": 2, "price": "100"},
    {"kind": "BONUS_KIND_TRAP", "quantity": 2, "price": "100"},
    {"kind": "BONUS_KIND_RALLY", "quantity": 1, "price": "100"}
]');
