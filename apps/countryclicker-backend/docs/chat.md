# Chat

One chat per room, the lobby included, kept across the room's rematches (the same room id). It shows in the lobby,
the match and the result. A copy of ClickPlanet's chat ([its doc](../../backend/docs/chat.md)), trimmed to one room
channel: no world room, no GIFs, no reactions, no replies, no seen mark, no announcements, no AI judge.

## Who posts

`chat.v1.ChatService`, in the module `internal/chat`.

- `SendMessage{match_id, text}`: only a guest with a seat in the room posts: in its match (lobby or playing), or in
  the result it shows (`matches.Members`). No seat is `PermissionDenied`, and so is a guest the owner kicked
  ([matches](matches.md#the-owner-and-the-kick)). No room is `NotFound`. Bots never post.
- **A guest posts under its current name** (`guests.Callers`). The name is kept with the message: a rename shows on the
  next one, not on what it said before. (ClickPlanet reads the name by account at each show; a guest has no card.)
- `GetHistory{match_id}`: the room's newest 200 messages within the retention, oldest first, without the ones the
  operator removed ([Removals](#removals)). `ListenForMessages` sends each new one, a `message_removed` for each one
  removed, and a `Heartbeat` every `httpServer.streamHeartbeat`. The page reads the history again each time its
  stream opens. Anyone with the room's id reads, as anyone listens to its match.
- Each message carries its sender's guest id (`guest`: what `KickPlayer` names) and `mine` for the caller's own.

## What is refused at send

ClickPlanet's, copied:

- **Too fast**: `ResourceExhausted`, by `cpconnect.NewRateLimitInterceptor` before the message is decoded: a bucket per
  caller's scope (its address over IPv4, its /64 over IPv6; Caddy's `X-Real-IP`), `chat.rateLimiter` (0.33 a second,
  5 in hand).
- **A bad text**: `InvalidArgument`, "invalid chat message", never saying why: empty, over 280 characters (runes), not
  UTF-8, or with a letter of a historic script. Control characters are stripped.
- **A banned phrase**, however it is spelled (`cpphrases`, the same engine as the names): ClickPlanet's list,
  `messages.DefaultBannedPhrases` in `apps/backend`, copied into `generated/phrases/banned.txt` by `make phrases`,
  never kept by hand. `make check-phrases`, run in CI, fails when the copy differs from ClickPlanet's. Political talk
  stays ([moderation](../../../docs/moderation.md)).

## What is limited beside the send

Each its own bucket per caller's scope, by the same interceptor, with its default in code (`chat/module.go`) and no
line in the YAML:

- `ReportMessage`: `chat.reportLimiter`, one a minute, 3 in hand (ClickPlanet's reports, support's limiter).
  `ResourceExhausted`, "too many reports".
- `GetHistory`: `chat.historyLimiter`, 2 a second, 30 in hand: a page reads it once each time its stream opens, and
  one address can hold a whole room. `ResourceExhausted`, "too many reads of the history".

## Storage and retention

Every message is a row in `chat.messages`, inserted before it is sent to the room's listeners: its room, the sender's
guest id, name and text, its address (`ip`) and browser (`user_agent`), `sent_at`. Postgres is the only copy, so the
messages survive a restart. The fanout (`internal/feed`) keeps nothing: a listener too slow is dropped, and its page
reads the history again.

**Personal data**: an address next to a text. The prune (`internal/prune`, ClickPlanet's `prune_usecase` pattern)
deletes the messages older than `chat.storage.retention` (720h, 30 days, ClickPlanet's), their reports and their
removals with them, once
at boot and every `chat.storage.pruneInterval` (1h). It runs inside `cppg.CloseAfter`, so the pool closes after it.

## Reports

The DSA's notice and action, at its minimum. `ReportMessage{message_id}`: any guest reports any message kept. A message
gone is `NotFound`; a second report by the same guest is the first. A report is a row in `chat.reports` (message,
reporter, `reported_at`), joined to its message for the room, the sender and the text, and gone with it at the
retention.

**Each report is a line in the log, at Warn**: `chat message reported`, with the message, its room, its sender and the
reporter, ids alone (`internal/log_reports`, a decorator of the store; the text stays in postgres). A second report by
the same guest logs nothing. On the box: `journalctl CONTAINER_TAG=cc-backend -p warning`.

There is no judge and no backoffice page: the owner reads the reports in psql on the box
(`docker compose exec postgres psql -U clickplanet -d countryclicker`), newest first, then acts: a kick is the room
owner's, a removal is the operator's ([Removals](#removals)). `postgres_message_store`'s tests run this query, so it
stays in step with the tables.

```sql
SELECT r.reported_at,
       m.room,
       m.guest AS sender,
       m.name,
       m.text,
       m.sent_at,
       m.ip,
       r.reporter,
       count(*) OVER (PARTITION BY r.message) AS reports
FROM chat.reports r
JOIN chat.messages m ON m.id = r.message
ORDER BY r.reported_at DESC
LIMIT 100;
```

A sender's other messages: `SELECT sent_at, room, name, text FROM chat.messages WHERE guest = '…' ORDER BY sent_at`.

## Removals

ClickPlanet's `chat.removals`, without its admin call: this backend has no admin listener, so the operator writes the
row in psql, with the message's id from the report.

```sql removal
INSERT INTO chat.removals (message) VALUES ('…');
```

- **The row stays, as evidence**: a removal is a row of its own (`message`, `removed_at`, `seq`), never a delete. The
  prune deletes it with its message. Never `DELETE FROM chat.messages`: the open pages are not told of it, and the
  report goes with the message.
- **Nobody is shown it again**: `GetHistory` leaves a removed message out.
- **Every open page of its room is told**: `internal/removals` reads the removals newer than the last one it told,
  every `chat.storage.removalInterval` (5s, the default in code), and each stream of the room sends
  `message_removed{message_id}`. The first read after a boot tells nobody: the history leaves those out already. Each
  removal told is a Warn line, `chat message removed`.
- The page drops the message when it handles `message_removed`; until it does, the message goes at its next read of the
  history.

## Funnel

A guest's first message in a match is the step `chat_message` ([funnel](funnel.md)), counted with the match the guest
is in: the lobby's, the one playing, or the one whose result shows.

## Not copied from ClickPlanet

Mutes, raid mode, the Claude judge and the daily audit, the IP blocklist, GIFs, reactions, replies, the world room,
the operator's tools, the moderation history, a removed message kept in its place with no text. A kick holds one room only; nothing follows a guest to another room.
