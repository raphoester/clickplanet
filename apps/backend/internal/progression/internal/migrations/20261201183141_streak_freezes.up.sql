ALTER TABLE stats
    ADD COLUMN IF NOT EXISTS freezes_held bigint NOT NULL DEFAULT 0 CHECK (freezes_held >= 0),
    ADD COLUMN IF NOT EXISTS frozen_days date[] NOT NULL DEFAULT '{}',
    ADD COLUMN IF NOT EXISTS freeze_grants text[] NOT NULL DEFAULT '{}';

CREATE TABLE IF NOT EXISTS rule_sets (
    name  text  PRIMARY KEY CHECK (name <> ''),
    rules jsonb NOT NULL CHECK (jsonb_typeof(rules) = 'object')
);

CREATE TABLE IF NOT EXISTS rule_set_choice (
    single     boolean     PRIMARY KEY DEFAULT true CHECK (single),
    rule_set   text        NOT NULL CHECK (rule_set <> ''),
    decided_at timestamptz NOT NULL
);

INSERT INTO rule_sets (name, rules) VALUES ('default', '{"streak": {"freezesHeld": 2}}') ON CONFLICT (name) DO NOTHING;
