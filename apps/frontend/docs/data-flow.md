# Data flow

1. `main.tsx` reads the board the map plays (see [The board the page draws](board-reload.md)), and `createGlobe` fetches
   that board's files in parallel **before it makes any GPU resource**, so an abandoned load never opens a context.
2. The counts and the fortresses are read at once, and the map batches with them. `createGlobe` resolves on the counts,
   and a tile is clicked only once every batch is read: see [The counts are the server's](counts.md).
3. Live changes come on the planet stream, batched every 100 ms, into `MapTiles`. The tiles reach the globe without
   React; the leaderboard reaches React as samples.
4. A click paints at once and is undone if the server refuses it: see [Rolling back a refused click](click-rollback.md).

## A refused click

- **A throttled click shakes the meter, with no dialog.** A player hits the wall mid-burst, the meter already says
  why, and a dialog there was annoying.
- **Each other refusal raises a flag, not a queue** (`useRefusedClicks`), and its modal reads it. The globe reports
  every refused click, so a burst is one thing to say, once.
- **`reportClickFailure` is split out of the click handler to be tested**: a refusal sent to the wrong dialog leaves a
  working page giving the wrong advice.
- **Closing the VPN modal only closes it.** That refusal does not clear by itself (the player must change network), so
  the next click raises it again.
- **The ban modal says until when, and gives no reason**: the server sends none. A bomb or a shield refused for a ban
  raises it too.
- **The warning before a ban for several accounts cannot be dismissed**, so the player cannot say it was missed. It is
  not a refusal: the clicks still go through. Only a hold of 2 s closes it, and only once `acknowledgeWarning` succeeds.
- **The antibot's notice (another account played from this connection) is shown nowhere.** The stream still sends it
  and the store keeps it, but no component reads it. Its modal shipped and was deleted the same day: a player could not
  close it and was stuck behind it. Do not show a notice the player cannot close.

## The click meter

- **Cool silver links the click count to its meter and refills.** The count and fill turn red at three whole clicks
  or fewer. Below one click, a red outline keeps the empty track visible. Negative counts keep the trap color.
- **Its shape is the server's policy**: one pip per click in the burst (one bar past 12), refilled at the server's
  rate. A change of the rule set's `clicks.burst` reaches it with no release.
- **The refill is one CSS custom property written per frame**, and each pip works out its own share with `clamp()`.
  The count, the colour and the aria value are written only when the whole number changes. So the meter renders when the
  server says something, not as the bucket fills: the WebGL scene beside it wants the main thread.
- **It shows no seconds per click.** The rate is the pace of the last click, and a change of flag moves it only at the
  next click (see the backend's toll), so a time worked out from it would be wrong exactly when the player looks.
- **Nothing is offered without the server's number.** A guest is offered "clicks 2× faster" only with
  `ClickBudget.linkedMultiplier` and sign-in on, and the pitch lists only what the game does today, never what is
  planned.
- **It says when someone else spends from the bucket** (`ClickBudget.sharedWith`): guests behind one address share one
  bank, so a count can drop by clicks this player never made.
- **The chip, the countdown and the sign-in offer are a line beside the meter, never inside it**, so `role="meter"`
  stays a leaf. The offer shows in the line only where it fits; else it is in "Your clicks" and the Sign in tab.
- **The dock's width is set, not grown** (`--dock-width`): shrink-to-fit gave the widest part the say, and the others
  trailed dead space.
