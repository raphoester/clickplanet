# The tiles out of sight are not drawn

**The CPU skips the pieces of the map that cannot show**, so the work follows what is on screen, not the size of the
map. On a test map of 1M tiles the landing view's GPU time went from 8.8 to 1.9 ms.

## The tiles

- **Chunks.** `chunksOf` cuts the tiles into runs of consecutive ids, each short on the globe (about 640 km) and at
  most 1,024 tiles. Tile ids follow the lattice's rows, so a chunk is a piece of a row. Each chunk has a cap of the
  sphere that holds all its tiles, and each 32 chunks a cap of their own, so a block out of sight is skipped whole. The
  lattice worker builds them with the positions.
- **The cull drops only what the shader would drop or the screen would not show**, so the frame is the same. A cap is
  out when it is past the same limb (the visible edge of the globe) the display vertex shader uses, or past the
  screen's edge with room for the largest sprite and a blast's throw.
- **Few draws.** Ranges closer than 8,192 tiles are drawn as one, and there are at most 16. A tile drawn for nothing
  costs the GPU less than one more draw call costs the CPU.
- **Kept while the view moves a little** (`ChunkSight`): the pieces are found with a quarter of the screen's
  half-height to spare, so a drag finds them again every few frames, not every frame.
- **Not when the globe fills the screen** (`CULL_BELOW`, the landing view and below): what is out of sight then is
  mostly the far side, which the vertex shader drops as cheaply, and finding the pieces cost more than it saved.

## Under the painted flags, only the ringed tiles

**While the painted flags cover the globe, only the tiles wearing a ring are drawn** (the front's and the fortify
pulse's). `TileField` counts the ringed tiles per chunk. So the landing view and the idle spin cost the same whatever
the board's size. The tiles under the paint drew no colour but wrote their depth, and where the globe slopes away a
disc stood in front of the outline and cut it: those outline pixels now show.

## The far side

**The vertex shaders still drop the far side on one dot product**, before the texture reads the painted flag costs.
The earth's sphere is opaque at radius 0.999, so half of every pass is behind it. A point at radius r still shows
while its angle past the limb is under `acos(0.999 / r)`; on top come half the tile's disc, half the line's width, and
a blast's throw (`LIMB` and `THROW`, the same in `tileField.ts` and the shader). `borderLines.test.ts` pins `limbOf`.

## The outlines

**The outlines are culled by chunks too** (`outlineChunksOf`). On `earth-2` they drew more vertices than the tiles in
sight, all of them every frame.

- **WebGL2 cannot draw a range of an instanced geometry's instances** (one shape repeated many times) without an
  extension it does not promise. So a pass is up to 8 draws, each a geometry whose attributes start at its range's
  first piece in one shared buffer. The draws keep the pieces' order, so the lines blend as they did, to the pixel.
- **Each set is culled for its widest line and outermost pass**, and a coarse set by its slant, so no pass loses a
  piece its shader would draw.
- **The slack is capped at 0.05 of the globe's radius**: zoomed out, a quarter of the screen would keep most of the far
  side.
- **Also culled when the globe fills the screen**: unlike the tiles, the vertex shader runs a piece's four corners
  before it drops them.

`tileChunks.test.ts` and `borderLines.test.ts` check, on every shipped board and from several cameras, that no tile or
piece the shader would draw is left out.
