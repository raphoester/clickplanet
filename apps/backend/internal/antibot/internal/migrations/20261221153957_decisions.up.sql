ALTER TABLE cheating_cases ADD COLUMN decision_id text NOT NULL DEFAULT '';
ALTER TABLE cheating_cases ADD COLUMN suggestion text NOT NULL DEFAULT '', ADD COLUMN why text NOT NULL DEFAULT '';
