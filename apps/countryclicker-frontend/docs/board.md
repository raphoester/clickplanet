# The board

The page plays one board, `small`: ClickPlanet's warped and rotated lattice at 40 columns, 4,641 tiles, in canonical
order. A tile's wire id is its index plus one.

Its files, each named by its hash:

| File | What it holds |
|---|---|
| `runs-*.bin` | Which lattice points are land: the tiles. |
| `borders-*.bin` | Which country's ground each tile is on. |
| `capitals-*.json` | Each country's capital tile. Only these flags can be played. |
| `bridges-*.json` | The sea crossings between landmasses. The page does not draw them yet. |
| `terrain-*.bin` | Each tile's terrain, for its land colour. |
| `board-*.json` | The manifest: the lattice, the tile count, the spacing and the files. |

The master copy is `countryclicker/map/boards/small/`. The page's copy is `static/boards/small/`, and
`src/app/viewer/boardsAsset.ts` lists it.

## Regenerate it

```sh
npm run map:generate -- small
npm run bridges -- small
npm run terrain -- small
npm run map
```

Then run `make map` in the backend, so that it holds the same copy. A regeneration renumbers every tile, so the page
and the backend must ship the same board. No match is kept across it, so no remap is written.
