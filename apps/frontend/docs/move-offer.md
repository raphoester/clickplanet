# The seasonal territory move

The flag picker offers every identified player one free move per season. A normal selection still pledges in one
tap. Checking the move option instead opens a confirmation for the chosen playable flag, without pledging first.
If every held tile already belongs to one flag, that destination disappears in move mode. The confirmation explains
the shields, seasonal limit and one-hour wait.

An acquisition can also open a dismissible prompt. Move leads to the same confirmation. Keep, Escape or closing
dismisses the acquisition through `KeepTiles`. Back cancels a manual selection locally. Ordinary play remains
available throughout. The [server](../../backend/docs/move-offer.md) owns eligibility and both waits.

## Reading the decision

- Read `useMoveOffer(store => store.status)` and call `useMoveOffer.getState().refresh()` on entry to a surface
  that needs a fresh decision. The backend equivalent is `backends.moveOffer.getMoveStatus()`. A missing identity
  or failed read yields `undefined`. Avoid promising a move until the server answers.
- `state` is `available`, `used`, `paused` or `empty`. The response also carries `seasonId`, `tiles`, optional
  `allHeldFor`, optional `offer` and optional millisecond timestamps `closesAt`, `roundEndsAt` and `changeableAt`.
  Only the server computes the cutoff. The page uses times for display and to schedule a new query.
- Stream openings, account changes, rules, schedule edits and prompt notifications refresh the decision.
  Outdated replies cannot replace a newer read. Leaving the available state closes a confirmation.
- `GamemasterService.MoveTiles` takes the confirmed season and destination. The page sends it once and rereads the
  move and allegiance even when the outcome is uncertain. Ordinary play has no move refusal.

With the fake backend, take some land and use the picker or call `offerMove("gb-wls")` for an acquisition prompt.
