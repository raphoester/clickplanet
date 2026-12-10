# The move offer: a holder's tiles to the flag it paid for

**When a payment opens or claims a flag for a player, the player may once move every tile it holds to that flag.**
Until it answers, it changes no tile. Planet's `moves` concept keeps the offer, with its own store: an offer has a life
of its own (waiting, then moved, kept or empty).

## Who is offered

- **The offer comes from the flags' `FlagHeld`, told only when an open flag gets a holder it did not have**: a
  founder's first opening (by a payment or the operator's `OpenSubmittedFlag`) or a claim. A renewal, added time or the
  boot's restatement tells nothing, so a holder from before the fact existed is offered nothing.
- **One offer per account and flag, forever**, made under an advisory lock on the pair: a fact told twice, an old
  holder that claims the flag back, or a second payment offers nothing more. A second flag is a new pair.
- **No offer plays while the rules lock the flags or an arena plays**: the player plays its old flag through the
  battle, and the offer starts when the lock lifts. None plays while its flag is not playable (a refund closed it).
- **An account that holds no tile ends the offer as `empty`, with no window.** A season's reset wipes the map, so an
  offer that waited through it ends so too.

## The block

- **While an offer plays, every map write of the account is refused** (a click, a shield, a bomb, a virus, a mine, a
  trap, a rally) with `FailedPrecondition` and the `planet.v1.MoveOffer` detail, so a tab that missed the stream learns
  of the offer. The chat, the profile and the shop go on.
- **Only a signed-in account's token is read**: no payment made a guest a holder, so a guest's click costs no read. A
  read that fails stops nobody.
- **`GetMoveOffer`, `MoveTiles` and `KeepTiles` must be listed in the session reader** (`Identified`). Until 2026-12-08
  they were not: the reads answered no offer and the answers `Unauthenticated`, while the click still saw the offer,
  so the first holder offered could not play at all.

## The answers

- **`MoveTiles` runs on a context the caller cannot cut, at the revert's pace**: every tile the account's takes hold
  on the world's map, capitals too, goes to the flag. **The shields stay, and the account still holds the tiles.** A
  province the move makes whole is locked to the flag, unless a flag the tiles did not leave holds its lock. Mines and
  traps go, as on any change of owner. The account then plays for the flag at once, with no wait.
- **`KeepTiles` releases the account's wait**: its next change of flag is free.
- **Each answer tells every stream of the account**, so the window leaves every open tab at once.

## In the ledger

**A move is one ledger event of its own kind, `move`, and it is no take.** It belongs to its stage, so no past
season's replay changes.

- **It repaints** in the map history, the 24 hours, the replays and the clips, as plain changes with their shields.
- **It counts nowhere a take counts**: no hit on the heatmap, no `TilesTaken` (so no XP, mission or takes by country),
  nothing in `GetLedger`, `GetAccountTakes`, `GetPlayDays` or `GetLedgerTotals`.
- **The tiles stay the mover's**, under the new flag, for `TopPlayers` and the holder card.
- **A revert of the mover forgets it**, and the tiles go back under what they wore.
- **The day's ranking reads the map, so it counts the move** (accepted).

## After

**A refund or a lost dispute closes the flag as always, and the moved tiles stay**, as land stays when a flag closes.
Nothing moves back.
