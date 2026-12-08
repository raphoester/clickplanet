# The globe

`src/app/viewer/globe.ts` makes the globe: ClickPlanet's scene, earth, atmosphere and territory layer, under an
orthographic camera with orbit controls.

## Copied from `apps/frontend/src/app/viewer`

Unchanged: `earth.ts`, `terrain.ts`, `atmosphere.ts`, `sphere.ts`, `points.ts`, `latticeWorker.ts`, `tilePicker.ts`,
`boards.ts`, `atlasAsset.ts`, `viewport.ts`, the earth and air shaders, `flagFrame.glsl`, `light.glsl`, and the flag
atlas in `static/countries/`, `shieldMarks.ts` (the shield's canvas texture) and the ring shaders. From `src/domain`:
the lattice, the cells, the runs, the spans, `clickOrDrag.ts` and `holdToDrop.ts`, with their tests.

Trimmed: `scene.ts` (no graphics setting, no stars), `atlas.ts` (one fixed atlas, no flags made by players),
`capitals.ts` (no seats of small countries), `territoryLayer.ts` and the territory fragment shader. `aimRing.ts` is
the aim of ClickPlanet's `blasts.ts`, alone.

## Cut

Provinces, footprints, fortify, the shields of tiles that are not capitals, bonuses other than the bomb, effects (a
blast's fall, flash, debris and shock: its tiles go neutral as the stream tells it), the crown, the province lines, the border lines, the zoom levels, the
graphics settings, the frame loop and the bridge arcs.

## How a tile is drawn

The territory shader finds each pixel's lattice cell, as in ClickPlanet. A neutral tile is land, coloured by its
terrain. An owned tile shows its nation's flag, painted from the nation's capital: the flag is centred on the capital,
and grows with the nation's tile count. A capital has a dark ring and a gold pip.

`TerritoryLayer.paintAll` takes the owners, one byte per tile, 0 neutral, else the nation's index plus one.
`paint` changes one tile. `nations` takes the nations in index order, at most 16.

A capital with shields wears ClickPlanet's shield mark with its count, drawn by the territory shader on the capital's
cell (ClickPlanet draws it in its display layer). `shields` takes each nation's capital's count, by index
(`shieldsOf`).

## The bomb's aim

`arm(radius)` arms the globe with the blast's radius in arc (`bomb_radius` on the state); `arm(undefined)` puts it
away. Armed, the canvas has `globe-armed` (a crosshair), a click takes no tile, and the aim ring follows the tile under
the pointer. A hold of 0.7 s on a tile, moving less than 6 px, fills the ring and drops the bomb there
(`onBombDropped`), as on ClickPlanet.

## The camera

A press that moves less than 6 px (mouse) or 12 px (touch) is a click; `TilePicker` gives its tile. `lookAt` turns the
camera to a tile: on the home screen to the chosen flag's capital, in a match to yours.
