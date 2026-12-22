# What the flag lost while you were away

**A player who comes back sees once what its flag lost while it was gone**: a card on the news line, the flags that
took the most, and Strike back, which flies the camera there. Why: on a day a core player's flag loses 20% of its land
or more, 30-39% of them quit, against 12-15% on a flat day, and the game showed nothing of it.

- **The account keeps when it was last seen**, with the flag played: a `flagPlayed` [guide](guides.md) mark, keyed
  by the flag, at most every 5 minutes while visible, and when hidden and when closed. The newest mark of any browser
  counts. The page asks nothing until the marks are known.
- **A return is a load, or a tab shown again, 10 minutes or more after that** (`AWAY_MS`): a look at another app is
  none. A first visit asks nothing.
- **The page writes the time now as soon as it asks**, so one stay away is told once. It makes one attempt per
  return. A timeout or connection failure skips that card because retrying could repeat three days of ledger
  work while the player is already back on the map.
- **The server decides the rest** (the window, the floor, a change of map, a change of flag): see the backend's [loss
  recap](../../backend/docs/loss-recap.md). An answer on another board than the page draws shows nothing.
- **A page shows the recap or the push ask, never both** (`newsStore`'s `recapped` and `pushAsked`).
