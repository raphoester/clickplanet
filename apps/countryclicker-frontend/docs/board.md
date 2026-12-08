# The board

The page carries five boards, one for each map size a room's owner picks ([flow](flow.md#another-map)). Each is
ClickPlanet's warped and rotated lattice, in canonical order, at its own density:

| Size | Board | Columns | Tiles | Spacing | Capitals | Bridges |
|---|---|---|---|---|---|---|
| tiny | `d150` | 51 | 7,575 | 151 km | 235 | 154 |
| small | `d120` | 64 | 11,910 | 120 km | 236 | 187 |
| medium | `d100` | 77 | 17,174 | 100 km | 236 | 206 |
| big | `d90` | 86 | 21,489 | 90 km | 235 | 224 |
| huge | `d79` | 97 | 27,259 | 79 km | 236 | 272 |

Every flag has a capital on every board: the seats give one tile to each country a lattice misses (below). Natural
Earth's New Caledonia, no flag here, has ground on three. `d79` is `siege-1`'s lattice, and with its seats and sea
lanes every file but the manifest is `siege-1`'s, byte for byte.

Play's rooms are `d100`. A tile's wire id is its index plus one. It replaced `small` (40 columns, 4,641 tiles, 190 km)
on 2026-12-08: the owner picked its density from a bench of screenshots, since Europe did not read on `small`.

Its files, each named by its hash:

| File | What it holds |
|---|---|
| `runs-*.bin` | Which lattice points are land: the tiles. |
| `borders-*.bin` | Which country's ground each tile is on. |
| `capitals-*.json` | Each country's capital tile. Only these flags can be played. |
| `bridges-*.json` | The sea crossings between landmasses, ClickPlanet's `{"tiles", "bridges": [[a, b], …]}` (wire ids, the smaller first, in order). A take crosses them as it crosses a touch; the page walks them for the bomb's range and draws them as ClickPlanet's dots, on the sea ([globe](globe.md)). |
| `terrain-*.bin` | Each tile's terrain, for its land colour. |
| `board-*.json` | The manifest: the lattice, the tile count, the spacing and the files. |
| `borderLines-*.bin` | The page's own: the cell edges between two countries and at the coast ([globe](globe.md#clickplanets-parts)). Not in `/countryclicker/map`. |

The master copy is `countryclicker/map/boards/<board>/`. The page's copy is `static/boards/<board>/`, and
`src/app/viewer/boardsAsset.ts` lists them.

## Regenerate it

For each board (`d150`, `d120`, `d100`, `d90`, `d79`):

```sh
npm run map:generate -- d100
npm run bridges -- d100
npm run terrain -- d100
npm run map
npm run borderLines -- d100
```

A sea lane whose two ends snap to one tile on a board cannot be laid there: `bridges.mjs` leaves it out of that board
(`NOT_ON`: Gibraltar on `d150` and `d120`, Bab-el-Mandeb on `d150` and `d90`). Where the Rock is Gibraltar's one tile
(`d100`, `d90`, `d79`), Gibraltar's lane leaves from Málaga, as on `siege-1`.

## The seats

ClickPlanet's seats ([map geometry](../../../docs/map-geometry.md)), in `scripts/map/seats.mjs`: each country no lattice
vertex falls on gets one, a neighbour's vertex on a continent (`takes`, `coast`), the sea's over its island otherwise,
and `beside` when two are nearest one vertex. `d79` takes `siege-1`'s 52 seats. Each coarser board takes the ones of
them it misses too (60 on `d100`, 61 on `d90`, 67 on `d120` and `d150`), Diego Garcia's from `earth-1`, and a seat at
the capital of each country no ClickPlanet board seats (Andorra, Cape Verde, Mauritius, the Faroes…). Where a seat's
nearest vertex is a neighbour's ground, it takes it (Singapore, Bahrain on `d150`). On these lattices every Italian
vertex near Rome touches the sea, so the Vatican and San Marino take coastal ones. A generation fails on a seat that
lands on ground it does not name, or on two seats one vertex; `boardsAsset.test.ts` fails on a flag with no capital.

Then run `make map` in the backend, so that it holds the same copy. A regeneration renumbers every tile, so the page
and the backend must ship the same board. No match is kept across it, so no remap is written: the backend's migration
that brings a new board deletes the rooms kept on the old one ([matches](../../countryclicker-backend/docs/matches.md#a-new-board)).

A new board is a new name in `BOARD_DEFINITIONS` (`scripts/map/board.mjs`), with its seats (`seats.mjs`) and its sea
lanes (`bridges.mjs`), and a size in the backend's `rules` package.
