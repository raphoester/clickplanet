# Data flow

1. `main.tsx` reads the board the map plays as it loads (a `GetMap` of the first tile, `BoardChanges.choose`: see
   [The board the page draws](board-reload.md)), and `useGlobe` calls `createGlobe` with it, which fetches that board's
   runs (and rebuilds the tile positions from them, see [Tile positions](tile-positions.md)), its borders, its border
   lines and its terrain — in parallel, and before allocating any GPU resource, so an abandoned load never opens a
   context. Everything sized from the tiles reads the board (see [Sized by the board](board-scale.md)). A later answer
   naming another board reloads the page.
2. The server's counts (`GetHoldings`) and the fortresses are read at once, and
   the map batches start with them, eight at a time (see
   [`src/backends/`](backends.md)). **`createGlobe` resolves on the counts**:
   the painted flags, the leaderboard, a flight in orbit and the territory card
   work from there, and the menu and the other controls show. Until then
   `useGlobe` stays `loading`. A count read that fails after its retries fails
   the whole globe, and an abandoned one disposes it. On ready,
   `publishLeaderboard` shows the full board at once rather than up to a sample
   later. **A tile is clicked only once every batch is read**: `PlayScreen`
   shows the loading card with the share read until the frame that draws them
   all, and the painted flags appear all at once. Each batch
   brings its tiles' shields too (see [Shields](shields.md)). See [The counts
   are the server's](counts.md).
3. Live updates arrive over the `ListenForEvents` stream, batched every 100 ms,
   into `MapTiles`, which takes a value for a tile only when it is newer than the
   tile's; the counts arrive as `holdings_changed`, at most once a second.
4. Whatever the tiles report as changed is painted. The leaderboard is ranked
   from the server's counts only — then handed to `useLeaderboardFeed`, which
   publishes it to React twice a second.
5. A click paints optimistically and POSTs; the server's echo confirms it later.
   A refused click is taken back off the map. A throttled one bumps `refusals` in
   `useRefusedClicks` (`clicks/refusedClicksStore.ts`, see [Stores](stores.md)),
   and `ClickBudgetMeter` shakes and flashes red once per bump — a
   dialog here was annoying, since a player hits the wall mid-burst and the meter
   already says why. The other three raise a flag in the same store, and
   `BannedModal`, `VPNBlockedModal` or `SessionUnavailableModal` reads its own and
   shows. The globe reports
   every refused click, so those flags hold one value and are not a queue — a burst
   is one thing to say, once.
   `reportClickFailure` in `globe.ts` is the five-way branch that picks which,
   split out of the click handler because it is the one piece of that handler
   worth testing: sending a refusal to the wrong dialog leaves a working page
   giving the wrong advice.

   Dismissing `VPNBlockedModal` only closes it. Unlike a spent bucket, that
   refusal does not clear on its own — the player has to change network — so the
   next click raises it again.

   **`BannedModal` says until when** (`describeEnd`, `app/endTime.ts`, the chat mute's words: the
   time under 20 hours, then the day, and the year when it is not this one), and
   links the terms' "Play fair" section in a new tab (`GAME_RULES`,
   `/terms#play-fair`). It gives no reason, on purpose: the server sends none.
   Bombs and shields refused for a ban raise it too (`reportClaimFailure`).

   **`WarningModal` warns once before a ban for playing several accounts.** It is not a refusal: the clicks still go
   through. The antibot's stream sends the warning (`useWarningFeed` puts it in `useWarning`). **It cannot be
   dismissed**, so the player cannot say it was missed: no ×, and Escape and the backdrop leave it open. "Hold to
   confirm" (`HoldButton`) must be held 2 seconds (`ACKNOWLEDGE_HOLD_MS`), mouse, finger, or Space or Enter, while a
   gold fill grows under it; a click or an early release does nothing. Then it calls `acknowledgeWarning` and closes
   when the call succeeds; a failed call keeps it open.

   **The antibot's notice is shown nowhere.** The same stream still sends it when another account played from the
   same connection (see the backend's
   [Two accounts on one connection](../../backend/docs/antibot.md#two-accounts-on-one-connection-a-notice-never-a-ban)),
   and `useWarningFeed` still puts it in `useWarning.noticed`, but no component reads it. Its modal, `NoticeModal`,
   shipped on 2026-11-15 and was deleted the same day: a player could not close it, neither with its 3-second hold
   nor with the plain button that replaced it, and was stuck behind it.

6. `ClickBudgetMeter` (the dock) shows what is left of the bucket through `ClickMeter` from `packages/ui`, in the dock at the bottom
   (see [The screen](screen.md)). It warns
   before the wall, and shakes when a click hits it. **Its shape is read off the server's policy**: one
   pip per click in the burst (one bar past 12 of them), and the partly-filled
   pip is the click being granted back, at the server's own rate. Change
   the rule set's `clicks.burst` on the backoffice and this follows with no release here.

   **A slow refill gets a countdown.** When a click takes 1.5s or more to come
   back (`COUNTDOWN_FROM_S`; production is one every 5s), the meter says
   "+1 in 4s" under the bar, and says nothing at a full bucket. Past 12 pips
   the bar moves a sixtieth per click, too little to see, so a blue strip under
   it (`--click-budget-next`) fills once per click, as a pip would.

   The refill is animated from **one CSS custom property written per frame**,
   and each pip works out its own share of it with a `clamp()`; the count, the
   colour and the aria value are written only when the whole number changes.
   The meter therefore re-renders when the *server* says something, not
   as the bucket refills; `PlayScreen` reads only the reading's sign-in multiplier, freeze and fast start from the
   store, so it does not render again on each reading — this sits beside a WebGL scene that wants the main
   thread. Under `prefers-reduced-motion` the fill steps four times a second
   instead of gliding.

   **It says when the toll slows the refill**: a chip before the countdown,
   "4× slower" ("4×", named in full, on a phone and in the narrow dock under
   1280px, `NARROW_DOCK`), whenever `ClickBudget.price` says a slowdown above 1.
   The chip, the countdown and the offer below are a line beside the meter, never
   inside it. The countdown goes under the chip when both do not fit beside the
   bonus slots ("4× moins vite" and "+1 dans 1s" on a desktop, every language on
   a phone). On a desktop of 1280px and wider the dock has room for that second
   line. On a phone the dock grows by about 11px while the toll slows the clicks.
   It publishes the height it is drawn at (`DOCK_DRAWN_HEIGHT`,
   `--dock-drawn-height`, through `useEdge`), and the chat's peek sits on it. On a
   360px phone, "+1 dalam 2 dtk" and "2sn sonra +1" are still wider than the
   column and touch the corner of the first slot.

   **The reading opens "Your clicks"** (`ClicksPanel`): a button laid over the
   reading (`.click-budget-open`), so `role="meter"` stays a leaf. On a desktop it
   is a popover over the dock, closed by the reading or Escape; on a phone, a
   sheet. It holds the count, the country's share of the map, the whole toll
   table from `BonusRules.toll` with the step the country is on marked, who else
   spends from the bank, and the offer. **It shows no seconds per click**: the
   reading's rate is the pace of the last click, which a change of flag only
   moves at the next click (see the backend's toll), so a time worked out from it
   would be wrong exactly when the player is looking.

   **A guest is offered to click faster.** A signed-in account refills
   `ClickBudget.linkedMultiplier` times faster (2 in production), into a bank of
   the same size. For a guest the
   server offers sign-in to, `PlayScreen` passes `onSignIn` and the dock shows
   "Sign in: clicks 2× faster" in its line — a button beside the meter, not in
   it, since the meter is a reading. It glows when the bucket is empty or a click
   is refused, the moment a guest meets the wall. **It is in the line only where
   it fits**: on a desktop with no slowdown chip. Otherwise it is in "Your
   clicks" and the Sign in tab, so the line never holds more than two things. It opens `SignInPitchModal`,
   which has the account panel's sign-in buttons. **The pitch sells more than
   speed**: a list of what a guest does not have — the clicks, a name, a color
   (guests are grey), a place on the board (players with a name are listed above
   the guests) and a streak flame (guests have none). Keep each line true: it names what
   the game does today, not what is planned. The account panel's guest text
   says the same. **Nothing is offered without the server's number**, nor with
   sign-in off. A guest in its fast start (`ClickBudget.fastStart`, the
   signed-in pace for a new account's first 30 minutes) has that speed already,
   so it is offered "Sign in: keep this speed". A guest's tap on an empty bank,
   and the click that ends its fast start, also open a short nudge to sign in,
   once a page each and never over a quiz (see [Sign-in](sign-in.md)).

   **It says when somebody else spends from the bucket.** The guests behind one
   address share one bank, and every player behind it shares the scope's, so a
   count can drop by clicks this player never made: another tab, or a stranger
   on the same carrier. `ClickBudget.sharedWith` is the server's answer to whose
   bucket the reading is: the dock's line shows a players icon named "Shared with
   the guests on your network" or "…everyone on your network", and "Your clicks"
   says it in words. Absent, it is the
   player's own and nothing is said. A guest who shares is offered "Sign in:
   your own clicks" instead, and `SignInPitchModal` says why.

   **It is one panel, and its width is set rather than grown.** The reading, its
   line and the inventory all live in `.click-budget-dock`, one row at the bottom
   centre that carries the only border and background; `.click-budget` itself
   draws nothing, so `role="meter"` stays a leaf with no button inside it. The
   dock's width is `--dock-width` (620px, 460px under 1280px, the screen less 24px
   on a phone): shrink-to-fit handed the widest part the say before, and the
   others trailed dead space. The reading is `flex: 1` and the slots keep their
   size, so the bar takes what is left. The panel's border is what carries state: the inventory's glow
   first, then low, empty and refused, in that source order so red at the wall
   beats a bonus being switched on. The reading still jolts on a refusal
   (`.click-budget-refused`, taken off on its own `animationend`), but the red
   flash is the dock's, through `:has()`.
