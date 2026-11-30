-- A bomb at sea raises a wave 16 tile spacings wide, 4 tiles deep near the point, of 2 bombs' work at most: off until the
-- page draws it.
UPDATE rule_sets SET rules = jsonb_set(rules, '{charges,bomb,tsunami}', '{"rings": 16, "depth": 4, "bombs": 2, "off": true}')
WHERE name = 'default';
