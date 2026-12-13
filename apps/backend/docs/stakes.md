# Tile stakes

**A battle's lobby stakes its players' own tiles, and planet freezes them until the stake is released or settled.**
Planet knows no lobby, no bet rule and no winner rule: the caller (the battle) decides who bets, who wins and the
shares. Planet only holds the tiles, moves them and writes the ledger. Code: `internal/planet/internal/stakes/` and the
stake field of `clicks.Tile`.

## A bet

- **A stake id is one pot, and many accounts bet into it.** `StakeTiles{stake, account, epicentre, count}` holds that
  account's `count` own tiles nearest the epicentre, at most 1,000. A second call for the same stake and account
  answers the tiles of the first bet, whatever it asks: the bet is idempotent by `(stake, account)`.
- **Own tiles are the tiles the account holds** ([Who holds the tiles](tile-holders.md)), whatever flag they wear.
  A tile in another stake is skipped. A count above what is left is refused (`FailedPrecondition`), and nothing is held.
- **Nearest is by the dot product of the board's tile points**, the server's geography, a tie to the lower tile id.
  `GetHeldTiles{epicentre}` (the caller's preview) and the stake call the same `clicks.NearestFirst`, so the preview is
  the order the stake takes. Ties between two different points depend on float rounding: only tiles at one point tie.
- **Calls come in any order.** A release or a settlement of a stake planet never saw keeps the stake closed, so a late
  bet is refused (`FailedPrecondition`).

## The freeze

- **The freeze is a field of the tile** (`tileState.stake`, an index into a table of stake ids), kept under the claim
  lock and flushed in the tile's row (`planet.tiles.stake`). It is never a list beside the map: every write already
  reads the tile under the lock, so it costs one comparison and 4 bytes a tile (about 4 MB on a million tiles).
- **The rule lives in `clicks.Tile`.** `Clicked` refuses a staked tile with `ErrStaked`, which the click and the shield
  answer as `FailedPrecondition` with a `StakedRefusal` detail. `Claimed` leaves it unchanged, so a spread, an enclose,
  a virus and a mine pass over it. The storage also never writes a staked tile, a belt for any write that builds a tile
  itself.
- **Every other write skips it**: a bomb, a knock-out, a cut-off, a fortify, a revert's `Restore`, a seasonal move and
  a shield placement. A forgotten account loses the holder of its staked tiles, and the mark stays.
- **A switch of the world's board carries the mark** to each child tile, like the holder.

## Release and settlement

- **A release unfreezes the stake's tiles and changes nothing else.** Called twice, the second changes nothing.
- **A settlement gives every staked tile to the winning flag.** A staked tile that already wears it stays with its
  holder and is unfrozen. Every other one takes the flag, keeps its shields (as a move does), and goes to a receiver.
- **The shares are the caller's.** Each receiver gets its share of the losers' tiles, by largest remainder, the largest
  share first and then the account id; each takes the tiles nearest its own epicentre from those left. A receiver with
  no share takes nothing.
- **The ledger keeps one `settle` event per receiver**, with the stake id and each tile's previous flag and shields. It
  replays as a repaint, never a take: no `TilesTaken`, so no XP, mission, bonus or score. The relay tells nothing for
  it. A [revert](revert-erasure.md) of a receiver gives the tiles back to the losers' flag, but `Restore` clears the
  holder, so the losers do not hold them again. That gap is accepted.
- **Called twice for the same winner, a settlement answers the first count and moves nothing.** Another winner after
  it is refused.

## What keeps it whole

- **The three calls run one at a time** (one mutex in the module). A bet and a release run inside the stage lock, so a
  reset, an arena or a board switch never comes between the map's change and its record.
- **A bet writes the map, then the rows, then the stake.** It flushes the tiles before it keeps the stake row. A crash
  between them leaves tiles that carry the stake's mark, and the retried call adopts them as its own.
- **A settlement commits as the [seasonal move](move-offer.md) does: one transaction** for the tile rows, the `settle`
  events and the stake row (`AppendWith` and `Storage.Settle`, a copy of `Recolor`). It plans under the read lock,
  stages the rows, then takes the world lock (`tryLockWorld`: 500 ms, a 2 s watchdog that exits) and plans again. A
  change, an arena or a new epoch in between refuses it as busy (`Unavailable`, the caller retries). Memory changes only
  after the commit.
- **A lost COMMIT reply is resolved by the transaction's id** (`postgres_stake_store.InTx`, a copy of the move store's):
  committed is kept, aborted is refused, unknown stops the process. The boot waits on `stakes` (`AwaitSettlements`),
  as on `season_moves`, so it never loads the map under a commit still in flight.

## Arenas, resets and the switch

- **No stake is taken while an arena plays** (`FailedPrecondition`). A release or a settlement waits for the world's map
  (`Unavailable`, so the caller retries). The world's marks stay in its rows under the arena and come back with it.
- **A season reset voids every open stake** in the wipe's transaction and moves nothing: the marks go with the rows.
- **The feature switch is `stakes.enabled` in the config, off by default.** While it is off, the four calls answer
  `FailedPrecondition`, so no stream event is sent. Old pages skip an unknown `PlanetEvent` case, and a settlement's
  tiles also go out as plain tile updates, so an old page draws the new flags.

## The live stream

`tiles_staked`, `stakes_released` and `stakes_settled` are each one event with the map's version. A settlement first
sends its tiles as tile updates (one version each, like a move), then `stakes_settled` with the kept tiles and each
receiver's tiles.

## Reads

- **`GetHeldTiles` is the caller's own tiles, nearest first**, for the bet's preview: tens of thousands of ids, about
  5 bytes each on the wire. It scans the board under the read lock (a few ms on a million tiles), and it is public,
  so a bucket per account (`heldTilesLimiter`, 1 a second, burst 2) bounds how often a player can hold that lock. The
  picker calls it when it opens and when the epicentre stops moving. A refusal is `ResourceExhausted`.
- **`GetProvinceHolders` (internal) is who holds a province's tiles, by account and flag**, from memory, as
  `GetLandmass`'s holders.
