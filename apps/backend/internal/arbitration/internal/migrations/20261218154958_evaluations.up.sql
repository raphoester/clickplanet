-- Only the task's own code reads these anonymized inputs to its decision rule.
ALTER TABLE calls ADD COLUMN replay_context bytea;

-- Task and decision numbers are the stable numbers in arbitration.v1. A cheating report has
-- no live call. It carries a small, anonymized summary of the antibot's frozen case instead.
CREATE TABLE eval_cases (
    id uuid PRIMARY KEY,
    task smallint NOT NULL CHECK (task IN (1, 2, 3)),
    subject text NOT NULL,
    captured_at timestamptz NOT NULL,
    call_id uuid UNIQUE REFERENCES calls (id),
    backfilled boolean NOT NULL,
    evidence text NOT NULL DEFAULT '',
    observed_at timestamptz,
    original smallint NOT NULL DEFAULT 0,
    resolved smallint NOT NULL DEFAULT 0,
    needs_opinion boolean NOT NULL DEFAULT false,
    sensitive boolean NOT NULL DEFAULT false,
    summary text NOT NULL DEFAULT '',
    reference smallint NOT NULL DEFAULT 0,
    independent boolean NOT NULL DEFAULT false,
    note text NOT NULL DEFAULT '',
    pinned boolean NOT NULL DEFAULT false,
    split text CHECK (split IN ('tuning', 'holdout')),
    skipped boolean NOT NULL DEFAULT false,
    revision integer NOT NULL DEFAULT 0,
    reviewed_at timestamptz,
    erased boolean NOT NULL DEFAULT false,
    UNIQUE (task, subject),
    CHECK ((task = 3) = (call_id IS NULL))
);

CREATE INDEX eval_cases_refresh ON eval_cases (task, observed_at NULLS FIRST, captured_at DESC)
    WHERE NOT erased;
CREATE INDEX eval_cases_recent ON eval_cases (task, captured_at DESC, subject DESC);

-- The active prompt comes from the game module, including when there has been no call since a deploy.
CREATE TABLE eval_policies (
    task smallint PRIMARY KEY,
    policy jsonb NOT NULL,
    fingerprint text NOT NULL
);

CREATE TABLE eval_runs (
    id uuid PRIMARY KEY,
    task smallint NOT NULL,
    started_at timestamptz NOT NULL,
    tuning boolean NOT NULL,
    baseline jsonb NOT NULL,
    candidate jsonb NOT NULL,
    request_hash text NOT NULL,
    max_dollars double precision NOT NULL CHECK (max_dollars > 0)
);

CREATE INDEX eval_runs_recent ON eval_runs (task, started_at DESC);

-- No copies of prompts, pictures or chat logs. Keep the answer only until the task interprets it.
-- Reserve a worst-case price before network I/O. An interrupted attempt is never silently rebilled.
CREATE TABLE eval_attempts (
    id uuid PRIMARY KEY,
    case_id uuid NOT NULL REFERENCES eval_cases (id),
    run_id uuid REFERENCES eval_runs (id),
    kind text NOT NULL CHECK (kind IN ('opinion', 'audit', 'calibration', 'baseline', 'candidate')),
    pass smallint NOT NULL DEFAULT 0,
    expected smallint NOT NULL DEFAULT 0,
    pinned boolean NOT NULL DEFAULT false,
    exact_step boolean NOT NULL DEFAULT false,
    created_at timestamptz NOT NULL,
    status text NOT NULL DEFAULT 'queued' CHECK (status IN ('queued', 'running', 'answered', 'done', 'failed')),
    started_at timestamptz,
    model text NOT NULL DEFAULT '',
    policy text NOT NULL DEFAULT '',
    answer text NOT NULL DEFAULT '',
    decision smallint NOT NULL DEFAULT 0,
    reason text NOT NULL DEFAULT '',
    dollars double precision NOT NULL DEFAULT 0 CHECK (dollars >= 0),
    input_tokens bigint NOT NULL DEFAULT 0,
    output_tokens bigint NOT NULL DEFAULT 0,
    CHECK ((kind IN ('opinion','audit','calibration')) = (run_id IS NULL)),
    UNIQUE (run_id, case_id, kind, pass)
);

CREATE UNIQUE INDEX one_opinion ON eval_attempts (case_id) WHERE run_id IS NULL;
CREATE INDEX eval_attempts_queue ON eval_attempts (status, created_at) WHERE status IN ('queued','running','answered');
CREATE INDEX eval_attempts_spend ON eval_attempts (started_at);

-- A takedown also removes anything a reviewer or a shadow judge may have quoted. Keep only the
-- non-content facts of a paid run, invalidate its result, and prevent future imports and replays.
CREATE FUNCTION erase_evaluation() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
    NEW.replay_context := NULL;
    UPDATE eval_cases SET erased = true, note = '', summary = '', reference = 0, resolved = 0,
        needs_opinion = false, revision = revision + 1 WHERE call_id = NEW.id;
    UPDATE eval_attempts SET status = 'failed', answer = '', reason = '', decision = 0
        WHERE case_id = NEW.id;
    RETURN NEW;
END;
$$;

CREATE TRIGGER erase_evaluation BEFORE UPDATE OF erased_at ON calls
    FOR EACH ROW WHEN (NEW.erased_at IS NOT NULL) EXECUTE FUNCTION erase_evaluation();
