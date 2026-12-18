DROP TRIGGER erase_evaluation ON calls;
DROP FUNCTION erase_evaluation();
DROP TABLE eval_attempts;
DROP TABLE eval_runs;
DROP TABLE eval_policies;
DROP TABLE eval_cases;
ALTER TABLE calls DROP COLUMN replay_context;
