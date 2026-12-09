ALTER TABLE push_asks DROP COLUMN reask;

DELETE FROM push_asks WHERE step IN ('granted', 'denied');
ALTER TYPE push_ask_step RENAME TO push_ask_step_with_permission;
CREATE TYPE push_ask_step AS ENUM ('shown', 'yes', 'no');
ALTER TABLE push_asks ALTER COLUMN step TYPE push_ask_step USING step::text::push_ask_step;
DROP TYPE push_ask_step_with_permission;
