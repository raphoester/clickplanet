# What a tile costs on the GPU

Each tile hands the GPU a few numbers that each frame reads: its place, its flag, its province, and whether it is
hovered, shielded or pulsing. At `earth-2`'s 1M tiles, one byte per tile is a megabyte.

## Two layouts

**`TileField` has two layouts, and HD graphics picks one** (see [HD graphics and the pixel ratio](pixel-ratio.md)):
plain, 36 bytes a tile, with HD off; compact, 20 bytes a tile, with HD on.

- **Compact: a flag is a number, not a rectangle.** `ids.x` is a u16 flag number (0 is no owner). The vertex shader
  (the GPU program run once per tile) reads the flag's atlas rectangle from a small texture of one row per flag: one
  read per tile, not one per pixel. A u8 cannot hold it: the atlas has 256 flags and 0 is taken.
- **Plain: 32-bit floats alone, and no texture read in the vertex shader.** The rectangle is packed into two floats
  (`x + y × 2048`); every atlas coordinate is a whole pixel and the sum stays under 2^24, so it is exact in a float.
  `tileField.test.ts` pins both.
- **Small integers are read as exact floats.** `ids` is a `Uint16Array` and `marks` a `Uint8Array`, not normalized, and
  the shader declares them as float vectors, so every test it makes is unchanged. `#define`s give both layouts the same
  names.
- **Every buffer's stride is a multiple of 4 bytes.** ANGLE on Metal (Chrome and Safari on Macs and iPhones) copies a
  vertex buffer whose stride (the bytes per tile) is not into a padded buffer of its own, so a lone u8 per tile would
  cost more than the f32 it replaced. `tileField.test.ts` pins the stride.
- **Why compact is behind HD graphics.** The white globe on Windows Chrome with an Intel GPU could not be reproduced
  elsewhere, and compact reads integer buffers that nothing else in the game uses. A player with a broken globe turns
  HD off and gets the plain layout.
- **Not done yet:** once compact is seen working on such a machine, delete the plain layout (`plainLayout`, the
  `#else` half of the display vertex shader, `compact` in `Graphics`). If one driver mishandles one integer type, that
  one value can go back to an f32 attribute of its own.

## A tile carries its province

**A tile carries its province, not its landmass** (on a board with no provinces, the province is the landmass). A
board's provinces are cut landmass by landmass, in order, so a landmass's provinces are one span of ids
(`ProvinceSpans`, which refuses a file where they are not). The shaders light a landmass, or run a fortify wave over
it, as a span, and the plain layout's vertex shader still reads no texture.

## Texture sizes

**Every texture sized by the board stays under 2,048 rows where it can, and never passes 4,096.** WebGL2 guarantees
2,048; some players' GPUs take no more than 4,096 (`MAX_TEXTURE_SIZE`).

- **`tileData` (each tile's flag and province for the territory layer) is 1,024 texels a row.** At 512, `earth-2`'s
  tiles fill 1,963 of 2,048 rows, and a slightly larger board none; at 1,024 they fill 982.
- **The terrain is 2,048 a row**: `earth-2`'s 3.5M lattice points fill 1,700 rows, which 1,024 a row could not hold.
- **The provinces' table is a row a province**: `earth-2`'s 2,098 rows pass 2,048, so `BorderField` accepts up to
  4,096 and refuses more.
- The vertex buffers have no such limit.

## Uploads

- **A map read usually fills a contiguous range.** For at least 128 writes spanning at most twice as many tiles,
  `TileField.patch` records a single attribute range during the writes. More scattered changes retain the short
  ranges from `spans.ts`, so two clicks at opposite ends of the planet stay separate.
- **The three territory textures share one upload.** `textureRows.ts` groups the dirty rows into at most 16 ranges
  per texture. For initialized WebGL2 textures it saves the binding and 2D unpack settings once, writes from
  element offsets in the original arrays, and restores state before returning to Three. No rows means no queries.
  The fast path checks the handle and version in Three r170's renderer properties on each upload. The public
  copy path handles missing properties, incompatible formats and textures awaiting initialization or restoration.
  ClickPlanet schedules a redraw when the context returns, even if the camera is still.
  When upgrading Three, check the three textures after scattered live changes and a context loss.
- **Never replace a tile attribute; mutate it in place.** A replaced attribute makes the renderer rebuild the whole GPU
  buffer instead of patching it.
- **The earth and the territory layer share a sphere.** `innerSphere()` builds its 26,012 vertices and 16-bit
  triangle indices directly from the 51-step lattice. Apply the radius before float32 rounding so a pixel on
  the boundary lands in the same cell. Neither shader needs UV seams. `sphere.test.ts` compares every triangle
  and normal to Three's detail-50 geometry.
