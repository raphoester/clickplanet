CREATE TYPE advice AS ENUM ('', 'investigate', 'clear', 'review');
ALTER TABLE cheating_cases ADD COLUMN decision_id text NOT NULL DEFAULT '';
ALTER TABLE cheating_cases ADD COLUMN suggestion advice NOT NULL DEFAULT '', ADD COLUMN why text NOT NULL DEFAULT '';
