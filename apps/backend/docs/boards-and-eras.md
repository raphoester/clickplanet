# Boards and eras

The backend's side of [Boards](../../../docs/boards.md): a tile id means a place only on its board, so every row and
every event of a tile names its board, and every event its map. The process carries every board it ships and can play
any of them.

## The words in the code

- **`clicks.BoardID`** is a board's row in `planet.boards` (a `smallint`), what rows and events name a board by.
  **`clicks.BoardName`** (`"earth-2"`) names it everywhere else: its directory in `/map/boards`, and the wire.
- **`clicks.Stage`** is a map on the board it plays (`{Map, Board}`): where a write lands, and what each event names.
- **`clicks.Played`** is the ground (geography, borders, bridges, capitals, spacing) of the board the map in play plays.
  Every rule reads it, so a rule follows the board with no scale of its own.

## The boards this process carries

- **`embedded_board.Registry` holds every board under `generated/map/boards`, and builds a board's ground the first time
  something asks for it**, then keeps it. The boot asks only for the board of the map in play, so a board that no map
  plays costs its manifest alone. After a switch the process holds both grounds (the old one for the events before the
  switch) until the next boot.
- **At boot it refuses a lattice it cannot walk**: an order other than `three` or `canonical`, a warp that is not three
  numbers, corners that are not 36. Building a ground refuses a file of another tile count than the manifest's and
  provinces cut on other borders. See [Map geography](map-geography.md).

## The schema

- **`boards (id, name, hash)`**: the hash is the manifest's `positionsHash` in 8 hex, not the manifest's own hash. The
  positions hash moves exactly when a tile's id or place moves. The manifest also names the board's other files, so a
  terrain or borders drawn again rewrites it with every tile where it was. **A board ships with the migration that adds
  its row, and its hash never moves.**
- **`eras (map, board, started_at)`**: a map's latest era is the board it plays.
- **A `board` column on `tiles`, `provinces`, `mines`, `traps` and `viruses`, and `map` and `board` on
  `ledger_events`.** Each was added with a constant default (a change of the catalog alone), and the default was dropped
  right after, so every write must name it. The ledger's foreign key and its `map` check are `NOT VALID`, so no scan of
  millions of rows runs under the table's lock at boot.
- **`tiles.board` has no foreign key**: a switch writes a million tiles in the transaction that holds every click, and
  the key's check took 22 of the 26 seconds of the `COPY`. The era names the board (its key stays), and the boot's
  guard holds the rows to it.
- **The vandal squad's `graffiti` keeps its board by name** (`board text`): its schema cannot reference planet's
  `boards`.
- **A migration's test runs its rows on a real postgres** (`boards_and_eras_test.go`): a wrong backfill window would
  misfile history for good.

## Writes

- **The tile map plays one stage, on its board's ground.** Every flush writes the stage's board on each tile, lock,
  mine, trap and virus. An arena plays the board its set names (`arena.board`) or the world's; `open_arena_usecase`
  starts the arena's era in the open's transaction, and the close resumes the world's era, whatever board the arena
  played.
- **No swap of the stage comes between a write and its record.** `Storage.During(write)` read-holds `staging`, a
  `sync.RWMutex` that `Load`, `Blank`, `PutBack` and `Switch` hold while they swap. Each recording (a click, a spread,
  an enclosure, a bomb, a shield, a virus, a mine) runs its write and its `Append` inside one `During`, and the event
  takes the stage `During` handed it. Without it, a click made on the world's map in the milliseconds an arena opens
  could be filed under the arena. The lock order is `staging`, then the flush lock, then the tiles lock. A write never
  calls `During` again. `TestASwapOfTheMapWaitsForAWriteAndItsRecordToEnd` pins it.

## The boot's guard

Before the tile map loads:

1. **Every board carried must match planet's row by name and positions hash** (`eras.ErrUnkept`): a board regenerated
   under its old name, its tiles moved, is another board.
2. **The map that plays must have an era, on a board this process carries** (`eras.ErrNoEra`, `eras.ErrNotCarried`).
3. **Every row of that map (tiles, locks, mines, viruses) must name the era's board** (`ErrOtherBoard`). Before this
   guard, a skipped remap booted old ids onto new ground with only a Warn.

## Readers

**Each reader takes an event's map and board from its columns, never from a time.**

| reader | keeps |
| --- | --- |
| `GetReplay`, the clips' replay and cast | the world's map on the board it plays, from its era's start |
| `GetMapHistory`, the season replay | the world's map on the board of each era, with the cut |
| `GetRecentMapHistory` | the world's map on the board it plays, from its era's start |
| `GetLedger` (backoffice, clips, vandal squad) | the world's map on the board it plays |
| `GetTileHolder`, `GetProvince` | the stage that plays |
| `GetProvinceGround` (minigames) | the board it names |
| `RevertPlayer` | every era of the world since the reset, each on its board; gives back only while the world plays |
| `FindPlayers`, `TopPlayers` | the board that plays |
| the ledger relay | every event, each tile's ground and point from its event's board |

- **The history carries the map over at a cut, as the switch did**: each tile of the new board takes the owner of its
  parent (`ledger.Carry`, from the carry-over file this process carries). The first frame after the cut is whole, so a
  reader clears its globe and draws it on the new board. **A cut with no carry-over file refuses the history**, never a
  blank board drawn. Each tile's hits name their era (`TileHits.era`), since two boards' tile ids collide. A reset and a
  cut at one time play the reset first.
- **The rewinders keep the board the world plays now**: they rewind from the map in memory, and no rewind crosses into
  another board. So a window across a switch starts at it, as after a reset, and `GetReplay` refuses a window that ended
  before it (`ErrBeforeSwitch`, `FailedPrecondition`).

## The world's switch of board (`SwitchBoard`)

`planet.v1.AdminService/SwitchBoard{map, board, dry_run}` moves the world's map onto another board, its land carried
over. The rules of a switch and the operator's runbook are in [Boards](../../../docs/boards.md#the-worlds-switch-to-earth-2).

- **The carry-over file names both boards' positions hash and tile count**, and is refused when either is not the board
  this process carries (`clicks.ErrCarryover`).
- **The handler runs the switch on a context detached from the request**, as an arena's swap, so it never stops halfway.
- **`Storage.Switch` reads the stage again under the locks** (refusing while an arena plays, or a second call), carries
  memory over, then writes one transaction: the new era, the map's tiles, locks, viruses, mines and traps deleted, the
  carried tiles `COPY`ed, the mines and traps written. After the commit, memory is filled from the carried rows as the
  boot fills it from postgres, so each province lock is settled again on the new board.
- **The `board_switched` event is the one thing outside the transaction**: the ledger is kept in memory and flushed
  within a second, as every event is. It is appended on the new stage while no write runs. Its kind is no take, so no
  replay draws it.
- **The dry run** (`Storage.Carried`, under the tiles read lock) answers the same counts and changes nothing.

## Sized from the board

A number the game was tuned on `earth-1` reads the board it is used on, by the rule in
[Boards](../../../docs/boards.md#sizes-read-the-board). `cpboards` gives each board carried a `Scale` against `earth-1`.

- **`earth-1`'s scale is exactly 1**, so every value there is the old one to the bit. **`ScaleOf("")` is `earth-1`'s**:
  an event or an answer from before boards were named. A board this app does not carry has no scale.
- **A module scales by the board its input names**: the missions' floors by `GetTerritoriesResponse.board`, the chat's
  fortify news by `Fortified.board`, the vandal squad's largest drawing by `GetLedgerResponse.board` and its link's zoom
  by `Graffiti.board`, the alerts' ping zoom by `TilesTaken.board`.
- **The vandal squad waits while an arena plays a board of its own.** It reads the world's takes on the world's board,
  and `GetTiles` names the board in play, so a patrol that would read the arena's tiles under the world's ids reads none
  (`drawings.ErrOtherBoard`) until the world's map is back.
- **Left unscaled, because they count no ground**: the attack ping's 20 takes (takes made, as the antibot counts
  clicks).
