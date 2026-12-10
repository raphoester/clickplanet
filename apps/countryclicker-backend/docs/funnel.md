# Funnel

**The funnel keeps where players come from and how far they get**, in the schema `funnel`. It is ClickPlanet's
arrivals pattern, copied: the page tells the server, the server writes a row.

- **The steps are a match's** (`funnel.steps`): a guest's first and tenth take in one match, the start, the end, a
  press on Rematch, a first use of each charge, the owner's controls, and more. **Each step is kept once per guest and
  match.** A rematch has its own match id, so each match of a room counts its own steps. `humans` is the same in every
  step of a match, since nobody joins a match that plays.
- **`rematch_started` is kept only for the guests who had a seat in the match before it**: a guest who came to the
  lobby by Play, the list or a link plays a first match there.
- **The matches never wait for the funnel**: they hand a step to a queue written once a second, which drops a step when
  it is full (logged) rather than slow a click.
- **What the page sends is checked again, and never refused** (ClickPlanet's `hostOf` and `tagOf`, copied into
  `internal/visit`): a host or a referrer is a host name alone, a source a short plain word (`?s=`); anything else is
  kept as `""`. So a typed `?s=` cannot carry a sentence or a script.
- **`Arrive` and `Beat` have a rate limit each per caller's scope**, with defaults in code and no line in the YAML. The
  beats' bucket holds 60 pages open behind one address.
- **A session is a guest's arrivals and beats with no gap of 5 minutes or more.**

## Retention

- **The beats are kept 30 days**, pruned at the boot and every hour. They serve two columns of the daily read, the
  first session's length and the next-day return, and both are final two days after the newcomer came.
- **The arrivals, the steps and the match boards are kept for good**: they are the counts, one row per page load or
  per guest, step and match.
- **So the daily read is right for the last 29 days.** On an older day the newcomers and the steps' shares stay right,
  the median first session reads 0, and the next-day return counts the arrivals alone.

## The daily read

Per day (UTC), and per host and source of the newcomers' first arrival: the newcomers, the shares who made 10 clicks in
a match, finished their first match, had a first match shared with other guests, pressed Rematch, played a rematch
after a press, the median first session in seconds, and the share who came back the next day. The last day's "came
back" is 0 until the next day ends.

Paste it into psql on the box (`docker compose exec postgres psql -U clickplanet -d countryclicker`). The tests of
`postgres_visit_store` read this block and run it, so it stays in step with the tables: keep it the first `sql` block
of this doc.

```sql
WITH newcomers AS (
    SELECT guest, at, at::date AS day, host, source
    FROM funnel.arrivals
    WHERE first
),
seen AS (
    SELECT guest, at FROM funnel.arrivals
    UNION ALL
    SELECT guest, at FROM funnel.beats
),
marked AS (
    SELECT guest, at,
           CASE WHEN at - lag(at) OVER (PARTITION BY guest ORDER BY at) < interval '5 minutes' THEN 0 ELSE 1 END AS starts
    FROM seen
),
numbered AS (
    SELECT guest, at, sum(starts) OVER (PARTITION BY guest ORDER BY at) AS session
    FROM marked
),
first_sessions AS (
    SELECT guest, extract(epoch FROM max(at) - min(at)) AS seconds
    FROM numbered
    WHERE session = 1
    GROUP BY guest
),
first_matches AS (
    SELECT DISTINCT ON (guest) guest, match_id, humans
    FROM funnel.steps
    WHERE step = 'match_started'
    ORDER BY guest, at
)
SELECT n.day,
       n.host,
       n.source,
       count(*) AS newcomers,
       round(avg((EXISTS (
           SELECT 1 FROM funnel.steps s WHERE s.guest = n.guest AND s.step = 'ten_clicks'
       ))::int), 3) AS ten_clicks,
       round(avg((EXISTS (
           SELECT 1 FROM first_matches f JOIN funnel.steps s ON s.guest = f.guest AND s.match_id = f.match_id
           WHERE f.guest = n.guest AND s.step = 'match_finished'
       ))::int), 3) AS finished_first_match,
       round(avg((EXISTS (
           SELECT 1 FROM first_matches f WHERE f.guest = n.guest AND f.humans > 1
       ))::int), 3) AS shared_first_match,
       round(avg((EXISTS (
           SELECT 1 FROM funnel.steps s WHERE s.guest = n.guest AND s.step = 'rematch'
       ))::int), 3) AS pressed_rematch,
       round(avg((EXISTS (
           SELECT 1 FROM funnel.steps s
           WHERE s.guest = n.guest AND s.step = 'rematch_started' AND EXISTS (
               SELECT 1 FROM funnel.steps p WHERE p.guest = s.guest AND p.step = 'rematch' AND p.at <= s.at
           )
       ))::int), 3) AS played_rematch,
       percentile_cont(0.5) WITHIN GROUP (ORDER BY fs.seconds) AS median_first_session_s,
       round(avg((EXISTS (
           SELECT 1 FROM seen r WHERE r.guest = n.guest AND r.at::date = n.day + 1
       ))::int), 3) AS came_back_next_day
FROM newcomers n
LEFT JOIN first_sessions fs ON fs.guest = n.guest
GROUP BY n.day, n.host, n.source
ORDER BY n.day DESC, newcomers DESC;
```
