# Country Clicker's shared sources

Country Clicker is a second game in this repo: short matches between four nations on a small globe, guests only. It
shares nothing with ClickPlanet at run time: its own apps, its own database, its own contract. Like ClickPlanet, its
sources live at the root and each app holds a committed copy.

- `countryclicker/proto/` is its contract, one package per bounded context: `guests.v1` (a guest and its token),
  `matches.v1` (play, click, the match's stream), `funnel.v1` (the page's arrivals and heartbeats). It is its own buf
  module, a copy of `proto/buf.yaml`. Regenerate after an edit: `make proto` in `apps/countryclicker-backend`,
  `npm run proto` in `apps/countryclicker-frontend`.
- `countryclicker/map/boards/small/` is the one board: 4,641 tiles of a 16,002-point lattice (about 190 km apart), on
  `siege-1`'s warp and rotated corners, at a lower density. Its capitals (162) and bridges (86) are ClickPlanet's,
  snapped to this lattice. The lanes whose ends fall on one tile, or on no ground (Hawaii), are left out
  (`NOT_ON_SMALL` in `apps/countryclicker-frontend/scripts/map/bridges.mjs`).

The board is made by a copy of ClickPlanet's generator, in `apps/countryclicker-frontend`: `npm run map:generate`, then
`npm run bridges` and `npm run terrain` (they read `earth-1` from ClickPlanet's `map/boards/`), then `npm run map` copies
the board into the frontend's `static/boards/`. `make map` in the backend copies it into `generated/map/boards/`, and
`make check-map` fails when the copy differs. The files are content-addressed as ClickPlanet's are: see
[Map geometry](map-geometry.md).

A country that the 190 km lattice misses has no ground and no capital on `small`, so it cannot be a flag in play.
