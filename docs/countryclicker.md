# Country Clicker's shared sources

Country Clicker is a second game in this repo: short matches between four nations on a small globe, guests only. It
shares nothing with ClickPlanet at run time: its own apps, its own database, its own contract. Like ClickPlanet, its
sources live at the root and each app holds a committed copy.

- `countryclicker/proto/` is its contract, one package per bounded context: `guests.v1` (a guest and its token),
  `matches.v1` (play, click, the match's stream), `funnel.v1` (the page's arrivals and heartbeats). It is its own buf
  module, a copy of `proto/buf.yaml`. Regenerate after an edit: `make proto` in `apps/countryclicker-backend`,
  `npm run proto` in `apps/countryclicker-frontend`.
- `countryclicker/map/boards/` holds five boards, one a map size: `d150` (tiny, 51 columns, 7,519 tiles), `d120`
  (small, 64, 11,853), `d100` (medium), `d90` (big, 86, 21,439) and `d79` (huge, 97, 27,214), generated the same way.
  `d100`, Play's board, is 17,122 tiles of a 59,292-point lattice (`cols` 77, about 100 km
  apart), on `siege-1`'s warp and rotated corners, at a lower density. Its capitals (176) and bridges (159: 116
  stepping stones, 15 sea lanes, 28 second ways) are ClickPlanet's, snapped to this lattice; every one of `earth-1`'s
  lanes is laid. The owner picked the density from a bench of screenshots on 2026-12-08: on `small` (190 km, 4,641
  tiles, slice 1 to 7) Europe did not read.

The board is made by a copy of ClickPlanet's generator, in `apps/countryclicker-frontend`: `npm run map:generate`, then
`npm run bridges` and `npm run terrain` (they read `earth-1` from ClickPlanet's `map/boards/`), then `npm run map` copies
the board into the frontend's `static/boards/`. `make map` in the backend copies it into `generated/map/boards/`, and
`make check-map` fails when the copy differs. The files are content-addressed as ClickPlanet's are: see
[Map geometry](map-geometry.md).

A country that the 100 km lattice misses has no ground and no capital on `d100`, so it cannot be a flag in play: 59 of
the atlas's 235 flags, the small islands and microstates (Andorra, Malta, Singapore, Mauritius…), and Timor-Leste, whose
points fall in Indonesia or the sea. Guam, French Polynesia and the French Southern Lands, which `small` had by chance,
have none.

The page's border lines are not in `countryclicker/map`: the backend has no use for them. `npm run borderLines` writes
them into the page's copy (see the page's [globe](../apps/countryclicker-frontend/docs/globe.md)).
