# The move offer

**A payment that opens a flag offers its account, once, to move every tile it holds to that flag.** The server keeps
the offer (planet's `ClickService`: `GetMoveOffer`, `MoveTiles`, `KeepTiles`) until the player answers it. While it
waits, every play of the account that changes the map (a click, a shield, a bomb, a virus, a mine, a trap, a rally) is
refused. A guest is never offered one: only an account pays.

## The window

- **A hard window** (`moveOffer/MoveOfferModal.tsx`): no ×, no Escape, no click on the backdrop. Its title is the flag,
  with its picture; its line "Move your 1,240 tiles to Bavaria?" (an ICU plural, the count in the page's language);
  two buttons, **Move** and **Keep them**.
- **Each answer asks once more**, in the same window: "Sure? You can't change this later.", with the answer again and
  Back. Back sends nothing. While the answer is sent, every button is off. A failed answer says so and stays, to be
  sent again.
- **Move**: every tile the account holds goes to the flag, with its shields, and the account plays for it from now,
  with no wait. The tiles repaint from the stream's plain tile updates; the page reads `GetAllegiance` again, and the
  flag played follows it (see [The flag played for](flag.md)).
- **Keep them**: the tiles and the flag stay, and the next change of flag has no wait; the page reads `GetAllegiance`
  again.

## Where the offer comes from

`PlanetBackend` holds the offer and tells it to `listenForMoveOffer` (`MoveOfferSource` in `backends/backend.ts`).
`useMoveOfferFeed`, which `PlayScreen` calls, writes it into `useMoveOffer` (`moveOffer/moveOfferStore.ts`) and serves
the store the answers (see [Stores](stores.md)). The offer is read or told:

- **`GetMoveOffer` each time the planet stream opens** (as `GetMines`), with the token the stream carries, and none
  for a page with no token.
- **`move_offer_changed` on the planet stream**, sent only on the streams of the account offered: an offer shows or
  updates the window, none closes it at once, on every tab, wherever it was answered.
- **`GetMoveOffer` again on `rules_changed`**: while a battle's rules lock the flags the offer waits, and the server
  starts it when the lock lifts.
- **A refusal that carries `planet.v1.MoveOffer` in its detail** (`FailedPrecondition`, the flag with no tiles):
  `moveOfferDetailOf` reads it, the play becomes `MoveOfferWaitsError`, and the page reads `GetMoveOffer`. This is how
  a tab that missed the stream learns of the offer. The click is rolled back as any refused click (see [Rolling back a
  refused click](click-rollback.md)) and plays the refusal; a charge stays in the hand. Neither says anything else: the
  window does.

Each read of the offer is numbered as it goes out, and one that answers after a newer read or after the stream is
dropped. An answer the server refuses with `FailedPrecondition` was given on another page: the offer is gone, and
nothing is said.

## In fake mode

`offerMove(country = "gb-wls", tiles)` offers the fake player's tiles (the ones it holds, by default) to a flag: the
window opens, and every fake play is refused until it answers. Move recolors the fake player's tiles and tells the
World's chat; Keep them ends the wait for another flag. `announceMove(name, country, tiles)` writes the chat's line
alone. See [Commands](commands.md).
