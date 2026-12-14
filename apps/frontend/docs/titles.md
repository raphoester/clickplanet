# Titles

**The server decides the titles and keeps them; the page draws what it sends, in its order** (see the backend's
[Progression](../../backend/docs/progression.md)). Only the highest rank of each track is ever sent, shown or worn, so
the client never filters, and one take that jumps two ranks is one unlock.

- **A title this build does not know still shows**: an unknown track in Conquest's colors with its steps as bare
  numbers, and an id with no picture as its name's first letter in silver. So a new title shows before its art ships.
- **A season's title is read from its id** (`season_<n>_<kind>`), so a season to come needs no build. Its scroll's
  zero is drawn narrower than the S: Luckiest Guy's round 0 read as "SO".
- **Each medal names its SVG masks with `useId`**: two medals on one page cannot share one. **Its colors are set
  through `style`**: an SVG presentation attribute does not resolve `var()`.
- **The unlock comes live on progression's stream, opened only for a signed-in account, and only with a token the page
  holds, never a mint.** The server reads the token as the stream opens, so the page checks it every second and opens
  the stream again when it changes. `Unauthenticated` stops the stream until a new token comes.
- **Nothing closes the unlock before it landed, and a click beside it never does**: a player spamming the globe would
  dismiss it unseen. A title earned while no tab is open is never announced: it is simply there.
- **The worn title is a badge**, kept by account in the badges store, and updated at once for the player's own account
  (see [Badges](badges.md)).
- **"Fought for" and "Fought against" open closed**: open, a player of 30 countries had two lists longer than the
  screen.
- **A track shows three whole medals, a third of the card each, and scrolls by whole columns**: a title's name is
  the reward, so the card's edge never cuts one. A name wraps to two lines; when one still does not fit, every
  track's names step down one size, so the cards keep one size. The fit is measured once the fonts have loaded.
- **UI copy is not documentation**: the card and the tab say nothing of the rules ("one per track"). What is drawn is
  the rule.

## The moment's frame

**The unlock is a [moment](moments.md) on the shared frame.** "Wear it" is gold (wearing a title), and Close is the
navy second choice beside it, as wide and in the same size of type.
