# The board

The page carries five boards, one for each map size a room's owner picks ([flow](flow.md#another-map)). Each is
ClickPlanet's warped and rotated lattice, in canonical order, at its own density:

| Size | Board | Columns | Tiles | Spacing | Capitals | Bridges |
|---|---|---|---|---|---|---|
| tiny | `d150` | 51 | 7,519 | 151 km | 168 | 114 |
| small | `d120` | 64 | 11,853 | 120 km | 169 | 137 |
| medium | `d100` | 77 | 17,122 | 100 km | 176 | 159 |
| big | `d90` | 86 | 21,439 | 90 km | 174 | 171 |
| huge | `d79` | 97 | 27,214 | 79 km | 184 | 224 |

Play's rooms are `d100`. A tile's wire id is its index plus one. It replaced `small` (40 columns, 4,641 tiles, 190 km)
on 2026-12-08: the owner picked its density from a bench of screenshots, since Europe did not read on `small`.

Its files, each named by its hash:

| File | What it holds |
|---|---|
| `runs-*.bin` | Which lattice points are land: the tiles. |
| `borders-*.bin` | Which country's ground each tile is on. |
| `capitals-*.json` | Each country's capital tile. Only these flags can be played. |
| `bridges-*.json` | The sea crossings between landmasses. The page does not draw them yet. |
| `terrain-*.bin` | Each tile's terrain, for its land colour. |
| `board-*.json` | The manifest: the lattice, the tile count, the spacing and the files. |
| `borderLines-*.bin` | The page's own: the cell edges between two countries and at the coast ([globe](globe.md#the-border-lines)). Not in `/countryclicker/map`. |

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
(`NOT_ON`: Gibraltar on `d150`, `d120` and `d79`, Bab-el-Mandeb on `d150` and `d90`).

Then run `make map` in the backend, so that it holds the same copy. A regeneration renumbers every tile, so the page
and the backend must ship the same board. No match is kept across it, so no remap is written: the backend's migration
that brings a new board deletes the rooms kept on the old one ([matches](../../countryclicker-backend/docs/matches.md#a-new-board)).

A new board is a new name in `BOARD_DEFINITIONS` (`scripts/map/board.mjs`), with its seats (`seats.mjs`) and its sea
lanes (`bridges.mjs`), and a size in the backend's `rules` package.
