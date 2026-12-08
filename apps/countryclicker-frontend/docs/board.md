# The board

The page plays one board, `d100`: ClickPlanet's warped and rotated lattice at 77 columns, 17,122 tiles about 100 km
apart, in canonical order. A tile's wire id is its index plus one. It replaced `small` (40 columns, 4,641 tiles, 190 km)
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

The master copy is `countryclicker/map/boards/d100/`. The page's copy is `static/boards/d100/`, and
`src/app/viewer/boardsAsset.ts` lists it.

## Regenerate it

```sh
npm run map:generate -- d100
npm run bridges -- d100
npm run terrain -- d100
npm run map
npm run borderLines -- d100
```

Then run `make map` in the backend, so that it holds the same copy. A regeneration renumbers every tile, so the page
and the backend must ship the same board. No match is kept across it, so no remap is written: the backend's migration
that brings a new board deletes the rooms kept on the old one ([matches](../../countryclicker-backend/docs/matches.md#a-new-board)).

A new board is a new name in `BOARD_DEFINITIONS` (`scripts/map/board.mjs`), with its seats (`seats.mjs`) and its sea
lanes (`bridges.mjs`), and the backend's `matches.board`.
