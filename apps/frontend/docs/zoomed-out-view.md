# The zoomed-out view

Zoomed out, a tile is about one pixel. Drawn from its 100 px flag in the shared atlas (one big picture that holds every
flag), the GPU reads a mip level (a smaller copy of the picture, made by averaging its pixels) and every country comes
out the same brown. Without mip levels it sparkles. So from far away the globe paints each flag over a whole piece of
ground instead.

## Ground: landmasses and provinces

- **A landmass is a country's tiles that touch on the lattice, computed offline** in the board's borders file (see
  [`/map/README.md`](../../../map/README.md)); nothing recomputes it at runtime.
- **A flag is painted per landmass, not per country.** One frame over mainland France, Corsica, Guiana and Réunion
  would stretch the tricolour across half the planet.
- **Zoomed in past the provinces' line, each flag is framed by its province** (the US flag repeats over each state).
  The provinces come from the board's provinces file (see [Provinces](../../../docs/provinces.md)). A board without
  provinces (`earth-1`) uses the landmasses at every zoom. The video, the archive and the clips keep the landmasses at
  every zoom.

## The provinces come in with the zoom

**The zoom alone picks landmasses or provinces; there is no setting** (`divisionsAt` in `pointSize.ts`). A setting
"Countries or Provinces" shipped first and was dropped the next day. From orbit, provinces were 2,000 flags of a few
pixels each: noise. Zoomed in, countries stretched one band of a big flag (China, the USA, Brazil) over the whole
screen. Each choice was right at one end only.

- **The provinces wait for two ground lengths, on every board** (`provincesZoomOf`): a CSS pixel spans 7 km or less
  (`PROVINCES_KM`), so each province is big enough to read; and the screen's shorter side shows 2,700 km or less
  (`PROVINCES_VIEW_KM`), so there are few enough at once. A pixel rule alone brought the provinces in far too soon on
  a laptop, which reaches 7 km a pixel while the screen is still 10,000 km across. The numbers come from shots of the
  live map at many zooms on a phone and a laptop.
- **Never with the whole globe in view** (`PROVINCES_LEAST_ZOOM`).
- **A zoom held on the line does not flicker**: the provinces come 5% past the line and go 5% short of it.
- **The two framings fade into each other over a quarter of a second, in time, not over a band of zooms**
  (`DIVISIONS_FADE_SECONDS`). A pinch that stops just past the line then rests on one framing, never on a double image.
  A one-frame switch turned one US flag into 50 at once. With reduced motion the switch is instant. The province lines
  from orbit fade with it.
- **The flags are ranked again only once the camera rests**, never for a camera in motion (see the slots below).

## Who is painted where

- **Three modes, under "Country flags"** (`MapView`): Split (the default) paints each tile's ground in its own holder's
  flag; Big paints the whole ground in its leader's flag at its share; Off paints nothing. A change goes through a
  uniform (a value the program on the GPU reads each frame), so it never rebuilds the globe.
- **Split is the default** because the season-end clips paint the map this way and looked much better than Big, where
  a contested landmass is one faded flag.
- **Off exists because players draw pictures with the tiles**, and a painted flag hides them. Off draws each tile as its
  own flag at every zoom: from orbit that is the brown mud, the price of seeing every tile.
- **The leader of a ground gets the frame fitted to the ground**, from the server's holdings (see [The counts are the
  server's](counts.md)). A ground smaller than `leastPaintedTiles` has no fitted frame.
- **Any other flag is framed by its own footprint**: the tiles it holds on that ground. A few French tiles in Canada
  show a whole tricolour, not the white band of a tricolour as wide as Canada. `Footprints` keeps, per (ground, flag),
  the tile count and the sums of positions and their products, so a tile that changes hands updates two footprints in
  constant time and nothing is counted again. The frame is the mean direction and √3 standard deviations each way (the
  half width of an even spread). Each framing holds at most 32,767 footprints; past that a flag falls back to the
  ground's frame.

## The territory layer paints the flags, not the tiles

**`territoryLayer.ts` is a sphere drawn after the earth and before the tiles.** For each pixel, its fragment shader
(the GPU program that colours one pixel) finds the ground under it, then the lattice cell that holds that ground
(`cellOf`, the same rule the pick uses: see [Tile positions](tile-positions.md)), then that tile's flag. So a pixel
wears exactly its own tile's flag, and a drawing keeps the shape of its cells.

- **Why not the tiles.** The tiles once drew it: each disc was widened to 1.31 of the spacing to cover the ground. Where
  two discs of different holders overlapped, the depth test (the GPU's rule that the nearer of two shapes wins) picked
  one, and which one changed as the globe turned: the edges of a drawing flickered. The discs are now never widened.
- **It also draws a tile's bomb and fortify effects** (`tileEffects.glsl`, shared with the tiles). Drawn only on the
  discs, the gaps between them showed as dots.
- **It paints the terrain at every zoom** (see [The terrain](terrain.md)), so it is one pass over the globe's pixels at
  every zoom. While it is solid, the tiles under it are not drawn (see [The tiles out of sight are not
  drawn](far-side.md)).
- **A flag is sampled at the pixel's own ground.** The atlas is read with `textureGrad`, its blur size taken from how
  fast the ground moves from pixel to pixel. Taken from the flag's coordinates instead, the size jumps at every edge
  between two flags and blurs it. With no size given, the driver reads the sharpest copy and a flag aliases.
- **Past its edge, a flag repeats its edge's own pixels.** The read is held inside the flag by the filter's whole reach
  (half a texel and 1.5 times the blur size; a texel is one pixel of a texture). It was held 0.2% inside, a fifth of a
  texel: the filter then read the next flag in the atlas, and Saudi Arabia, Greece and Turkey had a band of another
  colour round them. A footprint's frame often stops short of its tiles, so this ground is common.
- **A painted flag has no frame line of its own.** A dark line round each flag's rectangle was dropped: it ran over the
  country outline and across open ground where a rectangle stopped short. The country outline is the only line.
- **A flag's empty part is white** (`onWhite` in `flagFrame.glsl`): the tiles set their own alpha, so Nepal's corners
  showed whatever colour the file hides under alpha 0.

## Optional colour cache during touch gestures

With `VITE_GESTURE_TEXTURE=on`, ClickPlanet can reuse the territory colours during the
[temporary touch cap](pixel-ratio.md#touch-gestures). `GestureSurface` paints the full lattice onto a
2,048 × 1,024 RGBA8 target and projects it back onto the sphere while only the camera moves. Picking and
ownership always use the live board. Borders, the sea and markers stay in their own passes.

Only the fully painted view up to 800 drawing-buffer pixels per radian qualifies. A changed frame, including
a live update or animated effect, draws the original material and invalidates the colours. A highlight, aiming
a bomb or the Void layer bypasses the cache. Leaving the gesture, hiding the globe, losing the context or
disposing the scene frees the 8 MiB target. The two programs are prepared with the other shaders to avoid
compilation on the first drag.

This experiment is off by default. It can save GPU time in orbit, but needs extra memory and softens fine
edges. Compare the gesture on a physical phone with the option both on and off before enabling it broadly.

## The handover to the tiles

- **One schedule owns the whole handover** (`coarseHandover` in `pointSize.ts`): the painted flags fade out, the tiles
  fade in, the outline moves from over the tiles to under them. The flags stay solid through the first half, so the
  tiles come in over a whole map. Faded both at once, the ground showed between the discs and the map looked washed out.
- **Big's opacity is the leader's share, and the curve is not a free knob.** Zoomed in, the tiles already show
  `share × 0.7` of ink. Bend the curve and a country gets brighter as you zoom into it (5 times for Sudan with the share
  cubed). `borderField.test.ts` pins it.
- **The handover is worked out in CSS pixels** (see [HD graphics and the pixel ratio](pixel-ratio.md)), or a sharper
  screen would hand over at half the zoom.

## Sharp flags: the slots

**The flags on screen are drawn from their SVGs into one texture of cells, not read from the 100 px atlas.** Zoomed out
on a retina screen, Algeria, Libya and Sudan stretch their sprite 6 to 7 times, and a crescent or a coat of arms is
mud. A sold flag uses its own picture, up to 768 × 512.

- **The texture is sized from the drawing buffer** (`slotBudgetOf`): one 2048 × 1024 block per 2 million pixels, 2 to 4
  blocks. A phone has 2, not the 1 its pixels ask for: it shows as many flags as a laptop, and half of them stayed on
  the atlas. No side passes 4,096, the `MAX_TEXTURE_SIZE` (the largest texture a GPU accepts) of some players.
- **Cells halve from a block, each on a multiple of its own size** (`CellPacking`). So a mip level never mixes two
  cells. Each flag's last row and column repeat out to the cell's edge, so a coarse mip level finds the flag's own
  colours at its edge.
- **A flag pays by its land, its frame and its detail** (`worthOf`: √(land × frame) × `detail`^(2/3), the frame being the
  whole flag's pixels). A flag that fills its frame counts as its land. Trap: ranked on land alone, two small patches of
  one flag at the two ends of Russia, framed as one flag 1,650 px wide, got no cell and showed 100 px stretched 16 times.
  `detail` is how much a flag loses drawn from its sprite, measured by `npm run flagFit`: Germany 0.23, the United
  States 4.34. The power is no knob: the cells that leave the least blur over all the land are as wide as the detail to the third power. When every
  pixel of land paid the same, plain flags took the texels and Saudi Arabia's script and sword were a blur. Never
  rank on width alone: Chile's thin strip and Brazil took the whole texture.
- **A flag that leads no ground counts its own tiles on screen** (`footprintLandOf`), not its share of the ground's land on
  screen: with most of Russia off screen, a patch in full view counted for a third of itself.
- **Who gets a cell is ranked as if no flag held one**, then a held cell changes as little as it can
  (`EVICTION_MARGIN`). When a flag kept a larger cell whatever the room, the last view's cells filled the texture and a
  flag in the middle of the screen stayed on the atlas.
- **Rejected:** a floor of one small cell for every flag (the share per flag fell, and Saudi Arabia blurred again); one
  slot for the biggest flag in view (a sharp Brazil beside a blurred Brazil on Peru looked worse than neither); slots
  only for the flags that lead a ground (the same defect on a contested landmass).
- **A slotted flag reads its slot wherever it is painted**, leader or not, so one flag looks the same everywhere.
- **Ranking runs only when the camera settles** (`Settling`, sampled every 250 ms, and every quarter radian of a slow
  turn): never per frame, never for a fast camera, and not where no flag is painted.
- **One flag a frame, rastered off the frame.** An SVG is fetched once a session, drawn into a canvas in an idle moment
  and turned into an `ImageBitmap`, which finishes the drawing off the main thread. Sending the canvas itself drew it
  inside the frame: up to 100 ms. A flag whose SVG fails stays on the atlas for the session.

## `npm run flagFit`

**A leader's flag is fitted to its ground.** A flag of bands may be stretched to the country's shape and still read. A
flag with a device is cropped, anchored on the part that names it. The result is `static/countries/flagFit.json`, with
each flag's `detail`. A sold flag's picture carries its own `stretch` and `focus`, measured by the server the same way,
and no `detail` (it counts as 1).
