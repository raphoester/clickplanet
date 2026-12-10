# Arrivals (`internal/auth/internal/arrivals/`)

**Every account auth makes keeps how it came**: its source, the tag of the link, the host it came from, and, for a
player's address, the account of the player who sent it. The page is a Cloudflare Worker, Caddy sees only API calls,
Cloudflare's free analytics see no query string, and TikTok sends no referrer. So the server keeps it when it makes the
account, from what the browser says its first page was (see the frontend's
[Arrivals](../../frontend/docs/arrivals.md)).

- **Only a call that makes an account keeps it.** The landing goes with `CreateSession` and both sign-in completions,
  and is kept in the transaction that makes the account. A resumed session, a sign-in to an account that exists and a
  link keep nothing.
- **The source comes from the tag alone**: `t` TikTok, `y` YouTube, `r` a player's link (pressed), `v` the address a
  player's video shows (typed), and anything else `unknown`, since anybody can type a tag. The old `rc` and `yt` still
  count: links and descriptions already posted carry them.
- **The tag itself is kept too**, for every source, so a link made for one streamer is `unknown` and its tag names the
  stream. Only a short plain word is kept, so a typed tag cannot carry a sentence.
- **Auth knows no flag.** `?f=` is the game's, and the client keeps it to itself.
- **The recruiter is an account, never a name.** Auth asks no module, and player depends on auth, so the browser turns
  the name in the address into an account with player's public `GetPlayerByName`. An id that is not an account is no
  recruiter and fails no call, since anybody can type an address. Only a recruit (`r`, `v`) keeps one.
- **A recruitment has a table of its own** (`auth.recruitments`), so no other arrival has a recruiter column to leave
  empty.
- **The referrer is a host and nothing else**, checked again on the server. A path or a query can say who the player
  is.
- **An arrival outlives its account.** On auth's own `AccountDeleted`, the arrival's account is blanked and its source,
  tag, referrer and time are kept, so a day's count never shrinks. A recruiter's deletion blanks the recruiter and
  keeps the row, so the arrival still counts as one a player brought.
- **What it gets wrong**: a second account made in the same browser (after a sign-out, or a guest whose cookie lapsed)
  gets the first page's landing too.

## Counting them

**`auth.v1.AdminService/CountArrivals(since, until)`** counts the accounts made on each UTC day by source: counts, not
rows, so no account leaves auth. A source the enum holds and this build does not know refuses the read. The
backoffice's Lab reads it, and Claude calls it as `auth_count_arrivals`, the one call of auth's admin service an app's
token makes.

By hand, new accounts per day (UTC) by source, and how many took a tile again the next day (`back_next_day` is empty
until that day is over; an anonymized arrival never counts as back). On the box, with
`docker exec -i cp-postgres psql -U clickplanet -d clickplanet`:

```sql
SELECT a.day,
       a.source,
       count(*) AS new_accounts,
       CASE WHEN a.day + 1 < (now() AT TIME ZONE 'UTC')::date
            THEN count(*) FILTER (WHERE a.back) END AS back_next_day,
       CASE WHEN a.day + 1 < (now() AT TIME ZONE 'UTC')::date
            THEN round(100.0 * count(*) FILTER (WHERE a.back) / count(*)) END AS back_pct
FROM (
    SELECT (r.arrived_at AT TIME ZONE 'UTC')::date AS day,
           r.source,
           EXISTS (
               SELECT 1 FROM planet.ledger_events e
               WHERE e.account = r.account_id
                 AND e.taken_at >= ((r.arrived_at AT TIME ZONE 'UTC')::date + 1)::timestamp AT TIME ZONE 'UTC'
                 AND e.taken_at <  ((r.arrived_at AT TIME ZONE 'UTC')::date + 2)::timestamp AT TIME ZONE 'UTC'
           ) AS back
    FROM auth.arrivals r
) a
GROUP BY a.day, a.source
ORDER BY a.day, a.source;
```

Add `r.referrer` or `r.tag` to the inner select and to `GROUP BY` to split each source by host or by link.

Who brought the most new accounts in the last 14 days:

```sql
SELECT p.recruiter_id, count(*) AS recruits
FROM auth.recruitments p
JOIN auth.arrivals r ON r.id = p.arrival_id
WHERE p.recruiter_id IS NOT NULL AND r.arrived_at > now() - interval '14 days'
GROUP BY p.recruiter_id
ORDER BY recruits DESC;
```

**The push ask** keeps its steps beside the arrivals (`auth.push_asks`): see [Web push](../../../docs/web-push.md).
