# The move offer: a holder's tiles to the flag it paid for

**When a player's payment opens a flag for it, the player may once move every tile it holds to that flag** (the owner,
2026-12-01). Until it answers, it changes no tile. `internal/planet/internal/moves`, a concept of its own with its
own store: an offer has a life of its own (offered, then moved, kept, or empty), kept once per account and flag.

## Who is offered

- **The flags module tells `flags.v1.FlagHeld{flag, account_id, held_at}`** each time an open flag gets a holder it
  did not have (`catalog.Flag.Handover`): a founder's first opening, by a payment or by the operator's
  `OpenSubmittedFlag`, and a claim of a closed flag by another account. The same holder's renewal, added time or
  reopening tells nothing, and the boot's restatement never tells it: a holder from before this fact is offered
  nothing. Through the outbox, in the grant's transaction (`20261201104903_flag_held`). See [The flags module](flags.md).
- **Planet keeps one offer per account and flag, forever** (`planet.move_offers`, `move_offer_state`: `waiting`,
  `moved`, `kept`, `empty`; `20261201105546_move_offers`). `flag_held_subscriber` (group `planet-flags-held`) and
  `offer_move_usecase`: `Offer.Offered` makes one only where none was made, under an advisory lock on the pair, so a
  fact told twice, an old holder claiming the flag back, or a founder's second payment offers nothing more. A founder
  who buys a second flag is a new pair, and is offered again.
- **Two offers at once wait in turn**, the oldest first (`Store.Waiting`).

## When an offer plays

`moves.Offers.Pending(account)` is the one offer the account must answer now, with the tiles it holds now
(`HeldBy`, a scan of the map in memory):

- **none while the rules in force lock the flags or an arena plays**: the player plays its old flag through the battle,
  and the offer starts when the lock lifts (the page reads it again at `rules_changed`);
- **none while its flag is not playable** (a refund closed it first): it comes back if the same holder opens it again;
- **an account that holds no tile then ends it as `empty`**, with no popup: nothing to move. A season's reset wipes
  the map, so an offer that waited through it ends so too.

## The block

**While an offer plays, every write of the map by the account is refused**: a click, a shield, a bomb, a virus, a mine,
a trap and a rally. `moves.Block` stands in front of the allegiance's `PlayError` in every gate and in the click's
`allegiance_click`, and `drop_bomb_usecase` asks its `Refusal` (a bomb names no allegiance). Only a signed-in account's
token is read: no payment made a guest a holder, so a guest's click costs no read. A read that fails stops nobody.
The refusal is `FailedPrecondition` with the detail `planet.v1.MoveOffer{country_id}` (`allegiancemessage.Refusal`):
a tab that missed the stream reads the offer and shows it. Chat, the profile and the shop are not planet's writes, and
go on.

## The answers

`ClickService`, with the click token of a signed-in account (a guest is `Unauthenticated`); each names the flag
answered, and one that does not play now is `FailedPrecondition` (answered on another tab):

- **The session reader names the caller of all three** (`NewSessionReaderInterceptor`, as `Identified`): any token
  auth minted. Until 2026-12-08 none of them was listed, so `GetMoveOffer` answered no offer and `MoveTiles` and
  `KeepTiles` answered `Unauthenticated` to everyone, while the click still saw the offer and refused every click:
  the first holder offered was blocked from playing.

- **`GetMoveOffer`**: the offer and its tiles, unset for none. It goes through `Offers.Pending`, so it may end an empty
  one.
- **`MoveTiles`** (`move_tiles_usecase`, on a context its caller cannot cut): `ledger.MoveRecording` moves the tiles in
  batches of the revert's pace (`clicks.Pacing`, a quarter of a stream's buffer, 50 ms apart) through
  `inmemory_tile_storage.Recolor`: every tile the account's takes hold on the world's map, any flag, anywhere,
  capitals too, goes to the flag; the account still holds them and **their shields stay**. Each is a plain
  `TileUpdate` on the streams, so pages repaint with no new client enum. **A province the move makes whole is locked
  to the flag**, unless a flag the tiles did not leave holds its lock; a province held in part just counts fewer
  tiles of the old flag. Mines and traps on the tiles go, as on any change of owner. Then the account plays for the
  flag at once, **starting no wait** (`allegiances.Book.Move`, told as `AllegiancePledged`), and the offer is `moved`.
  The offer waits through the move, so the account's own clicks stay refused until it is done.
- **`KeepTiles`** (`keep_tiles_usecase`): the tiles and the flag stay, and the account's wait is released, as
  `ReleaseAllegiance` does: its next change of flag is free.
- **Each answer tells every stream of the account** `move_offer_changed` with no offer (`notices.Board.PublishMoveOffer`,
  `move_streams`), so the popup leaves every open tab at once. A new offer that plays at once is told the same way,
  with its flag and tiles.

## In the ledger

**A move is one event of a kind of its own, `move`** (`ledger.Moving`, `20261201105310_ledger_move`, and a GIN of its
payloads for the holder card, `ledger_events_tile_move`): `{"moved": [{"tile", "owner", "shields"}]}`, the flag in
`country`, on the stage it ran on, so it belongs to the current season and board alone, and no past season's replay
changes. It is no take:

| reader | the move |
|---|---|
| map history, the 24 hours, replays, clips (`Replay`, `Show`) | the tiles repaint, as plain changes with their shields |
| hits (the heatmap) | none: `Taking.Moved` |
| `TilesTaken`, `TakesForgotten` (XP, missions, takes by country) | none: `Taking.Credited` is false |
| `TopPlayers`, `FindPlayers` (`ledger.Tally`) | no take; the tile stays the mover's, under its new flag |
| `RevertPlayer` (`ledger.Undoing`) | the mover's event, forgotten with it: the tiles go back under what they wore |
| `GetLedger` (the connector, the vandal squad, the clips' casts, the backoffice) | left out: each counts takes |
| `GetTileHolder` | the holder, under its new flag, since the move |
| `GetAccountTakes`, `GetPlayDays`, `GetLedgerTotals` | left out |

The relay tells it as **`planet.v1.TilesMoved{account_id, country, tiles, moved_at, position}`**, and the
[announcements module](announcements.md) has the chat announce it in the world: "Raph moved 1,240 tiles to Bavaria"
(`announce_move_usecase`, kind `move`; see [Chat](chat.md)). The day's ranking reads the map, so it counts the move as it is (accepted).

## After

A refund or a lost dispute closes the flag as it always does ([Paid time](flags.md#paid-time)): the moved tiles stay,
as land stays when a flag closes. Nothing moves back.

## Tests

`moves`' tests (the pending rule, the block, the contract suite on memory and postgres), the three use cases',
`recolor_test.go` (shields, holder, the province's lock), `moving_test.go` (the entry, no take, no hit, the tally, the
batches), the relay's, the holder query's and the ledger query's, the flags' `Handover` and the grants' facts, and
`announce_move_usecase`'s.
