# The globe

`src/app/viewer/globe.ts` makes the globe: ClickPlanet's scene, earth, atmosphere, territory layer and border lines,
under an orthographic camera with orbit controls.

## Copied from `apps/frontend/src/app/viewer`

Unchanged: `earth.ts`, `terrain.ts`, `atmosphere.ts`, `sphere.ts`, `points.ts`, `latticeWorker.ts`, `tilePicker.ts`,
`boards.ts`, `atlasAsset.ts`, `viewport.ts`, the earth and air shaders, `flagFrame.glsl`, `light.glsl`, and the flag
atlas in `static/countries/`, `shieldMarks.ts` (the shield's canvas texture) and the ring shaders. From `src/domain`:
the lattice, the cells, the runs, the spans, `clickOrDrag.ts` and `holdToDrop.ts`, with their tests.

Trimmed: `scene.ts` (no graphics setting, no stars), `atlas.ts` (one fixed atlas, no flags made by players),
`capitals.ts` (no seats of small countries), `territoryLayer.ts` and the territory fragment shader. `aimRing.ts` is
the aim of ClickPlanet's `blasts.ts`, alone.

## Cut

Provinces, footprints, fortify, the shields of tiles that are not capitals, the bonuses' effects (a blast's fall,
flash, debris and shock, a spread's or a virus's animation: the tiles change as the stream tells it), the crown, the province lines, the
zoom levels, the graphics settings, the frame loop and the bridge arcs. Of the border lines, everything but one pass
(below).

## How a tile is drawn

The territory shader finds each pixel's lattice cell, as in ClickPlanet. A neutral tile is land, coloured by its
terrain. An owned tile shows its nation's flag, painted from the nation's capital: the flag is centred on the capital,
and grows with the nation's tile count. A capital has a dark ring and a gold pip.

Your capital wears a gold ring, outlined in ink, about two tiles around it: `TerritoryLayer.yours` (0 for none). The
page sets it from the room on, and drops it on the result.

`TerritoryLayer.paintAll` takes the owners, one byte per tile, 0 neutral, else the nation's index plus one.
`paint` changes one tile. `nations` takes the nations in index order, at most 16.

A capital with shields wears ClickPlanet's shield mark with its count, drawn by the territory shader on the capital's
cell (ClickPlanet draws it in its display layer). `shields` takes each nation's capital's count, by index
(`shieldsOf`).

## The bomb's aim

`arm(aim)` arms the globe with the blast's radius in arc (`bomb_radius` on the state), the bomb's range in steps
(`loot.bomb_range`), your nation and the owners; `arm(undefined)` puts it away. Armed, the canvas has `globe-armed` (a
crosshair), a click takes no tile, and the aim ring follows the tile under the pointer: gold when the tile is within
range of your land, red (ClickPlanet's target red) when not, as the server counts it. A hold of 0.7 s on a tile, moving
less than 6 px, fills the ring and drops the bomb there (`onBombDropped`), as on ClickPlanet; the release after it is
no click. As on ClickPlanet, a tap drops nothing, only a trusted primary press starts the hold, and a `pointercancel`
(iOS taking the finger) ends it like a release.

The range walks the page's tile graph (`src/domain/tileGraph.ts`): the lattice's neighbours of each tile's points,
joined into tiles, plus the board's bridges, the same touches as the backend's `ground.Touching` (96,452 on `d100`,
checked by its test). The lattice worker sends each tile's points for it.

## Boxes and infected tiles

`marks(boxes, infected)` draws the boxes on the map (`tileBoxes.ts`) and the infected tiles (a purple dot, 1.3 tiles
wide, a `THREE.Points` over a canvas texture, `tileMarks.ts`).

**A box is ClickPlanet's bonus box** (`apps/frontend/src/app/viewer/bonusBox.ts`), set on its tile: the cube with its
six faces (blue, green, two gold, two red, each with ClickPlanet's question mark and rivets, drawn on a 128 px canvas),
the halo that cycles gold, red, blue and green (ClickPlanet's `shaders/atmosphere`, copied), the tumble, and the burst
when the box leaves the map (scale 2.2, faded in 0.45 s). ClickPlanet flies its box round the globe and addresses it to
one player; here a box lies on a tile and the nation that takes the tile opens it, so the orbit, the flight's fade and
the offer are left out. `questionMark.ts` is ClickPlanet's, without the SVG the pointer drew.

- **Its size** (`boxTiles`): 0.7 of a tile, so it fits its tile; never under 14 CSS px, so it stays seen and tapped
  zoomed out; never over 44 px, as ClickPlanet caps its box on screen. A box on a phone at the match's zoom is 14 to
  17 px, by the map size; until 2026-12-08 it was a flat 64 px picture 2.4 tiles wide, blurred and laid over the next tiles.
- **Drawn over the ground with no depth test**, the halo first and the cube over it, centred on its tile, and hidden
  behind the globe by `isBehindGlobe` (ClickPlanet's): a cube on the surface would sink half into the ground.
- **A tap on a box takes its tile** (`tileAt`): a press within the box (half its diagonal) or, by a finger, within
  22 px of it (a 44 px target) clicks the box's tile, the nearest box first; else the tile under the press. The server
  opens the box with the take, or with no take on your own land
  ([matches](../../countryclicker-backend/docs/matches.md#loot)). A box never lies on or next to a capital, so it never
  hides a capital's shields.

## The border lines

A dark line runs on the cell edges between two countries' ground and between land and sea, over the terrain and the
flags: ClickPlanet's [countries' outlines](../../frontend/docs/country-outlines.md), copied and cut to its over pass.

- **Copied**: the tracer (`scripts/generateBorderLines.mjs`, without the province lines), the file
  (`src/domain/borderLinesFile.ts`, version 3, with its test), `outlineSegments`, and the over pass's shaders
  (`shaders/borderLine`): each cell edge a quad laid out in screen pixels, black at 70% ink, so it darkens the flag
  under it, and dropped past the limb. The line is the boundary of the tiles, not Natural Earth's border: it runs
  between two cells, never across one.
- **Its width follows the zoom** (`widthOf` in `borderLines.ts`): a tenth of a tile's width on screen, at least
  `WIDTH` (1.3 CSS px, ClickPlanet's) and at most `MOST_WIDTH` (3.5 px). At the landing view a tile is about 10 px wide
  and the line 1.3 px; pushed in, it grows so a border stands out from the ground's darker cell edges.
- **Left out**: the under pass (there are no discs here: the territory layer fills every cell), the coarse sets drawn
  from orbit (at 100 km a cell edge is 3 px or more at the smallest zoom, so no corner needs dropping), the cull by
  chunks (10,622 pieces, one draw; the vertex shader drops the far side), the worker (the file is 67 KB and decodes in
  a few ms), the highlight, the mission outline, the province lines and the handover with the tiles.
- **On `d100`**: 10,622 pieces, 3,802 between two countries and 6,820 on a coast, in 683 runs.

## The camera

A press that moves less than 6 px (mouse) or 12 px (touch) is a click; `TilePicker` gives its tile. `lookAt` turns the
camera to a tile: on the home screen to the chosen flag's capital, in a match to yours.
