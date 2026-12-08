# The globe

`src/app/viewer/globe.ts` makes the globe: ClickPlanet's scene, earth, atmosphere and territory layer, under an
orthographic camera with orbit controls.

## Copied from `apps/frontend/src/app/viewer`

Unchanged: `earth.ts`, `terrain.ts`, `atmosphere.ts`, `sphere.ts`, `points.ts`, `latticeWorker.ts`, `tilePicker.ts`,
`boards.ts`, `atlasAsset.ts`, `viewport.ts`, the earth and air shaders, `flagFrame.glsl`, `light.glsl`, and the flag
atlas in `static/countries/`. From `src/domain`: the lattice, the cells, the runs, the spans and `clickOrDrag.ts`,
with their tests.

Trimmed: `scene.ts` (no graphics setting, no stars), `atlas.ts` (one fixed atlas, no flags made by players),
`capitals.ts` (no seats of small countries), `territoryLayer.ts` and the territory fragment shader.

## Cut

Provinces, footprints, fortify, shields, bonuses, effects, the province lines, the border lines, the zoom levels, the
graphics settings, the frame loop and the bridge arcs.

## How a tile is drawn

The territory shader finds each pixel's lattice cell, as in ClickPlanet. A neutral tile is land, coloured by its
terrain. An owned tile shows its nation's flag, painted from the nation's capital: the flag is centred on the capital,
and grows with the nation's tile count. A capital has a dark ring and a gold pip.

Your capital wears a gold ring, outlined in ink, about two tiles around it: `TerritoryLayer.yours` (0 for none). The
page sets it from the room on, and drops it on the result.

`TerritoryLayer.paintAll` takes the owners, one byte per tile, 0 neutral, else the nation's index plus one.
`paint` changes one tile. `nations` takes the nations in index order, at most 16.

## The camera

A press that moves less than 6 px (mouse) or 12 px (touch) is a click; `TilePicker` gives its tile. `lookAt` turns the
camera to a tile: on the home screen to the chosen flag's capital, in a match to yours.
