# The GPU layer

**The globe's generic parts are the shared package `packages/globe`; the game's own parts stay in
`src/app/viewer/`** (`globe.ts`, `useGlobe.ts`, the boards, the game's DOM effects). See [Shared
packages](../../../docs/packages.md). The globe is plain Three.js driven by code, not React Three Fiber. Its other
decisions have their own docs, indexed in [`CLAUDE.md`](../CLAUDE.md#the-globe-srcappviewer).

## React and the globe

- **`useGlobe`'s main effect must not depend on anything that changes per render**: a change of any of its inputs
  rebuilds the globe. What changes while playing (the selected country, the player's hue, the map view, the missions)
  is pushed into the running globe through effects and setters of its own. A callback it takes keeps its identity: the
  sound's `play` never changes, and reads the settings when it plays.
- **`useGlobe` returns only what `PlayScreen` hands back to the globe or lays the screen out with.** The globe's
  notices go to their stores (see [Stores](stores.md)).
- **React hears about the board by sampling, not following** (see [The board renders samples](counts.md#the-board-renders-samples)).

## Traps

- **Never size the renderer from `window.innerWidth`** (use `layoutViewport()`). On iOS Safari it follows the visual
  viewport: a pinch fires a `resize` with the zoomed-in width, the canvas shrinks, and nothing widens it again. The globe
  was left with a black band beside it for the rest of the session.
- **`capture()` works only inside the render loop**, in the same tick as the render: without `preserveDrawingBuffer`
  the frame is gone after (see [Sharing the globe](sharing.md)).
- **The stars are a pass of their own.** Their camera borrows only the main camera's orientation, so the sky turns with
  the view and holds still through a zoom. In the main scene, the orthographic camera's box would clip them to a tube
  round the globe, and its zoom would fan them out. Their scene is not the one `disposeScene` walks, so `stop()` frees
  it by hand.
- **`#include ../light.glsl;` is vite-plugin-glsl's include, not three's.**

## The effects

- **The camera is orthographic** (no perspective: far things are not smaller), so `zoom` is the share of the screen's
  height the globe fills: 1 at the opening view, 0.5 for the whole sphere with sky around it. The deepest zoom reads the
  board (`maxZoomOf`).
- **An enclosure's and a spread's curves are TypeScript written into attributes each frame, not GLSL.** A shape is a few
  dozen points, and it lets `enclosureEffect.test.ts` pin the timing. Country Clicker plays them too.
- **A mark has a least size in pixels**, so a shape closed while zoomed out is still seen.
- **A mark is pulled toward the camera by its own size** (`unitsPerPixel`). A sprite has one depth, so off the middle of
  the globe the curve of the ground hid half of it. The camera is orthographic, so the pull moves only the depth, never
  the place on screen.
- **An effect that arrives while the tab is hidden is not played**: it would all start at once on return.
- **A spread's rings blend normally, not additively** (adding light): additive rings vanished on the white of a flag. A
  busy planet spreads a lot, so at most `MAX_PLAYING` play at once.

## The click glints

**Every other player's click glints on its tile.** The server sets `clicked` only on the tile a click named, never on a
spread's neighbours, an enclosure's inside or a moderator's write. The page's own clicks echoed back are skipped.

- **A glint is one soft glow, no ring, mostly gone in 0.35 s.** It is the most frequent thing on the map. A flash with a
  ring was too much at that rate; a puff held for half a second got in the way of play zoomed in; a faint ring at 20 px
  could not be seen, and a strong one looked like a bonus.
- **It is never under `MIN_GLINT_PX`**, so from orbit a click is a spark that keeps the planet alive; zoomed in it stays
  on its tile.
- **The player's own glints are in its colour's hue; everyone else's are sky blue**: a `TileUpdate` does not say who
  clicked. Not white, which vanished on the white of a flag.
- **A click out of view is not played**: on the far side or off screen it would cost frames and show nothing.
