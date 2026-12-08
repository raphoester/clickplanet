# CLAUDE.md

The generic parts of the globe: the tiles, the painted flags, the borders and province lines, the bridges, the hover,
the click glints, the zoom limits, the scene and the board's geometry. Plain Three.js, no React, no game state. This
file is only an index (see the root [Docs rule](../../CLAUDE.md#docs-rule)).

- [Shared packages](../../docs/packages.md) — what is in this package and what stays in the app, how an app links it,
  and the checks to run after a change: every app that uses it.
- [The GPU layer](../../apps/frontend/docs/viewer.md) — each file, as ClickPlanet's `globe.ts` puts them together; the
  rest of ClickPlanet's globe docs are indexed in [`apps/frontend/CLAUDE.md`](../../apps/frontend/CLAUDE.md#the-globe-srcappviewer).
