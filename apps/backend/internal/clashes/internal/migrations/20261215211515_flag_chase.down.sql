-- Keep the enum value for clashes already opened. The rules must still offer at least one game.
UPDATE rules SET rules = jsonb_set(rules, '{games}', CASE
    WHEN rules->'games' = '["GAME_FLAG"]'::jsonb THEN '["GAME_PLANE", "GAME_LOOP"]'::jsonb
    ELSE (rules->'games') - 'GAME_FLAG'
END)
WHERE rules->'games' ? 'GAME_FLAG';
