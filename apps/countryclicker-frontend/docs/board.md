# The board

**The page carries five boards, one for each map size a room's owner picks** ([flow](flow.md#another-map)): `d150`
(tiny), `d120`, `d100` (medium, Play's), `d90` and `d79` (huge). Each is ClickPlanet's warped and rotated lattice, in
canonical order, at its own density. `d79` is `siege-1`'s lattice, and with its seats and sea lanes every file but the
manifest is `siege-1`'s, byte for byte.

- **Play's density was picked from a bench of screenshots**: Europe did not read on the old `small` (190 km apart).
- **Every flag has a capital on every board**: the seats give one tile to each country a lattice misses (below).
  `boardsAsset.test.ts` fails on a flag with no capital.
- **The master copy is `countryclicker/map/boards/<board>/`**, the page's `static/boards/<board>/`, the backend's
  `generated/map/boards/`. The border lines are the page's own: the backend has no use for them.

## Regenerate it

For each board (`d150`, `d120`, `d100`, `d90`, `d79`):

```sh
npm run map:generate -- d100
npm run bridges -- d100
npm run terrain -- d100
npm run map
npm run borderLines -- d100
```

Then run `make map` in the backend. **A regeneration renumbers every tile, so the page and the backend must ship the
same board.** No match is kept across it, so no remap is written: the backend's migration that brings a new board
deletes the rooms kept on the old one ([matches](../../countryclicker-backend/docs/matches.md#a-new-board)).

A new board is a name in `BOARD_DEFINITIONS` (`scripts/map/board.mjs`), with its seats and its sea lanes, and a size in
the backend's `rules` package.

- **A sea lane whose two ends snap to one tile is left out of that board** (`NOT_ON` in `bridges.mjs`). Where the Rock
  is Gibraltar's one tile, Gibraltar's lane leaves from Málaga, as on `siege-1`.

## The seats

ClickPlanet's seats ([the map's geometry](../../../map/README.md)), in `scripts/map/seats.mjs`: each country no lattice
vertex falls on gets one, a neighbour's vertex on a continent, the sea's over its island otherwise. `d79` takes
`siege-1`'s seats; each coarser board also takes the ones it misses, and a seat at the capital of each country no
ClickPlanet board seats (Andorra, Cape Verde, Mauritius…). Where a seat's nearest vertex is a neighbour's ground, it
takes it. **A generation fails on a seat that lands on ground it does not name, or on two seats on one vertex.**
