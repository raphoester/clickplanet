# Boards: a map's geometry as files of its own

A **board** is one geometry of the globe: a set of immutable files, named (`earth-1`) and content-addressed, kept and
served forever. The world plays `earth-2`. `earth-1` holds the world's history before the switch. `siege-1` is a coarse
board for Capital Siege's arena. The formats and the generator are in [`map/README.md`](../map/README.md); the backend's
side is [Boards and eras](../apps/backend/docs/boards-and-eras.md).

## Why boards

- **A tile id means a place only on its board.** A regeneration that adds or removes one tile renumbers every tile after
  it ([`map/README.md`](../map/README.md#regenerating-renumbers-every-tile)). The two remaps made before boards rewrote
  the ledger onto the new ids, silently, so a replay from before drew its takes on ground they were not made on. So a
  new tile set is a new board, the old board stays, and everything that names a tile also names its board.
- **Events want boards of their own**: a coarse board for a short battle, and later perhaps one country or the Moon.

## Words

- **Board**: a geometry, a set of immutable files.
- **Map**: what is played on a board: the world, or an arena. A map plays one board at a time.
- **Era**: a stretch of a map on one board, from a moment on. A switch of board starts one.
- **Run**: tiles side by side in one row of the lattice, written as a range of lattice ids. The sea costs nothing.
- **Carry-over**: a file that names, for each tile of a new board, the tile of an old board it comes from.

## The geometry

- **Every board is an icosahedral lattice**: each of the 20 faces is a triangular grid of `cols` steps per edge. A
  point's neighbours are the ±1 exchanges of its barycentric coordinates: 6 everywhere, 5 at the 12 corners. So the
  backend takes adjacency straight from the lattice, with no search.
- **The 12 five-neighbour corners cannot go, so new boards put them at sea.** On a sphere, a grid where nearly every
  point has 6 neighbours has exactly 12 with 5 (Euler: Σ(6 − degree) = 12). One flat grid per continent would avoid
  them but stretches worse: Afro-Eurasia is about 150° across, and its best flat grid puts tiles up to 1.57× apart. New
  boards rotate the icosahedron once (the manifest's 36 `corners`), so each corner is at least 180 km from land
  (`warp.test.mjs`). On `earth-1` three corners are on land.
- **New boards are warped, so every tile covers about the same ground.** `earth-1`'s gnomonic grid gives a tile in the
  middle of a face twice the ground of a tile at a corner, so a 4-ring bomb took 55 to 95 tiles. The warp:
  `h_k = w_k · (1 + a·w_k + b·w_k²) + c·wa·wb·wc`, then `w'_k = h_k / (ha + hb + hc)`. Each board's `a`, `b`, `c` are
  fitted at its own `cols` (`fitWarp`, Nelder-Mead on the cells' areas) and written in its manifest; the largest tile is
  then 1.001 times the smallest.
- **Only `+ − × ÷ √`, in one fixed order of operations, so every engine rebuilds every position to the bit.** The order
  is: `w = ((cols − i − j) / cols, j / cols, i / cols)`; `h_k = w_k · ((1 + a·w_k) + b·(w_k·w_k)) + ((c·wa)·wb)·wc`;
  `w'_k = h_k / ((ha + hb) + hc)`; `x = (w'a·Ax + w'b·Bx) + w'c·Cx` (and so for y and z); `× 1 / √((x·x + y·y) + z·z)`;
  then to float32. Snyder's equal-area projection is as even but needs sin and cos, which break the bit-for-bit
  rebuild. A point on a face edge or a corner comes out the same bits from every face it is on (its third weight is 0).
  In Go, each product is converted to `float64` on its own, or arm64 fuses it into the add and the hash moves.
- **The territory shader and the pick invert the warp**: two Newton steps from `w = w'` (5e-8 on `earth-2`, against
  1.7e-3 for one cell). A tile that its cell's inverse misses refuses the globe; a test runs every tile of every shipped
  board through it.
- **The creases stay, for now** (the owner's call). Where rows of tiles cross a face edge they turn: 6.8° at the median
  on `earth-2`'s land, up to 17° next to a corner. A relaxation table could smooth them later and keep the bit-for-bit
  rebuild.
- **Tile order**: a new board numbers its tiles in canonical id order (the corners, then the 30 edges, then each face's
  inside, row by row). **`earth-1` keeps three's walk order, because its ids are the ones its ledger holds.** Canonical
  ids are stored in 64 bits (they pass 2³² above `cols` of about 20,000); tile ids are ranks and stay 32-bit.

## The files of a board

- **No coordinates file, on any board.** Every app rebuilds the positions from the lattice and the runs. The backend
  needs positions only for `Within`, `Nearest` and `Spacing`, so a tolerance would do, but the exact rebuild costs
  nothing and checks the board: **the backend refuses the boot on positions that do not hash to the manifest's
  `positionsHash`.**
- **On a page, a hash that does not match is logged, not fatal.** The ids come from the runs, so an ulp of difference
  moves a tile by under a metre.
- **Every app carries every board, committed, and the frontend serves every board's files forever** (`npm run map`,
  `make map`). The backend builds a board's ground only when a map plays it: about 57 bytes a tile.
- **The test board `fixture-1`** (a coarse earth, 2,998 tiles) is written into each app's test data alone: never in
  `/map/boards`, `generated/` or `static/`.

## A tile names its board

- **Every row of a tile and every ledger event names its board, and every event its map.** Readers tell an arena's
  events apart by that column, never by times.
- **The boot refuses a map whose era plays a board the process does not carry, and rows that name another board than
  the era's**: a skipped remap would boot old ids onto new ground.
- **Every answer that names tiles names their board, by name**: `GetMap`, the stream's opening heartbeat, the histories'
  `eras`, `GetLedger`, the vandal squad's graffiti.
- **A page that reads another board than the one it drew reloads** (the owner: a reload, not a rebuild in place). See
  the page's [The board the page draws](../apps/frontend/docs/board-reload.md).
- **A history draws each era on its own board, with a visible cut.** The rewinders (`GetReplay`,
  `GetRecentMapHistory`) keep the board the world plays now and never cross into another, so a window across a switch
  starts at it, as after a reset. So a clip plays one board.
- **The operator's tools act on the current board's events only** (`FindPlayers`, `TopPlayers`, `RevertPlayer`,
  `GetLedger`).
- **A device that struggles cannot get a smaller board**: every player shares the tile ids.

## Sizes read the board

- **A bonus never pays more than a full click bank**, since past bonuses inflated the economy. So what pays keeps its
  tile count on every board: a bomb's, a mine's and a spread's rings, an enclosure's most, the virus's infections, the
  seeds' shields, the XP, the titles, the missions' goals, the antibot's thresholds and the toll. Only what describes the
  map scales.
- **One rule in every app**: a board's length ratio is its spacing over `earth-1`'s (0.004063093462255102); its density
  is that ratio's square, inverted. A count of tiles is `max(1, round(n × density))`, a length `x × length`, a zoom
  `z ÷ length`. On `earth-1` every value is the old one, to the bit. A threshold reads the board it is used on, not a
  constant, so it holds on `siege-1` too.
- **A radius in rings follows the board on its own**: rings × the board's measured spacing. That is right for a bomb,
  which pays tiles. **`charges.rally.rings` is the one rule value the operator changes at a switch**: a rally pays nothing
  itself, so it keeps its ground (18 rings on `earth-1`, 36 on `earth-2`).

## Slow devices

- **A denser board adds no pixel work, but it adds work per tile.** At the same zoom a tile covers a quarter of the
  pixels. So the page must do nothing per tile on every frame: no tile point where the painted flags cover the globe,
  only the chunks in sight drawn, the pick on the CPU from the lattice cell, a compact memory layout. See the page's
  [The tiles out of sight are not drawn](../apps/frontend/docs/far-side.md),
  [The tile under the pointer](../apps/frontend/docs/tile-positions.md#the-tile-under-the-pointer) and
  [What a tile costs on the GPU](../apps/frontend/docs/tile-layout.md).
- **The outlines grow with the coastline, not with the tiles**, and on `earth-2` they were most of a frame's vertices.
  See [The countries' outlines](../apps/frontend/docs/country-outlines.md).
- **Not measured yet**: a real low-end phone, and a school laptop with integrated graphics.

## Arena boards

- **`arena.board` is a rule set's knob**: the board an arena's map plays (by default, the world's). The arena's era opens
  with it and the world's era resumes at its close; the pages reload during the freeze. See the backend's
  [Arena battles](../apps/backend/docs/arenas.md).
- **Capital Siege plays `siege-1`, with no spread and no rally.** An unlimited spread was inflation and its animation
  spammed the screen; with none, 15 players at a click a second fill `siege-1` in about 30 minutes (its `cols` was picked
  for about 27,000 tiles). A rally's ring is rings × spacing, so the world's 36 rings would be about 2,860 km there.

## The world's switch to `earth-2`

The world switched from `earth-1` to `earth-2` once. A later switch works the same way, with a new carry-over file.

- **Two steps: a deploy, then the operator's call.** The deploy carries the new board, its `boards` row and the
  carry-over file, and changes nothing for players. Then the operator calls `AdminService/SwitchBoard{map, board,
  dry_run}` (the MCP tool `planet_switch_board`) at a quiet hour.
- **The carry-over gives each new tile one parent**: the old tile whose lattice cell holds the new tile (the tile a
  click there would have taken). Where that cell is sea, the parent is the nearest old tile among the cell's neighbours
  within 0.6 old spacings; otherwise there is none, so new coasts and islands start blank. The first design ("the
  nearest old tile within 0.6 spacings") left holes inland, because `earth-1`'s cells are uneven. An old coast tile with
  no child loses what it held (66 tiles from `earth-1` to `earth-2`).
- **One transaction, under the staging, flush and tiles locks**: each new tile takes its parent's owner and holder;
  **each old tile's shields are split across its children, keeping the total** (10 → 3, 3, 2, 2), so a switch creates
  no protection; each mine and trap moves to the child nearest it; live viruses end; fortify locks are dropped and
  settled again on the new board; the new era starts in the same transaction.
- **One `board_switched` ledger event, and it is no take**: no `TilesTaken`, no XP, no mission, no stat. It is appended
  under the locks right after the commit, so it comes before any take on the new board; the era is the switch's record.
  The relay tells it as `BoardSwitched`, which the chat and Discord announce.
- **`tiles.board` has no foreign key**: the key's check of a million rows held every click for minutes. The boot's guard
  keeps the rows on the era's board.
- **Then a new epoch**: every stream is cut, and every page reloads onto the new board.
- **Every click waits for the whole switch**: 7.9 s in production for `earth-2`. A click times out on the page after
  5 s and is rolled back, so a switch goes at the quietest hour.
- **Refused**: another map than the world's, a board the process does not carry or has no carry-over to, the board the
  world plays already, and any call while an arena is open (read again under the locks). The dry run answers the counts
  and changes nothing.
- **No switch back, by design**: no carry-over leads from `earth-2` to `earth-1`, which would lose three shields in
  four. An undo is a restore from the backup (runbook, step 9). A build from before boards cannot be deployed again: roll
  forward.
- **Scoring does not know about a switch.** An open round's starts are counts of the old board's tiles, so every flag's
  gain jumps by its whole carry-over (one flag "gained" 94,224 tiles). Until scoring rescales its open rounds on
  `BoardSwitched` (not built), the operator does it by hand (runbook, step 7).
- **A history across a switch carries the map over at the cut**, with the same carry-over file (`ledger.Carry`). A
  history across a switch with no carry-over file is refused, never drawn on a blank board. The carry-over counts no
  hits.

## The operator's runbook

1. **Deploy** the backend and the page that carry the new board, its `boards` row, the carry-over file, and its
   landmass and province names in every language.
2. **Check that no arena is open** and no Final Battle starts within 48 hours (`gamemaster_get_schedule`).
3. **Pick the quietest hour**, the one with the fewest takes:
   `docker compose exec postgres psql -U clickplanet -c "select extract(hour from taken_at) h, count(*) from planet.ledger_events where taken_at > now() - interval '3 days' and map = 'world' group by h order by count(*)"`.
4. **Back up the world's rows** a minute before, on the box:

   ```
   docker compose exec postgres pg_dump -U clickplanet -d clickplanet --data-only \
     -t planet.tiles -t planet.provinces -t planet.mines -t planet.traps -t planet.viruses > before-switch.sql
   ```

5. **The dry run**: `planet_switch_board {"map": "world", "board": "<new>", "dry_run": true}`. Check the counts: tiles
   carried and blank, held before and after, old tiles dropped, shields a few dozen fewer at most, mines and traps lost
   near 0.
6. **The switch**: the same call without `dry_run`. The log line `carried the map onto its new board under the locks`
   says how long the clicks waited (`journalctl CONTAINER_NAME=cp-backend | grep "under the locks"`).
7. **Right after**: save each rule set that holds `charges.rally.rings` with the ring count that keeps its ground
   (`planet_get_rules`, `planet_save_rule_set`; a save of the set in force applies at once). Then rescale the open
   round's starts: each flag's start in `scoring.round_starts` times its tiles after the switch over its tiles before
   (from the backup through the carry-over file; a flag with no tile takes the map's ratio). Keep the old rows in a
   table aside until the round is scored.
8. **Watch**: the Warn `the map switched boards`, the World chat's line and Discord's `@everyone`; `docker stats
   cp-backend` (the old ground stays loaded beside the new one until the next boot); players who cannot load the globe
   (`GetMap` has more batches).
9. **If it went wrong**: a refused or failed switch changed nothing. To undo a switch made, within minutes: stop the
   backend; in psql, `DELETE FROM planet.<table> WHERE map = 'world'` for `tiles`, `provinces`, `mines`, `traps` and
   `viruses`, and `DELETE FROM planet.eras WHERE map = 'world' AND board = <new board's id>`; then
   `docker compose exec -T postgres psql -U clickplanet -d clickplanet < before-switch.sql`; start the backend. Every
   page reloads onto the old board. Lost: every take, shield, mine, trap and virus since the switch (their events stay
   in the ledger under the new board, which no reader shows once it has no era). Kept: the XP, missions and stats they
   paid, the chat line and the Discord ping, and each browser's note that it saw the "world grew" moment.
