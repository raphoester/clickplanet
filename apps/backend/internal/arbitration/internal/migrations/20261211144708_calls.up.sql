CREATE TYPE task AS ENUM ('flag_submission', 'chat_report');
CREATE TYPE call_origin AS ENUM ('live', 'backfilled');

CREATE TABLE texts (
    hash bytea PRIMARY KEY,
    text text NOT NULL
);

CREATE TABLE calls (
    id uuid PRIMARY KEY,
    task task NOT NULL,
    subject text NOT NULL,
    origin call_origin NOT NULL,
    model text NOT NULL,
    effort text NOT NULL,
    max_tokens bigint NOT NULL,
    schema_hash bytea NOT NULL REFERENCES texts (hash),
    content jsonb NOT NULL,
    answer text NOT NULL,
    stop_reason text NOT NULL,
    input_tokens bigint NOT NULL,
    cache_write_tokens bigint NOT NULL,
    cache_read_tokens bigint NOT NULL,
    output_tokens bigint NOT NULL,
    dollars double precision NOT NULL,
    asked_at timestamptz NOT NULL,
    answered_at timestamptz NOT NULL,
    erased_at timestamptz
);

CREATE INDEX calls_by_subject ON calls (task, subject, asked_at DESC);

CREATE TABLE call_instructions (
    call_id uuid NOT NULL REFERENCES calls (id),
    position integer NOT NULL,
    hash bytea NOT NULL REFERENCES texts (hash),
    cached boolean NOT NULL,
    PRIMARY KEY (call_id, position)
);
