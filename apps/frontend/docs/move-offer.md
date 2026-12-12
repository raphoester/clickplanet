# The seasonal territory move

The flag picker offers every identified player one free move per season. A normal selection still pledges in one
tap. Checking the move option instead opens a confirmation for the chosen playable flag, without pledging first.
If every held tile already belongs to one flag, that destination disappears in move mode. Only then can the picker
and confirmation name a count. Both `tiles` and `offer.tiles` count holdings, which can include land already under the
chosen flag. With mixed holdings the question refers only to tiles under other flags.

The picker and [shop](storefront.md) show the seasonal limit. The daily cutoff governs eligibility, but showing
it as an expiry date would make a recurring pause look final. The separate flag change cooldown still shows
the player's next switch time.

An acquisition can prompt use of the same seasonal allowance. It grants no move. Move leads to the same
confirmation, explaining shields, the seasonal limit and the one-hour wait. Keep, Escape or closing
dismisses the acquisition through `KeepTiles`. Back cancels a manual selection locally. Ordinary play remains
available throughout. The [server](../../backend/docs/move-offer.md) owns eligibility and both waits.

## Reading the decision

- Read `useMoveOffer(store => store.status)` and call `useMoveOffer.getState().refresh()` on entry to a surface
  that needs a fresh decision. The backend equivalent is `backends.moveOffer.getMoveStatus()`. A missing identity
  or failed read yields `undefined`. Avoid promising a move until the server answers.
- `state` is `available`, `used`, `paused` or `empty`. The response also carries `seasonId`, `tiles`, optional
  `allHeldFor`, optional `offer` and optional millisecond timestamps `closesAt`, `roundEndsAt` and `changeableAt`.
  Only the server computes the cutoff. The store withdraws availability at the cutoff or round end, including
  when the reply arrives late. A missed clock triggers one read, then the page waits for a future clock or a
  new event. The end of a wait alone never makes a move available.
- Stream openings, account changes, rules, schedule edits and prompt notifications refresh the decision.
  Outdated replies cannot replace a newer read. Leaving the available state closes a confirmation.
- Both prompts follow the picker's live catalog and knock-out standings. Losing the destination closes the
  prompt locally without sending `KeepTiles`. An acquisition that arrived ahead of the catalog waits for a
  fresh decision when its flag opens. A manual selection needs another tap if the flag returns.
- `GamemasterService.MoveTiles` takes the confirmed season and destination. The page sends it once and rereads the
  move and allegiance even when the outcome is uncertain. Ordinary play has no move refusal.

With the fake backend, take some land and use the picker or call `offerMove("gb-wls")` for an acquisition prompt.
