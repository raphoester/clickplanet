# The terrain and the light

## The terrain

**The globe is drawn as a board game, not as a photo**: each cell of land one flat colour of eight kinds, the sea three
bands of lighter blue along the coast, then one flat deep blue. It replaced a 4096 × 2048 satellite photo: about 43 MB
on the graphics chip and 736 KB to download, for ground the flags cover almost everywhere (on the live map, all but one
tile was held). The terrain is a 74 KB file, and the GPU memory of the page fell by half.

- **A kind of land is exactly a tile.** The terrain is cut from the board's runs, so a one-tile island is land across
  its whole cell and a one-tile lake is water. The photo had to be corrected toward the tiles and never reached every
  island. `npm run map:audit` fails on a point astray. The territory layer reads a land kind as "this point is a tile".
- **The file is a kind per lattice point, stored as runs** (one byte holds a kind and a length), since a kind holds for
  long stretches: 74 KB on `earth-1` where a byte a point is 906 KB. Format in
  [`/map/README.md`](../../../map/README.md#format).
- **The territory layer paints the land and the coast at every zoom** (see [The zoomed-out view](zoomed-out-view.md)),
  from a texture of one byte a point. A tile's ground is under its flag, so zoomed in it shows between the discs. The
  open sea is left to the earth's sphere under it. Zoomed in, the layer now runs where it was off before, so a frame
  costs more there; still less than the landing view, which every device already draws. **With no flag painted, it
  stops at the ground**, before it reads the tile and the flag.
- **Each cell of land is up to 4% lighter or darker**, from a hash of its id that is the same on every GPU, so a patch
  of one kind is not one flat colour. **Zoomed in, each cell's hexagon edge is 14% darker**, so the land between the
  discs reads as a board of cells, and an empty tile on snow (a white veil on near-white ground) still shows.
- **The open sea is dark on purpose.** A pale sea hid the light-blue flags (Greece; Palau, 8.7% of the map). Waves (a
  "~" mark on the open sea) were tried and dropped.
- **Trap: the palette goes into the shader with no sRGB conversion** (`setStyle(hex, LinearSRGBColorSpace)`). The
  shaders write a colour as it is, and a converted colour came out dark.
- **Trap: the size of a pixel on the ground is taken before the shader's first `discard`**, since a derivative after a
  discarded pixel is undefined.

### `npm run terrain`

`scripts/generateTerrain.ts` reads the board and `scripts/map/earth.jpg`, the photo the game showed before. The photo
is read there and never served.

1. **Each tile's kind is the one whose photo colour is nearest** its own (in Lab, a colour space where distance matches
   what the eye sees). The eight colours are the centres a k-means clustering found over `earth-1`'s tiles. **They are
   pinned**: a new k-means run numbers its kinds in another order, and the palette, in that order, would paint the snow
   green.
2. **A yellow white is sand, not snow.**
3. **A tile where `earth-1` had sea reads the photo's blue**, which is no land (the photo's coast was cut to `earth-1`'s
   cells). On another board such a tile takes the kind most of its neighbours have, wave by wave from the coast in.
4. **Three passes of a majority vote** over the neighbours turn speckle into patches.
5. **The sea's bands** come from a walk out from the land.

Run again, it writes the same file byte for byte. Run it after `npm run map:generate`, which changes the tiles (see the
checklist in [`/map/README.md`](../../../map/README.md)).

## The light

**One pass lights the globe, for every player** (`atmosphere.ts`, a triangle over the whole frame). It is the
season-end clips' light, which looked much better than the game's. Per pixel it finds where on the globe's disc the
pixel is and shades what is already drawn there: a light from the upper left, a hazy rim of the air's colour, and
outside the disc a halo over a navy sky.

- **A light in each shader was dropped.** Lighting the earth, the tiles and the halo each in their own shader, with HD
  graphics only, may have caused the white globe on some Intel GPUs (see [HD graphics and the pixel
  ratio](pixel-ratio.md)). One simple pass needs nothing it draws over to know about it.
- **It can darken but never brighten**: it blends as `src + dst · src.a`, and a blend factor stops at 1. **The middle of
  the disc is exactly 1**: what the camera looks straight at, and zoomed in the whole screen, so a player sees the
  flags as they are.
- **It is drawn after the ground and before the marks** (`renderOrder` 1.5). The tiles and the outline are lit; the
  glints, the bonus effects, the highlight and the bonus box keep their own colours.
- **Only the open sea shines**, with HD graphics: the earth's shader adds the glint. `light.glsl` holds the light's
  direction, which the pass and the glint share.
- **A battle turns the air to ember** (`paintHalo`; see [Battles](battle.md)).
- **Nothing in it moves on its own**, so it costs no frame: the light turns with the camera (see [Drawing only when
  something changed](render-on-demand.md)).
