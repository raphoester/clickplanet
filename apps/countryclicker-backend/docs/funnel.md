# Funnel

The funnel module keeps, in the schema `funnel` of the database `countryclicker`, what tells where players come from
and how far they get. ClickPlanet's arrivals (`auth.arrivals`) are the copy: the page tells the server, the server
writes a row.

| Table | Written when | Columns |
|---|---|---|
| `arrivals` | the page loads (`Arrive`) | guest, at, host (`countryclicker.com` or `.lol`), source (`?s=`), referrer (its host), `first` (the guest's first arrival) |
| `match_boards` | a match starts | match, board, at: the board the match plays, once a match |
| `beats` | every 30 s while the page shows (`Beat`) | guest, at: kept 30 days |
| `steps` | the matches report it | guest, step, match, `humans` (the guests in the match: 1 for a match against bots alone, more for a shared one), at: `first_click` and `ten_clicks` (a guest's 1st and 10th take **in one match**), `match_started`, `match_finished`, `rematch` (a press on Rematch, with the match that ended), `rematch_started` (a rematch's match starts, with its own match), `box_looted` (the guest's first box opened in a match), `spread_used`, `enclose_used`, `virus_used`, `shield_placed`, `refill_used` and `bomb_dropped` (the guest's first use of each charge in a match), `knocked_out` (the guest's nation went out), `ended_last_standing` (a match the guest played ended with one nation left; a match that reached its time has `match_finished` alone), `chat_message` (the guest's first chat message in the match: its lobby, while it plays, or under its result), and the room owner's `stopped_countdown`, `restarted_countdown`, `started_now` and `changed_settings` (once per match, with the lobby's match) |

Nobody joins a match once it plays, so `humans` is the same in every step of a match. A rematch plays in the same
room under its own match id, so each match of a room counts its own steps. A `rematch` step is the owner's "starts a
second match" press; `rematch_started` says the lobby it opened did play, and is kept only for the guests who had a seat
in the room's match before it: a guest who came to the lobby by Play, the list or a link plays a first match there. The steps kept before rooms were
shared have 1.

A guest is a token in the page's localStorage: a new browser or a cleared storage is a new guest. Each step is kept once
per guest and match. The matches report steps without waiting: a queue the module writes once a second, which drops a
step when it is full (logged) rather than slow a click.

A session is a guest's arrivals and beats with no gap of 5 minutes or more. Its length is its last row minus its first.

## What an arrival keeps

ClickPlanet's validators (`hostOf` and `tagOf` of its [arrivals](../../backend/docs/arrivals.md)), copied into
`internal/visit`: the server checks again what the page sent, and keeps `""` for what does not pass, never refusing the
call.

- `host` and `referrer` are a host name and nothing else: lower case, letters, digits, dots and hyphens, 253 at most. A
  path, a port or a whole address is `""`.
- `source` is a short plain word: lower case, 32 at most, letters, digits, `_` and `-`. Anything else is `""`, so a
  typed `?s=` cannot carry a sentence or a script.

## Limits and retention

- `Arrive` and `Beat` each have a bucket per caller's scope (its address over IPv4, its /64 over IPv6), by
  `cpconnect.NewRateLimitInterceptor`, with the defaults in code (`funnel/module.go`) and no line in the YAML:
  `funnel.arriveLimiter`, 0.5 a second and 20 in hand; `funnel.beatLimiter`, 2 a second and 60 in hand, which is 60
  pages open behind one address. Past it is `ResourceExhausted`, and the row is not kept.
- **The beats are kept 30 days** (`funnel.storage.beatRetention`, 720h): `internal/prune`, the chat's prune copied,
  deletes the older ones once at boot and every `funnel.storage.pruneInterval` (1h). A beat serves two columns of the
  daily read, the first session's length and the next-day return, and both are final two days after the newcomer
  came; 30 days leaves a month to read them again.
- **The arrivals, the steps and the boards are kept for good**: they are the counts, one row per page load or per
  guest, step and match, and `first` reads every arrival a guest ever made.
- **So the daily read is right for the last 29 days.** For an older day, the newcomers and every step's share stay
  right; the median first session reads 0 and the next-day return counts the arrivals alone.

## The daily read

Per day and per host and source of the newcomers' first arrival: how many came, the share who made 10 clicks in a
match, the share who finished their first match, the share whose first match was shared with other guests, the share who pressed Rematch on a match they finished, the
share who played a rematch after a press on Rematch, the median length of their first session (in seconds), and the share who came back the
next day. Paste it into psql on the box
(`docker compose exec postgres psql -U clickplanet -d countryclicker`).

`postgres_visit_store`'s tests run this query, so it stays in step with the tables.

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

Days are UTC (the box's postgres). The last day's "came back" is 0 until the next day ends.
