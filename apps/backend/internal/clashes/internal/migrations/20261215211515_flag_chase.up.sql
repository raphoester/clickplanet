ALTER TYPE clash_game ADD VALUE IF NOT EXISTS 'flag';

-- Only extend the seeded list. An operator may have restricted or reordered the games.
UPDATE rules SET rules = jsonb_set(rules, '{games}', '["GAME_PLANE", "GAME_LOOP", "GAME_FLAG"]')
WHERE rules->'games' = '["GAME_PLANE", "GAME_LOOP"]'::jsonb;
