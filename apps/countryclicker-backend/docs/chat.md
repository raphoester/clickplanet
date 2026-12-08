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
- `GetHistory{match_id}`: the room's newest 200 messages within the retention, oldest first. `ListenForMessages` sends
  each new one, and a `Heartbeat` every `httpServer.streamHeartbeat`. The page reads the history again each time its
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

## Storage and retention

Every message is a row in `chat.messages`, inserted before it is sent to the room's listeners: its room, the sender's
guest id, name and text, its address (`ip`) and browser (`user_agent`), `sent_at`. Postgres is the only copy, so the
messages survive a restart. The fanout (`internal/feed`) keeps nothing: a listener too slow is dropped, and its page
reads the history again.

**Personal data**: an address next to a text. The prune (`internal/prune`, ClickPlanet's `prune_usecase` pattern)
deletes the messages older than `chat.storage.retention` (720h, 30 days, ClickPlanet's), their reports with them, once
at boot and every `chat.storage.pruneInterval` (1h). It runs inside `cppg.CloseAfter`, so the pool closes after it.

## Reports

The DSA's notice and action, at its minimum. `ReportMessage{message_id}`: any guest reports any message kept. A message
gone is `NotFound`; a second report by the same guest is the first. A report is a row in `chat.reports` (message,
reporter, `reported_at`), joined to its message for the room, the sender and the text, and gone with it at the
retention.

There is no judge and no backoffice page: the owner reads the reports in psql on the box
(`docker compose exec postgres psql -U clickplanet -d countryclicker`), newest first, then acts (a kick is the room
owner's; the operator can delete a message with `DELETE FROM chat.messages WHERE id = '…'`). `postgres_message_store`'s
tests run this query, so it stays in step with the tables.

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

## Funnel

A guest's first message in a match is the step `chat_message` ([funnel](funnel.md)), counted with the match the guest
is in: the lobby's, the one playing, or the one whose result shows.

## Not copied from ClickPlanet

Mutes, raid mode, the Claude judge and the daily audit, the IP blocklist, GIFs, reactions, replies, the world room,
the operator's tools. A kick holds one room only; nothing follows a guest to another room.
