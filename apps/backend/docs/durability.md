# Durability

**The map lives in memory, and postgres is where it is kept.** A click never waits on a write. It reads two rows before
it plays (the caller's refusals and the account's flag), each with 1 s, and a read that fails or is late refuses
nothing.

## The tile map

A [tile transfer](tile-locks.md#what-keeps-it-whole) commits its rows and events in one transaction before it
publishes. Every other write keeps the periodic flush below. The [seasonal move](move-offer.md) repaints in memory too,
and flushes before it marks the move applied.

- **A failed load refuses the boot.** An empty map that then flushes would erase every player's land. A row on another
  board than the one the map's era plays refuses it too (see [Boards and eras](boards-and-eras.md)).
- **A flush writes each changed tile as it is now.** Every write sets the tile's bit in a dirty bitmap, and the flush
  (every `tilesStorage.flushInterval`, 1 s) reads the owner at that moment. A tile clicked five times between flushes is
  written once. A failed save puts the bits back for the next tick. Each flush has a 10 s timeout, so a stuck
  connection cannot stop the loop.
- **Shutdown flushes once more.** So the tile map's pool is closed by its runner, not by `props.Closers`: the closers
  run before the runners stop, and the last flush would find the pool closed.
- **A hard kill (`SIGKILL`, OOM, power loss) loses at most `flushInterval`.**
- **One instance only.** Two API replicas would each hold their own map.
- **`tiles` keeps every map, keyed by `map`**: `world` and each open arena's. The tile map plays one at a time.
  Opening an arena saves what changed first, under the flush lock. Closing it deletes the arena's rows and loads the
  world's again, so no flush of the arena lands after it (see [Arena battles](arenas.md)).
- **What lives on a tile is written in the tiles' transaction**: the live viruses, the mines, the traps and the flags
  an arena knocked out. A crash loses the last second of all of them together.
- **`tiles.board` has no foreign key.** A switch of board rewrites about a million rows in one transaction, and the
  key's check of each row was most of its time.
- **The charges have no memory copy**: each call reads and writes `planet.charges`. A shield placed is the one write of
  both, and it has its own row until the flush (see [A shield's way from the hand to the tile](placements.md)).

## Each module owns its schema

- **A module keeps its tables in a postgres schema of its own, and migrates it at boot** (see
  [Migrations](migrations.md)). The history is in that schema's own `schema_migrations`, so two modules never share a
  history or a migration lock. Every connection sets `search_path` to the module's schema, so no adapter can reach
  another module's tables by accident. `TestEachSchemaHoldsItsOwnTablesAndMigrationHistory` pins it.
- **Every module that stores something has its own database block and its own pool.** Nothing is handed between
  modules. In production every block names the same postgres and user.
- **A pool keeps every connection it opened**: the idle bound is `pool.maxOpenConns`. database/sql keeps 2 idle by
  default, so a pool of 4 closed its third and fourth connections after each use and opened them again on the next
  burst. `TestAPoolKeepsEveryConnectionItOpened` pins it.
- **The pools of production's file sum to 10 under postgres's `max_connections`**, to leave room for psql
  (`TestTheProductionPoolsLeaveRoomForPsqlUnderMaxConnections`). **A new module adds its own pool, and never takes a
  connection from another module's.**
- **No ORM.** `shared/cppg` is plain SQL. `make deadcode` refuses what nothing calls, and plain SQL is enough.

## A closed set is a postgres enum

**A column that holds one of a closed set the code declares is an enum type**, made by a migration in the module's
schema (`planet.ledger_event_kind`, `chat.announcement_kind`, `auth.identity_provider`). The database refuses a value
the type does not hold. So:

- **A new value is a migration of its own** (`ALTER TYPE ... ADD VALUE`), shipped with the code that writes it.
- **SQL orders by `<column>::text`** where it means the name: an enum sorts in the order its values were declared.
- **A test that needs a new value adds it in a statement of its own** (`ADD VALUE IF NOT EXISTS`). `Purge` leaves it.

**These columns stay plain, each for a reason**:

- `chat.reactions.reaction` and `player.profiles.color` hold the proto enum's number. The proto is the one list, and a
  type would be a second list nothing else uses.
- `progression.titles.title` and `worn_titles.title` hold a title's id. A deploy adds or drops a title with no
  migration, and a row may outlive its title until the reconciliation.
- `antibot.evidence.section` is a watchdog's name. The store deletes the row of a section it no longer saves, and a
  type cannot drop a value.
- A country code comes from the map, not from the code.

## The ledger

- **Postgres keeps every event for good. Memory keeps the last `ledger.retention`** (72 h), the window the operator
  tools read. So a projection (scores, stats, titles) can be computed again from history when a rule changes.
- **Each chunk keeps the balance by flag of each world move and transfer** for [daily gain](scoring.md). The ledger
  counts each tile's previous flag when the event is appended or loaded at boot. This includes moves made before a
  restart without scanning the ledger or decoding large moves on every standings update. Reads skip reverted events.
  The open day must fit in the retained ledger, including its `maxTakes` limit.
- **A row is a `ledger.Entry`, and the store reads no kind.** But `kind` is the enum `ledger_event_kind`, and a flush
  is one `COPY`: **one kind the type does not hold stops every flush.** `TestTheTypeHoldsEveryKindTheLedgerWrites`
  saves an event of each kind, so a kind with no migration fails the tests.
- **A tile in a payload is `{tile, owner}`**, so a remap of the map moves every tile id in it. A new tile list in a
  payload must be named in `PAYLOAD_TILE_LISTS` (the frontend's `scripts/map/remap.mjs`).
- **The boot loads from the head** (`ledger_head`), so memory and the boot time stay bounded by the window, however long
  the table grows. A failed load refuses the boot.
- **A flush appends and never rewrites a take.** It first deletes any row at or past the first new position, so a
  flush whose commit answer was lost writes again with no conflict. A tile transfer adds a new event *inside*
  its transaction. The writer must [resolve a lost commit reply](tile-locks.md#what-keeps-it-whole) before a
  flush can reuse that position.
- **The address does not outlive the retention.** A scope is personal data: every row behind the head has none, and
  every row from it on has one. **Trap**: the blanking runs at ~100k rows a second, so a cut of `ledger.retention`
  that drops a million takes at once passes the 10 s flush timeout, on every retry.
- **A deleted account stops being named.** On `PlayerForgotten`, planet flushes the ledger first, then sets `account`
  to NULL on that account's rows. Without the flush, a take still in memory would be written after the update, with the
  account on it. What still names it for a while: memory (72 h at most), a revert mark until the head passes it, a take
  made on a click token minted before the delete (an hour at most), and an event buried in `events:dead`.
- **`forgotten` on a row is for good**: a revert mark leaves with the head, but the column stays, so a reader skips a
  reverted take whatever its age (see [A revert erases the takes it forgot](revert-erasure.md)).
- **The ledger is the outbox of the map's facts.** A relay sends every second what the ledger flushed past
  `ledger_relayed` (`TilesTaken`, `ShieldsStruck`, `BombLanded`, …), in ledger order, then moves the row. A failed send
  keeps the row. See [What may not be lost](composite-layer.md#what-may-not-be-lost-the-outbox).
- **`GetTileHolder`'s index is `(tile, position)` on the takes, not `(tile)`.** `(tile)` alone is a third of the
  size, but a tile taken thousands of times then reads every take. At ~40,000 takes a day the table grows ~1.7 GB a
  year. No partitioning yet.
- **One pool serves every runner, and closes after the last of them**: the tiles' and the ledger's last flush, the
  subscribers' last fact, the relay's last pass (`cppg.CloseAfter`).
