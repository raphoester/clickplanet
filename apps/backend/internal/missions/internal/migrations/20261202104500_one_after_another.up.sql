-- A player's missions come one after another since 2026-12-02, with no day: each mission drawn to an account is a row,
-- numbered in the order drawn, with how far it went, when it was done and whether it was paid.
CREATE TYPE mission_kind AS ENUM ('take_for', 'take_from', 'take_in', 'take_from_in', 'catch_boxes', 'answer_quizzes',
    'bomb_in', 'shield_tiles', 'fortify_tiles');

CREATE TABLE drawn_missions (
    mission_id uuid         PRIMARY KEY,
    account_id uuid         NOT NULL,
    number     integer      NOT NULL CHECK (number > 0),
    kind       mission_kind NOT NULL,
    payload    jsonb        NOT NULL CHECK (jsonb_typeof(payload) = 'object'),
    drawn_at   timestamptz  NOT NULL,
    progress   integer      NOT NULL CHECK (progress >= 0),
    done_at    timestamptz,
    paid       boolean      NOT NULL,
    CHECK (NOT paid OR done_at IS NOT NULL),
    UNIQUE (account_id, number)
);

CREATE INDEX drawn_missions_recent ON drawn_missions (account_id, drawn_at);
CREATE INDEX drawn_missions_done ON drawn_missions (account_id) WHERE done_at IS NOT NULL;

-- The marks of the facts an account's missions counted: a fact told again at or below its mark counts nothing.
CREATE TABLE mission_marks (
    account_id                uuid        PRIMARY KEY,
    counted_takes_below       bigint      NOT NULL CHECK (counted_takes_below >= 0),
    counted_takes_below_index integer     NOT NULL CHECK (counted_takes_below_index >= 0),
    counted_bombs_below       bigint      NOT NULL CHECK (counted_bombs_below >= 0),
    counted_shields_below     bigint      NOT NULL CHECK (counted_shields_below >= 0),
    counted_fortifies_below   bigint      NOT NULL CHECK (counted_fortifies_below >= 0),
    counted_boxes_until       timestamptz,
    counted_answers_until     timestamptz
);

-- Every mission of every day's brief, numbered per account by its day and its place in the brief, drawn as its day
-- started. A mission done is done as its day started, so the missions done in the day that runs count against the cap
-- until the day's start is a day old, about its end; a mission not done lapses then too. A day the gamemaster never
-- told, of season 0's first rows, started on 2026-10-07. Days 19 to 21 of season 0 gave several accounts the same
-- mission id: each of those rows takes an id of its own, drawn from its account and the id shared.
INSERT INTO drawn_missions (mission_id, account_id, number, kind, payload, drawn_at, progress, done_at, paid)
SELECT CASE WHEN count(*) OVER (PARTITION BY drawn.id) > 1
            THEN md5(drawn.account_id::text || ':' || drawn.id::text)::uuid
            ELSE drawn.id END,
       drawn.account_id,
       row_number() OVER (PARTITION BY drawn.account_id ORDER BY drawn.starts_at, drawn.day, drawn.place),
       drawn.kind::mission_kind, drawn.payload, drawn.starts_at, drawn.progress,
       CASE WHEN drawn.progress >= drawn.goal OR drawn.paid THEN drawn.starts_at END, drawn.paid
FROM (
    SELECT (m.value->>'id')::uuid AS id, b.account_id, b.day, m.place, m.value->>'kind' AS kind,
           m.value->'payload' AS payload, (m.value->'payload'->>'goal')::bigint AS goal,
           COALESCE(d.starts_at, '2026-10-07 21:00:00+00') AS starts_at, COALESCE(p.progress, 0) AS progress,
           pay.mission_id IS NOT NULL AS paid
    FROM mission_briefs AS b
    CROSS JOIN LATERAL jsonb_array_elements(b.missions) WITH ORDINALITY AS m(value, place)
    LEFT JOIN mission_days AS d ON d.day_id = b.day
    LEFT JOIN mission_progress AS p
        ON p.day = b.day AND p.account_id = b.account_id AND p.mission_id = (m.value->>'id')::uuid
    LEFT JOIN mission_payments AS pay
        ON pay.day = b.day AND pay.account_id = b.account_id AND pay.mission_id = (m.value->>'id')::uuid
) AS drawn;

-- The furthest mark each account's days kept: the marks only grow.
INSERT INTO mission_marks (account_id, counted_takes_below, counted_takes_below_index, counted_bombs_below,
    counted_shields_below, counted_fortifies_below, counted_boxes_until, counted_answers_until)
SELECT takes.account_id, takes.counted_takes_below, takes.counted_takes_below_index, others.bombs, others.shields,
       others.fortifies, others.boxes, others.answers
FROM (
    SELECT DISTINCT ON (account_id) account_id, counted_takes_below, counted_takes_below_index
    FROM mission_sheets ORDER BY account_id, counted_takes_below DESC, counted_takes_below_index DESC
) AS takes
JOIN (
    SELECT account_id, max(counted_bombs_below) AS bombs, max(counted_shields_below) AS shields,
           max(counted_fortifies_below) AS fortifies, max(counted_boxes_until) AS boxes,
           max(counted_answers_until) AS answers
    FROM mission_sheets GROUP BY account_id
) AS others USING (account_id);

DROP TABLE mission_payments;
DROP TABLE mission_progress;
DROP TABLE mission_sheets;
DROP TABLE mission_briefs;
DROP TABLE mission_days;
