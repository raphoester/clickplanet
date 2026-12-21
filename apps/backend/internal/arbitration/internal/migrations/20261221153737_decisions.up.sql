DROP TRIGGER erase_evaluation ON calls;
DROP FUNCTION erase_evaluation();
DROP TABLE eval_attempts;
DROP TABLE eval_runs;
DROP TABLE eval_policies;
DROP TABLE eval_cases;
ALTER TABLE calls DROP COLUMN replay_context;

ALTER TABLE calls ALTER COLUMN task TYPE text USING task::text;
DROP TYPE task;
UPDATE calls SET task = CASE task WHEN 'flag_submission' THEN 'flags.submission' WHEN 'chat_report' THEN 'chat.report' END;
ALTER TYPE call_origin RENAME TO decision_origin;
ALTER TABLE calls RENAME TO decisions;
ALTER INDEX calls_by_subject RENAME TO decisions_by_subject;
ALTER TABLE call_instructions RENAME TO decision_instructions;
ALTER TABLE decision_instructions RENAME COLUMN call_id TO decision_id;
ALTER TABLE decisions ADD COLUMN marked_at timestamptz, ADD COLUMN note text NOT NULL DEFAULT '', ADD COLUMN learn boolean NOT NULL DEFAULT false;
CREATE INDEX decisions_by_task ON decisions (task, asked_at DESC, id DESC);
CREATE TYPE outbox_event AS ENUM ('arbitration.v1.DecisionMarkedWrong');
CREATE TABLE outbox (
    position bigserial PRIMARY KEY,
    event outbox_event NOT NULL,
    payload bytea NOT NULL
);
