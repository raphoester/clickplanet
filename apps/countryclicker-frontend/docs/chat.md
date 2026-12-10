# The chat

One chat per room, beside the lobby, the match and the result. The rules (who posts, what is refused, the reports,
the retention) are the backend's: [`../../countryclicker-backend/docs/chat.md`](../../countryclicker-backend/docs/chat.md).

- **`src/app/chat/Chat.tsx` is a thin shell around ClickPlanet's log and composer** (`ChatLog`, `ChatComposer`,
  `ChatToast`, `useNewLines` from `packages/ui`; see [Shared packages](../../../docs/packages.md)). A fix to one of them
  reaches both games. What this backend lacks is turned off by props: replies, reactions, GIFs, announcements, the
  flag, title, streak and crown beside a name, the player's card, the report's modal.
- **The history is read again when the stream comes back after a drop** (`onResumed`, ClickPlanet's), so no line is
  lost.
- **The seen mark is the page's, not the server's** (`seenUntil`): a visit starts with everything read.
- **An address stays text** (`links: false`): ClickPlanet draws no link in a guest's message, and every player here is a
  guest.
- **The folded bar and the match's dock share the bottom row on a phone.** The bar's width changes with its badge, so
  it publishes where it ends (`--chat-bar-end`, ClickPlanet's `useEdge`), and the dock takes the rest of the row.
- **The peek sits over the highest of what stands at the bottom**: the folded bar, the room's sheet
  (`--lobby-sheet-height`) and the match's dock (`--dock-drawn-height`), each published with `useEdge`.
- **Kick asks once more**: the room's owner sees Kick on other guests' lines and a × on their seats, and both confirm
  before `KickPlayer` (the seat's with ClickPlanet's `HoldButton`). A kicked guest's page reads `kicked` on its room
  state, says so and goes home.
