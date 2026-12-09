# The chat

One chat per room, beside the lobby, the match and the result. The rules (who posts, what is refused, the reports,
the retention) are the backend's: [`../../countryclicker-backend/docs/chat.md`](../../countryclicker-backend/docs/chat.md).

## The panel

`src/app/chat/Chat.tsx`, copied from ClickPlanet's chat panel and trimmed to one room.

- Open at first on a wide screen (`min-width: 760px`): docked at the bottom left, 320px wide. In the room's lobby it
  fills the left column under the room link instead (`lobby`, `.chat-lobby`). On a phone it starts closed, as a small
  "Chat" bar at the bottom left, and opens as a sheet. The head toggles it, with ClickPlanet's chevron at its right (up when folded, down when
  open), and counts the unread lines. The composer's field is sized only while it shows.
- It reads the room's last 200 lines (`GetHistory`), then listens (`ListenForMessages`). When the stream comes back after
  a drop, it reads the history again, so no line is lost (`openStream`'s `onResumed`, ClickPlanet's).
- The log stays pinned to the bottom unless the guest scrolled up. Lines from one sender in a row share one header
  (`startsGroup` in `src/domain/chatLog.ts`).
- The composer is ClickPlanet's: Enter sends, the text comes back when the server refuses it, a counter shows near 280
  runes, and the foot says "as {name}". Only a guest with a seat in the room, or in its result, can post; the others
  read and see "Take a seat in this room to chat."
- The refusals show ClickPlanet's texts: too fast, refused, failed.

## Report and kick

- Every line from another guest has Report. After a click it says "Reported". The report goes to `ReportMessage`.
- The room's owner (the first guest who arrived, then the next oldest) also sees Kick on those lines, and a × on the
  other guests' seats in the room. Both ask once more before `KickPlayer`: the chat's with Kick / Keep, the seat's ×
  with ClickPlanet's `Modal` ("Kick Ana?") and its `HoldButton`, held for a second.
- A kicked guest's page reads `kicked` on its room state: it shows "You were removed from this room" and goes home. The
  server refuses that guest's clicks, bombs, rematch and chat in that room.
