CREATE TYPE clash_game AS ENUM ('plane', 'loop');

ALTER TABLE clashes ADD COLUMN game clash_game NOT NULL DEFAULT 'plane';
ALTER TABLE clashes ALTER COLUMN game DROP DEFAULT;

UPDATE rules SET rules = rules || '{"games": ["GAME_PLANE", "GAME_LOOP"]}'::jsonb;
