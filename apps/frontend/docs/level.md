# The level

**The page computes no level and no XP**: it draws what the server sends (`GetLevel`, the card, the stream's
`level_reached` and `xp_gained`) and what the server says each source of XP pays. The rules are the backend's (see
[Levels](../../backend/docs/levels.md)).

## Where it shows

- **The dock's line: the level's chip and a bar as wide as the dock** (the owner, 2026-11-16, over three placements shot
  at phone and desktop width). A bar that wide moves visibly as the player takes tiles; one 40px wide barely moved.
- **The chip says "Lv 12", never the bare number**, which read as a count beside the clicks.
- **The level uses lime (`--xp`)** for the chip, the XP bar and the level-up coin. The coin carries the number
  in dark ink. The [moment's](moments.md) OK button is white.
- **XP and clicks use the same stripe spacing.** The XP bar clips a full-width pattern so the stripes keep
  their width and angle as the bar fills in either reading direction.
- **No level beside the names in the chat, the roster or the board**: the streak and the worn title are already there.
- **Each XP gain shows on the line itself, and says why** (the owner, 2026-11-18: players did not see where their XP
  came from). Not a toast over the globe: the gain shows where the XP is, and covers nothing. A full-screen moment was
  too much.
  - Tile takes and direct hits on the Void count up separately as the player clicks. Other gains take the line
    immediately so players can see what a box paid even while they keep clicking.
  - The store times each gain even when a sheet covers the dock. Only the visible gain can extend its own timer,
    so switching from taking tiles to fighting the Void lets the hits show while the player keeps clicking.
  - A screen reader skips the per-click gains and announces all others.
- **The help bubble has no "?" icon**: a line holds two things at most (see [`DESIGN.md`](../DESIGN.md)). **A source
  added to the backend's [scale](../../backend/docs/levels.md#what-gives-xp) needs its line in `WAYS` and its reason in
  `XpGainPop`.**
- **The level-up moment names the kinds the raise unlocked, never the bonuses it filled**: those come as one grant on
  planet's stream, with no reason, and a box or a quiz paid at the same moment would be taken for it (see [the level-up
  bonus](../../backend/docs/levels.md#the-level-up-bonus)).

## The numbers

- **One read of `GetLevel` serves the whole page**, sent only with a session held, so it never makes one.
- **A gain moves the XP, never the level** (`gainedOn`): the level changes on `level_reached` alone, so the moment knows
  the level before it. Meanwhile the bar shows full.
- **A read sent before a raise or a gain never takes the level, or the XP, back down** (`newerLevel`).
- **The bar clamps** (`barOf`): the server sends the XP as it counts it, past the next threshold until the raise lands,
  or under the level's own after a stricter scale.
- **A guest draws no level**: its read answers the unlocks alone, for the bonus bar's locks. A signed-in account the
  server keeps no level for draws nothing until its first `level_reached`.
- **The fake keeps its own copy of the server's curve** (`fakeLevels.ts`): change both together.
