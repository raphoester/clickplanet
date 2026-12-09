# The chat

One chat per room, beside the lobby, the match and the result. The rules (who posts, what is refused, the reports,
the retention) are the backend's: [`../../countryclicker-backend/docs/chat.md`](../../countryclicker-backend/docs/chat.md).

## The panel

`src/app/chat/Chat.tsx` is a thin shell: the panel, its head and its data. The log, the composer and the peek are
ClickPlanet's, from `packages/ui/src/chat/` (see [Shared packages](../../../docs/packages.md)): `ChatLog`,
`ChatComposer`, `ChatToast`, `useNewLines`. A fix to one of them reaches both games.

- Open at first on a wide screen (`min-width: 760px`): docked at the bottom left, 320px wide. In the room's lobby it
  fills the left column under the room link instead (`lobby`, `.chat-lobby`). On a phone it starts closed, as a small
  "Chat" bar at the bottom left, and opens as a sheet. The head toggles it, with ClickPlanet's chevron at its right (up when folded, down when
  open), and counts the unread lines. The log and the composer are mounted only while it is open.
- It reads the room's last 200 lines (`GetHistory`), then listens (`ListenForMessages`). When the stream comes back after
  a drop, it reads the history again, so no line is lost (`openStream`'s `onResumed`, ClickPlanet's).
- **What the shared log gives**: it stays pinned to the bottom unless the guest scrolled up, and through a change of
  size (the keyboard); scrolled up, a "New messages" pill brings it back; lines from one sender in a row share one
  header; a new line flashes; opened with lines not seen, it opens on an "Unread" line.
- **The seen mark is the page's** (`seenUntil` in the shell), not the server's: a visit starts with everything read.
  The head's count is the lines after it that are not the guest's own. The first line said in an open, empty chat is
  read at once.
- **The folded bar and the match's dock share the bottom row on a phone.** The bar's width changes with its badge, so
  it publishes where it ends (`--chat-bar-end`, `useEdge` in `Chat.tsx`, only while folded on a phone), and the dock
  starts there and takes the rest of the row (`.click-dock` in `index.css`). The badge stops at "99+".
- **The peek**: on a phone with the chat closed, a new line shows over the page for 4 s (`ChatToast`); a tap opens the
  chat. It sits where ClickPlanet's does: over the globe, clear of what stands at the bottom. `Chat.css` puts it over
  the highest of the folded bar, the room's sheet (`--lobby-sheet-height`, published by `Room.tsx`) and the match's
  dock (`--dock-drawn-height`, published by the `Hud`), both with ClickPlanet's `useEdge`. The sheet's height stops
  210px under the top, so the peek never reaches the status. The result's card leaves an 84px band over the bar
  (`.result-overlay` in `index.css`).
- **A removed message** (`message_removed` on the stream) keeps its place and reads "This message has been deleted",
  as on ClickPlanet; the next read of the history leaves it out.
- **An address stays text.** ClickPlanet draws no link in a guest's message, and every player here is a guest
  (`links: false` in the shell's `author`).
- The composer: Enter sends, the text comes back when the server refuses it, a counter shows near 280 runes, and the
  foot says "as {name}". Only a guest with a seat in the room, or in its result, can post; the others read and see
  "Take a seat in this room to chat."
- The refusals show ClickPlanet's texts: too fast, refused, failed.
- **Off here, by props**: replies, reactions, GIFs, announcements, the flag, title, streak and crown beside a name, the
  player's card, the report's modal. This backend has none of them.
- The look is `packages/ui/src/chat/chat.css`; `Chat.css` holds the panel's shell and the tokens this app's copy of the
  tokens lacks, set on `.chat` and `.chat-toast`.

## Report and kick

- Every line from another guest has ClickPlanet's Report button (a flag). After a click it shows "Reported". The report
  goes to `ReportMessage`, with no modal.
- The room's owner (the first guest who arrived, then the next oldest) also sees Kick (a ×) on those lines, and a × on the
  other guests' seats in the room. Both ask once more before `KickPlayer`: the chat's with Kick / Keep, the seat's ×
  with ClickPlanet's `Modal` ("Kick Ana?") and its `HoldButton`, held for a second.
- A kicked guest's page reads `kicked` on its room state: it shows "You were removed from this room" and goes home. The
  server refuses that guest's clicks, bombs, rematch and chat in that room.
