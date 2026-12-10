# Chat

**One chat per room, the lobby included, kept across the room's rematches.** It is ClickPlanet's chat
([its doc](../../backend/docs/chat.md)) trimmed to one room: no world room, GIFs, reactions, replies, seen mark,
announcements, mutes, raid mode, Claude judge or audit, IP blocklist, nor operator tools. A kick holds one room only.

- **Only a guest with a seat in the room posts**: in its match, or in the result it shows (`matches.Members`). A guest
  the owner kicked is refused too ([matches](matches.md#the-owner-and-the-kick)). Bots never post. Anyone with the room's
  id reads.
- **A message keeps the name it was sent under**: a rename shows on the next one. ClickPlanet reads a name by account at
  each show; a guest has no card to read.
- **The page reads the history again each time its stream opens**: the fanout keeps nothing, and a listener too slow
  is dropped.
- **What is refused at send is ClickPlanet's**: the rate limit, the length, a historic script, and the banned phrases,
  however spelled (`cpphrases`). The list is ClickPlanet's `messages.DefaultBannedPhrases`, copied by `make phrases`,
  **never kept by hand**: `make check-phrases`, in CI, fails when the copy differs. Political talk stays
  ([moderation](../../../docs/moderation.md)).
- **`ReportMessage` and `GetHistory` have buckets of their own**, with defaults in code. A page reads the history once
  each time its stream opens, and one address can hold a whole room.

## Storage and retention

**Postgres is the only copy**: a message is inserted before it is sent, so the messages survive a restart. **A message
is personal data**: its sender's address and browser sit beside its text. The prune deletes the messages older than
30 days (ClickPlanet's retention), their reports and removals with them, at the boot and every hour.

## Reports

**The DSA's notice and action, at its minimum**: any guest reports any message kept. A second report by the same guest
is the first. **Each report is a Warn line** (`chat message reported`, ids alone; the text stays in postgres), so
`journalctl CONTAINER_TAG=cc-backend -p warning` shows them.

There is no judge and no backoffice page: the owner reads the reports in psql on the box
(`docker compose exec postgres psql -U clickplanet -d countryclicker`), then acts: a kick is the room owner's, a removal
the operator's. The tests of `postgres_message_store` read and run this block and the removal below: keep this one the
first `sql` block of this doc.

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

**The operator removes a message by writing a row in psql**, with the message's id from the report: this backend has no
admin listener.

```sql removal
INSERT INTO chat.removals (message) VALUES ('…');
```

- **The row stays, as evidence**: a removal is a row of its own, never a delete. **Never `DELETE FROM chat.messages`**:
  the open pages are not told, and the report goes with the message.
- **Every open page of the room is told within 5 s**: a poller reads the removals newer than the last one told, and
  each stream sends `message_removed`. The history leaves a removed message out.
