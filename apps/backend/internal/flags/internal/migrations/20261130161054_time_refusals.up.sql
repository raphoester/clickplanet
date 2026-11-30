-- A payment the rules refused for good, with why: asked again, its grant answers the same refusal. Until this
-- migration a refusal was kept as a taking back (time_takebacks), and the ones kept so stay so: asked again, each
-- answers as a payment taken back before it was heard.
CREATE TABLE time_refusals (
    grant_id   text        PRIMARY KEY,
    why        text        NOT NULL,
    refused_at timestamptz NOT NULL
);

-- The flag a payment held for opens stays open at least until then, from the release: a renewal's period runs from its
-- first payment, not from the approval. Null: the period alone.
ALTER TABLE time_held ADD COLUMN open_at_least_until timestamptz;
