# Tile locks and transfers

**Planet knows two low-level things: a lock freezes some of a holder's tiles, and a transfer gives locked tiles to
other holders.** It does not know why a caller locks tiles or how it chooses who gets each tile. That logic lives in the
caller's own module, which also holds its feature switch. Planet stays small because each feature added to it is a
risk to every click. Code: `internal/planet/internal/locks/` and the lock field of `clicks.Tile`.

## A lock

- **`LockTiles{lock_id, holder, board, tiles, country_id}` freezes the given tile ids**, at most 1,000. It is refused
  (`FailedPrecondition`) when a tile has another holder, differs from the requested flag or is already locked, and then nothing is frozen.
  The board names the tile ids, so a call made before a board switch is refused, never applied to other tiles.
- **It is idempotent by its id.** The same call again changes nothing. The same id with other tiles or another holder
  is refused.
- **`UnlockTiles{lock_id}` frees the lock's tiles and changes nothing else.** Called twice, the second changes nothing.
- **Calls come in any order.** An unlock of a lock planet never saw is kept as freed, so a late `LockTiles` with that
  id is refused.
- **`tile_locks` keeps each lock's holder and its times**, so a transfer can check that every lock is still open. The
  tiles of a lock are in the tile rows, not in this table.

## The freeze

- **The freeze is a field of the tile** (`tileState.lock`, an index into a table of lock ids), kept under the claim
  lock and flushed in the tile's row (`planet.tiles.lock_id`). It is never a list beside the map: every write already
  reads the tile under the lock, so it costs one comparison and 4 bytes a tile (about 4 MB on a million tiles).
- **The rule lives in `clicks.Tile`.** `Clicked` refuses a locked tile with `ErrLocked`, which the click and the shield
  answer as `FailedPrecondition` with a `LockedRefusal` detail. `Claimed` leaves it unchanged, so a spread, an enclose,
  a virus and a mine pass over it. The storage also never writes a locked tile, a guard for any write that builds a
  tile itself.
- **Every other write skips it**: a bomb, a knock-out, a cut-off, a fortify, a revert's `Restore`, a seasonal move and
  a shield placement. A forgotten account loses the holder of its locked tiles, and the mark stays.
- **A switch of the world's board carries the mark** to each child tile, like the holder.
- **A tile lock is not a province's lock.** A fortified province's lock ([Provinces](../../../docs/provinces.md)) is
  another rule and does not freeze a tile.

## A transfer

- **`TransferTiles{transfer_id, locks, board, items[{tile, to_holder, to_country}]}`** gives each item's tile to its
  new holder under its new flag, then frees every tile of the given locks, the tiles no item names included. Each
  item's tile must be in one of the locks, and no tile may be named twice (`InvalidArgument`). Every lock must be open
  (`FailedPrecondition`), and every flag must be playable.
- **A transferred tile keeps its shields**, as a move does. A tile given back to its own holder under its own flag
  changes nothing and is only freed.
- **The ledger keeps one `transfer` event for each giver and receiver** ("A gave these tiles to B"), with the
  transfer id, the giver, and each tile's previous flag and shields. It replays as a repaint, never a take: no
  `TilesTaken`, so no XP, mission, bonus or score. The relay tells nothing for it. A [revert](revert-erasure.md) of a
  receiver gives the tiles back to the giver's flag, but `Restore` clears the holder, so the giver does not hold them
  again. That gap is accepted.
- **It is idempotent by its id**: `tile_transfers` keeps each transfer's count, and the same id again answers it and
  moves nothing. The flags are checked under the desk, after the kept transfer is read: a retry sent while its first
  try still commits waits for it, and answers what it moved even if a flag closed in between.

## What keeps it whole

- **The three calls run one at a time** (one mutex in the module). A lock and an unlock run inside the stage lock, so
  a reset, an arena or a board switch never comes between the map's change and its record.
- **A lock writes the map, then the rows, then the lock row.** A crash between them leaves tiles that carry the lock's
  mark, and the retried call adopts them as its own.
- **A transfer commits in one transaction** for the tile rows, the `transfer` events, the freed lock rows and the
  transfer row (`AppendWith` and `Storage.Transfer`). It plans under the read lock, stages the rows, then takes the
  world lock (`tryLockWorld`: 500 ms, a 2 s watchdog that exits) and plans again. A change, an arena or a new epoch in
  between refuses it as busy (`Unavailable`, the caller retries). Memory changes only after the commit.
- **A transfer writes its lock and transfer rows and its planned tile rows before it takes the world lock.** Under it
  run only the tiles other writes left dirty, the mines, viruses and provinces the transfer changes, and the ledger. On a loaded machine the 20 lock rows of a 20,000-tile clash alone spent the 500 ms, and the
  transfer failed on every try. The transaction still holds them all: a refusal rolls them back.
- **A transfer of thousands of tiles can still fail every time** under heavy load: what runs under the world lock has
  500 ms. The [seasonal move](move-offer.md#the-answer-then-the-repaint) failed so with 10,000 tiles, and now repaints
  in a runner.
- **A lost COMMIT reply is resolved by the transaction's id** (`postgres_lock_store.InTx`): committed is kept, aborted
  is refused, unknown stops the process. The boot waits on `tile_locks` (`AwaitTransfers`), so it never loads the map
  under a commit still in flight.

## Arenas, resets and the switch

- **No lock is taken while an arena plays** (`FailedPrecondition`). An unlock or a transfer waits for the world's map
  (`Unavailable`, so the caller retries). The world's marks stay in its rows under the arena and come back with it.
- **A season reset frees every open lock** in the wipe's transaction and moves nothing: the marks go with the rows.
- **Planet has no switch for locks.** A tile carries no lock until a caller asks for one, and an unlocked tile costs
  one comparison, so the lock check cannot break clicks on its own. The caller's module holds the feature switch: off,
  it calls nothing, and `UnlockTiles` or a reset frees any lock left.

## The live stream

`tiles_locked`, `tiles_unlocked` and `tiles_transferred` are each one event with the map's version, and none names an
account. A transfer first sends its moved tiles as tile updates (one version each, like a move), so an old page draws
the new flags, then `tiles_transferred` with every freed tile. Old pages skip an unknown `PlanetEvent` case.

## Reads

- **`GetHeldTiles{near_tile_id}` returns the caller's tiles under their current playable flag, nearest first**, locked tiles left out. Nearest
  is by the dot product of the board's tile points, a tie to the lower tile id (`clicks.NearestFirst`). It is tens of
  thousands of ids, about 5 bytes each on the wire. It scans the board under the read lock (a few ms on a million
  tiles), and it is public, so a bucket per account (`heldTilesLimiter`, 1 a second, burst 2) bounds how often a
  player can hold that lock. A refusal is `ResourceExhausted`.
- **`GetHeldTilesOf{holder, near_tile_id, country_id}` (internal) is the held tiles of a named holder**, nearest that tile first,
  filtered by flag when supplied and excluding locked tiles. It is the same scan as `GetHeldTiles`, with no rate
  limit: the internal listener is loopback only.
- **`GetProvinceHolders` (internal) is who holds a province's tiles, by account and flag**, from memory, as
  `GetLandmass`'s holders.
