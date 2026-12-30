# Tile positions and the tile under the pointer

## Positions are rebuilt from the board's runs

**The browser downloads only which lattice points are tiles, and works out every position itself.** The lattice never
changes, so a board's runs (`runs-<hash>.bin`, 121 KB for `earth-1`) are enough. There is no file of positions on any
board: the 5.2 MB coordinates file it replaced made the globe show at 3.75 s on Fast 4G instead of 1.3 s.

- **The rebuild runs in a worker** (`latticeWorker.ts`) because of engines with no JIT: 60 to 90 ms normally, 1.5 s on
  JavaScriptCore with its JIT off (iOS Lockdown Mode), a frozen page for that long. A worker that fails is logged, and
  the page rebuilds on its own thread from the same runs, which it copied to the worker rather than moved.
- **The worker starts as the runs are fetched**, not once they are in, so its script loads meanwhile (a round trip
  saved on Fast 4G).
- The worker also returns the cells the territory layer and the pick use (`cellsOf`) and the chunks the page culls by
  (`chunksOf`, see [The tiles out of sight are not drawn](far-side.md)).
- `cellsOf` builds the occupancy bits and prefix counts directly. When canonical ids arrive in order, tile index
  and texel are identical. Both directions use one immutable array, transferred once. For a differently ordered
  board such as `earth-1`, counting the set bits before an id gives its texel and a separate array gives the inverse.
- Province and landmass footprints read the same unit-sphere positions as the points. Each footprint's key
  identifies its flag. If the grounds arrive after the owners, the territory texture already has each flag
  at its texel, so rebuilding the footprints needs no extra flag array.

## The positions must match to the bit

**Every app computes the same float32 bits for every tile.** A tile's position is where it is drawn, and the borders,
the outlines and the terrain were cut from the same positions: one ulp (the last bit of a float) off is a tile that
does not line up. So `lattice.ts` does three.js's own arithmetic from `PolyhedronGeometry` and nothing else:

- each lerp as `a + (c - a) * t`, normalizing as `* (1 / length)`, `length` as `Math.sqrt(x * x + y * y + z * z)`, and
  `Math.fround` into float32;
- only `+ - * /` and `Math.sqrt`, which IEEE 754 rounds the same on every engine. **Never `Math.hypot`, `Math.pow` or a
  trig function**: their last bit is the engine's choice;
- esbuild's default minify, which renames but does not reorder arithmetic.

**Every copy keeps the same rule**: the backoffice's (`src/boards/lattice.ts`) and the backend's
(`embedded_board/lattice.go`, where each product is converted to `float64` on its own line, so the compiler cannot fuse
it into the add: fused on arm64, the hash moves). A warped board (`earth-2`, `siege-1`) warps each point's barycentric
weights and sums them over the rotated corners, in one order of operations every copy keeps (see
[Boards](../../../docs/boards.md#the-geometry)). `scripts/map/lattice.test.mjs` checks the walk against three's own
geometry, and `board.test.ts` that the shipped runs rebuild the manifest's hash.

**The hash is the safety net.** The manifest carries an FNV-1a hash of the positions. A rebuild that hashes to anything
else is logged with the browser's user agent, and the page keeps the positions it computed: the ids come from the runs,
so an ulp moves a tile by under a metre, and there is no other file to read.

**`checkCells` runs only when the hash differs.** It checks that every tile finds its own cell, and throws rather than
paint a tile's flag on its neighbour. Positions that hash right are the ones `latticeCells.test.ts` checks tile by tile
for every shipped board, and the inverse uses only `+ − × ÷` and `Math.sqrt`, so it finds the same cells on every
engine. Run on every load, it cost 180 ms on `earth-2`.

## The tile under the pointer

**The tile under the pointer is found on the CPU, from the lattice cell under the pixel** (`TilePicker.pick`). The
camera is orthographic (every pixel looks down the same axis), so a pixel's ray meets the sphere of radius 1 at its
front; the far side is never picked. `cellOf` then finds the nearest lattice point, as the territory layer's shader does,
and whether it is a tile. On a warped board, two Newton steps undo the warp first (`unwarp`).

- **A pick anywhere in a tile's cell is that tile, at every zoom.** A disc is 0.76 of the spacing wide, so there is
  ground between two discs. The cell is what the territory layer paints and what the hover lights, so a tap between two
  discs takes the tile the hover showed.
- **It replaced a GPU picker**, which drew every tile into a small window round the pointer and read one pixel back.
  The page then waited for the GPU to finish its frame on every hover: 2 to 3 ms a pick on a slow device, 20 ms at
  worst on 1M tiles. It found nothing in the gaps once the tiles took the frame. The CPU pick takes under 0.1 ms.
- **A hover is picked once per frame, not once per mousemove.**
- **The bomb's and the rally's aim use `surfacePoint`**, a ray against the same sphere, not a tile.
