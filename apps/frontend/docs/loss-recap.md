# What the flag lost while you were away

**A player who comes back sees once what its flag lost while it was gone**: a card on the news line ("While you were
away"), the flag and the tiles it lost, the 3 flags that took the most, and Strike back. Built on 2026-12-04: on a day
a core player's flag loses 20% of its land or more, 30-39% of them quit, against 12-15% on a flat day, and the game
showed nothing of it.

## A return

- **The page keeps when it was last seen** (`clickplanet-last-seen` in local storage: the time and the flag played),
  every 30 seconds while it is visible, when it is hidden and when it closes (`useLossRecap`).
- **A return is a load, or a tab shown again, 10 minutes or more after that** (`domain/away.ts`, `AWAY_MS`): a look at
  another app is none. The page asks planet's `GetLossRecap` with that time and flag, once the map is up, with the
  identity token (a guest's too), and writes the time now at once, so one stay away is told once. A first visit asks
  nothing.
- **The server decides the rest** (the 72 hours, the floor, a reset, a switch of board or an arena between, a flag
  changed): see the backend's [loss recap](../../backend/docs/loss-recap.md). An answer on another board than the page
  draws shows nothing.

## The card

`RecapNews`, the news kind `recap`: one card at a time with the other news, the newest on top. It stays until it is
closed. Each taker's row and Strike back (the first taker's) fly the camera to the middle of its largest group
(`flyToTile`) and close the card. No click, charge or rule changes.

## With the push ask

**A page shows the recap or the push ask, never both** (`newsStore`'s `recapped` and `pushAsked`): the push ask is not
asked of the server in a page that showed a recap, and no recap is asked once the push ask showed. The push ask's own
rules are untouched.

## The fake

`comeBack(hours = 8)` writes a last time seen that many hours ago and reloads: the fake answers that the three largest
other flags took a tenth of their land, in the middle of it.

## Tests

`domain/away.test.ts`, `useLossRecap.test.ts` (a return, a first visit, a short look away, the time kept, another board,
after the push ask, a tab shown again), `RecapNews.test.tsx`, `usePushAsk.test.ts` (no ask after a recap).
