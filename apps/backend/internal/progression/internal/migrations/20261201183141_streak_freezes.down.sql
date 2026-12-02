DROP TABLE IF EXISTS rule_set_choice;
DROP TABLE IF EXISTS rule_sets;
ALTER TABLE stats DROP COLUMN IF EXISTS freeze_grants, DROP COLUMN IF EXISTS frozen_days, DROP COLUMN IF EXISTS freezes_held;
