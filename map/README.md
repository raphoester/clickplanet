# The tile map's geometry

A map's geometry is a **board**: a set of immutable files in `boards/<name>/` that every app reads its tiles from. See
[Boards](../docs/boards.md) for how the game plays several.

| board | lattice | tiles | apart | plays |
| --- | --- | --- | --- | --- |
| `earth-1` | three's, `cols` 301 | 260,503 | 25.9 km | history only (the world before `earth-2`) |
| `earth-2` | warped and rotated, `cols` 590 | 1,004,682 | 13.1 km | the world |
| `siege-1` | warped and rotated, `cols` 97 | 27,259 | 79.4 km | Capital Siege's arena |

A board's files: the manifest (`board-<hash>.json`, which names the others), the runs (which lattice points are
tiles), the borders (whose ground each tile is on), the capitals, the bridges, the terrain, and for `earth-2` and
`siege-1` the provinces. Formats are [below](#format).

## How the apps share it

- **There is no coordinates file.** Every app rebuilds every tile's position from the lattice and the runs, to the bit,
  and checks it against the manifest's `positionsHash` (see [Tile
  positions](../apps/frontend/docs/tile-positions.md)). The 5.2 MB coordinates file it replaced slowed the globe's
  first view by more than two seconds.
- **No app keeps its own generator or its own numbers.** Each carries a committed, byte-identical copy of the boards
  it reads, as each carries `/proto`, because each app builds from its own directory as its Docker build context and
  cannot read the repo root:

  | app | copy | refreshed by |
  | --- | --- | --- |
  | frontend | `apps/frontend/static/boards/<name>/`, and every manifest in `src/app/viewer/boardsAsset.ts` | `npm run map` |
  | backend | `apps/backend/generated/map/boards/<name>/`, embedded | `make map` |
  | backoffice | `apps/backoffice/src/gen/map/<name>/`, the manifest, the runs and the capitals | `npm run map` |

- **A file's name carries the first 8 hex of its sha256**, so a stale copy shows by eye, not by symptom. The manifest
  names the others, so its own hash changes whenever any of them does.
- **The backend refuses a board whose positions do not hash to the manifest's, or whose file holds another tile
  count**, and so refuses to boot on the board the map plays. Drift here silently moves every player's territory, so it
  is worth a crash. Every board an app carries needs a row in planet's `boards` under the same hash, shipped by the
  migration that ships the board.
- **Tile id = position index + 1.** Positions are 0-indexed; wire ids are 1-based, and 0 is never a tile.
- **The tests' board, `fixture-1`, is not in `/map`**: a coarse earth at `cols` 31 that `npm run map:fixture` writes
  into each app's test data alone.

## One oracle

**A tile exists exactly where a country does.** `groundOf(lon, lat)` in `apps/frontend/scripts/map/ground.mjs` answers
a country code or `SEA` from Natural Earth 1:50m, and `npm run map:generate` writes the runs and the borders from that
one answer. So "is this land" and "which country is this" cannot disagree, and a tile in no country cannot be built.
Two datasets (a land mask and Natural Earth) used to answer the two questions, and disagreed on about 6,000 coastal
points: tiles floating on open water with no border, and islands with nothing to click.

- **The Natural Earth tag is pinned** (`NATURAL_EARTH_TAG`, `v5.1.2`): two runs a year apart must give the same board.
  Moving the pin renumbers every tile.
- **The ice shelves are ground, and they are Antarctica.** Natural Earth keeps them in a file of their own, inside no
  country, so they were holes in the continent.
- **A cell that is mostly lake is water** (`mostlyLake`: more than half of 19 points over the cell). The cell, not the
  point, because a lake is often narrower than a cell, and a point that falls in a reservoir would cut a cell of water
  out of the land. `DRY` lists the lakes that stay land: salt pans that fill a few years a century, drained reservoirs,
  the steppe's shallow salt lakes.
- **Every country has at least one tile: its seat** (`scripts/map/seats.mjs`, one list per board). A country smaller
  than a cell, or an island nation whose islands all fall between points, would have no ground: no tile to take and no
  place for a first visit's camera to open on.
  - A country on a continent takes its neighbour's point nearest it, on the coast or inland as the country is.
  - An island country is **one** tile, on its capital's island. Never a tile per island: the Seychelles spread over
    1,200 km.
  - On a coarse lattice two islands can share a nearest point: `beside` names the seat that keeps it.
  - The generator refuses a seat for a country with ground of its own, an island seat on a country's ground, and two
    seats on one point.
- **Every fault between the tiles and the oracle is zero, and `npm run map:audit` fails on any one.** They are not a
  budget that creeps: the runs and the borders come from one call, so a fault is a broken generator. The audit also
  fails on a flag the game ships with that has no ground.
- **Two tiles are the same landmass when they touch on the lattice and carry the same country.** A distance threshold
  was used first: the spacing varies about 25% across a face, so one radius reached past the neighbours and joined two
  islands across a strait.
- **About 250 tiles have no neighbour at all** (one-tile islands). Anything that reads adjacency must handle an empty
  set of neighbours.

## Capitals and bridges

The [arena](../apps/backend/docs/arenas.md#seeds), [reach](../apps/backend/docs/reach.md) and
[Void](../apps/backend/docs/void.md#what-the-front-can-reach) use these files. Tiles are named by their wire id.

- **Capitals are picked by rule, with no hand-kept list** (`scripts/map/capitals.mjs`, from Natural Earth's populated
  places): the country's main capital (not the alternate one), else a territory's or a claimed capital, else its
  biggest place; the country's own place before one of a land it absorbs. The capital is the country's tile nearest
  the city.
- **Bridges are of three kinds** (`scripts/map/bridges.mjs`), each landing on a coast tile, and on a capital only when
  its land has no other coast:
  - **Stepping stones, generated**: two pieces of land get a bridge between their nearest coast tiles when no third
    piece is nearer to both. So every piece is joined, a strait is crossed where it is narrowest, and an island chain
    island by island.
  - **Sea lanes, placed by hand** (`LANES_BY_BOARD`), for the crossings the stones do not make (the oceans, the Tasman,
    Gibraltar). Each end is a point snapped to the nearest coast tile within 150 km (as many spacings on a coarser
    board), or the generator stops. The points are pinned:
    moving one moves a bridge.
  - **Second ways, generated after both**: while one bridge alone holds some land to the rest, the shortest other
    crossing is added, normally landing at least 250 km from the first on one shore. This gives each island group
    two ways in.
- **Both ends must touch a common body of water.** Flooding adjacent water points identifies the lakes and ocean.
  A coast tile can face several of them. When the separation rule picks a different lake, the generator keeps
  the two land masses and replaces the crossing with the nearest local alternative, using a distinct landing
  on each side that has room. Doing this after the search preserves unrelated island chains. A misplaced
  hand-pinned lane fails generation. The archived `earth-1` board retains its original bridges for replays.
  Only the listed crossings grant reach. Sharing the same ocean alone grants none.
- **The audit fails** on a country with ground and no capital, a capital off its ground, bridges that differ from a
  fresh run, and land no bridge reaches. The backend refuses to boot on a capital off its ground.

## Regenerating renumbers every tile

A tile id is a rank among the tiles in the board's walk, so adding or removing one tile moves every id after it. **Prefer a new board**: a new tile set ships as a new board with its own row in
planet's `boards`, and the old board stays for history (see [Boards](../docs/boards.md)). A board regenerated in place
needs the remap below.

**Regenerating a board unchanged writes it byte for byte**, border lines and names included. That is the test of any
change to the generator that should change nothing.

The checklist, which the generator prints (`<board>` is the board's name; none means `earth-1`):

1. `cd apps/frontend && npm run map:generate -- <board>`: the runs, the borders and the capitals. In place, on a board
   players hold, add `--remap ../backend/internal/planet/internal/migrations/<ts>_remap_tiles.up.sql` on the **first**
   run (see below).
2. `npm run bridges -- <board>` and `npm run terrain -- <board>`: both rewrite the manifest. A board written the first
   time has neither until these run, and `npm run map` copies it nowhere until its manifest names every file.
3. `npm run provinces -- <board>`, for a board with provinces: the provinces and their names.
4. `npm run borderLines -- <board>` and `npm run landmassNames -- <board>`: the page's own files.
5. `npm run map` (frontend), `cd apps/backend && make map`, `cd apps/backoffice && npm run map`. Commit every copy.
6. `npm run map:audit -- <board>`: every fault must read zero.
7. Run Claude Code's translate skill (`.claude/skills/translate`) for the landmass and province names.

### The remap

`--remap <path.up.sql>` writes the postgres migration, and its `.down.sql`, that follows every tile across. **A tile's
position does not move, only its id**, so a tile in both tile sets can be followed.

- **The mapping is monotonic** (both sets are the same lattice in the same walk order), so it run-length encodes to a
  few thousand rows. `migrations_test.go` runs it against a real postgres, both ways.
- **A tile's row is copied whole**, not column by column, so every column goes with it, including ones a later
  migration adds.
- **A landmass id moves too**: it is a row of the borders file. The migration follows each old landmass to the new one
  its tiles are on, for the landmass a fortify in the ledger names. A split landmass goes to the piece that holds most
  of it. No lock moves: a lock is a province's, and the boot settles a new cut's provinces again.
- **A take on a tile the new map does not have is deleted**: kept, a revert would write to an id that now means other
  ground.
- **The remap is computed against the board in `/map`**, so pass `--remap` on the first run. A second run over its own
  output writes an identity migration.

## Format

Little-endian throughout. Every array of 4-byte values is aligned to 4 bytes: the browser's typed arrays throw on a
misaligned view, and the globe then does not load at all.

**The manifest**, `board-<hash>.json`, typed in [`board.ts`](../packages/globe/src/domain/board.ts):

```json
{
  "name": "earth-1",
  "body": "earth",
  "lattice": {"cols": 301, "warp": null, "corners": null, "order": "three"},
  "tiles": 260503,
  "spacing": 0.004063093462255102,
  "positionsHash": 1068665823,
  "files": {"runs": "runs-<hash>.bin", "borders": "…", "capitals": "…", "bridges": "…"}
}
```

- `lattice`: `cols` steps along each icosahedron edge. A warped board's `warp` is `{"a", "b", "c"}` and its `corners`
  the 36 float64s of three's corners turned by the rotation; `order` is `three` or `canonical`, and every reader
  refuses another.
- `spacing`: the median arc between two touching tiles, in radians.
- `positionsHash`: FNV-1a over the tiles' positions as float32 words, x, y, z per tile in tile order.

**The runs**, `runs-<hash>.bin`: ranges of canonical ids, ascending.

```
"CPRN" | uint32 version (1) | uint32 count | count × (uint64 first, uint64 last)
```

**The borders**, `borders-<hash>.bin`:

```
uint32 header length | JSON {"tiles": N, "codes": [...]} | N uint16 landmass | 0-2 pad | frames | totals
```

`codes[k]` is landmass `k`'s ISO code, so one country has many landmasses; landmass 0 is no country. **The header and
the landmass table are both padded to 4 bytes**: an odd tile count left the next table on a 2-byte boundary, and the
globe did not load. Every map until then had an even count, so it only appeared when one did not.

**The terrain**, `terrain-<hash>.bin`:

```
"CPTR" | uint32 version (1) | uint32 points | runs to the end
```

One kind per lattice point in canonical order, as runs: a byte with the kind in the high four bits and the length less
one in the low four; a run of 16 or more sets the low four to 15 and carries its length less 16 after it as a varint
(seven bits a byte, low first). Kinds 0-7 are land, 8-10 the sea one to three steps from land, 11 the open sea. See
[The terrain](../apps/frontend/docs/terrain.md).

**The border lines**, the frontend's own file (see [The countries'
outlines](../apps/frontend/docs/country-outlines.md)):

```
"CPBL" | uint32 version (3) | uint32 runs | uint32 corners
       | runs × uint32 corners in the run | runs × 2 uint16 landmasses either side, the sea 0
       | runs × 3 int16 first corner | for each corner after its run's first: 3 zigzag varints, x y z less the corner before
```

A corner is where the ground's cells meet, its unit direction × 32767 rounded. Zigzag is `(d << 1) ^ (d >> 31)`.

**The province lines**, the frontend's own file:

```
"CPPL" | uint32 version (1) | uint32 outline | uint32 provinces | uint32 the outline's pieces | uint32 spans
       | uint32 lines' bytes | the lines, a "CPBL" version 3 blob whose sides are two provinces
       | spans × 2 uint16 provinces either side | spans × varint pieces
```

`outline` and `provinces` are the 8 hex of the two files' names, as numbers: the file pairs with those two alone. A
span is the pieces of the country lines in a row with the same two provinces on either side.

### Provinces

**`provinces-<hash>.bin`**, written by `npm run provinces -- <board>` for a board whose definition has a
`provinceFloor`. How the provinces are cut and named: [Provinces](../docs/provinces.md).

```
"CPPV" | uint32 version (1) | uint32 tiles | uint32 provinces, none included | uint32 borders
       | provinces × 5 float32 frame | provinces × uint32 tiles | provinces × uint16 landmass | tiles × uint16 province
```

Province 0 is none. `borders` is the 8 hex of the borders file's name the provinces were cut on, as a number: its
landmass ids are the ones the provinces name, and a reader refuses another.

### The carry-over

**`/map/carries/carry-<from>-<to>-<hash>.bin`** names, for each tile of a new board, the tile of an old one it comes
from: what the world's switch of board reads once (see [Boards](../docs/boards.md)). `npm run map:carry -- earth-1
earth-2` writes it from the two boards' runs alone; `make map` copies it to the backend, its one reader.

```
"CPCA" | uint32 version (1) | uint32 from's positionsHash | uint32 to's positionsHash | uint32 from's tiles |
uint32 to's tiles | to's tiles × varint
```

Each varint is a tile's parent less the parent of the tile before it, zigzagged. A parent is a 1-based tile id of the
old board, or 0 for none. The backend refuses a file whose boards are not the ones it carries.

**A new tile's parent is the old tile whose cell holds its position**: the tile a click there would have taken. Where
that cell is sea, it is the nearest old land neighbour within 0.6 of the old spacing; otherwise none, so a new coast
or island starts blank.

## The lattice

Every board is cut from one lattice: an icosahedron's 20 faces, each a triangular grid. A point is `(face, i, j)`.

- **Every point has exactly 6 neighbours, and the 12 icosahedron corners have 5**, so the backend takes adjacency
  straight from the lattice rather than by searching.
- **A point's canonical id does not depend on which face reaches it**: the 12 corners, then the points inside each of
  the 30 edges, then each face's inside, row by row (`canonicalId` in
  [`lattice.ts`](../packages/globe/src/domain/lattice.ts)). The runs are ranges of canonical ids.
- **`earth-1`'s tile ids are ranks in three.js's walk of the lattice**, because those are the ids its ledger holds.
  The other boards' ids are ranks in canonical order.
- **A warped board's points are warped so every cell covers about as much ground**, then turned so the twelve
  five-neighbour corners are at sea (see [Boards](../docs/boards.md#the-geometry)).
- **Nothing builds three.js's geometry any more**: every reader walks `lattice.ts`'s arithmetic (the backoffice and the
  backend in their own copy), and `scripts/map/lattice.test.mjs` checks it against three's, to the bit. Latitude is
  `asin(y)` and longitude `atan2(z, −x)` everywhere in the map scripts.
