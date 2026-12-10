# Provinces: fortify on smaller ground

**Fortify plays on provinces, not landmasses.** On `earth-2` a landmass is too big to fortify: the lower 48 states are
about 54,000 tiles and Russia's landmass 112,274, with the same click economy as before. On `earth-1` the small
landmasses were all that was fortified: 46% of fortifies were one-tile islands.

## Words

- **Province**: the ground fortify plays on. One Natural Earth admin-1 unit (a US state, a German Land, a French
  département), or several joined, inside one landmass.
- **Landmass**: unchanged, and still used by the bomb and rally lines in the chat, the clips' `landmasses_flipped`, the
  country sizes, and the map seen from orbit (see [The zoomed-out
  view](../apps/frontend/docs/zoomed-out-view.md#the-provinces-come-in-with-the-zoom)).
- Not "region": the page says it for a part of the world ("Europe"). Not "territory": the page says it for a landmass
  seen from orbit, the backend for a flag's holdings.

## How a board's provinces are cut

`npm run provinces -- <board>` (`scripts/map/provinces.mjs`), from Natural Earth's `ne_10m_admin_1_states_provinces` at
the tag the generator pins.

1. **A tile takes the unit under its centre, only if the unit is in the tile's own country**, by the game's own country
   rule (Somaliland is Somalia's). Where two units overlap, the tile's own country's is taken.
2. **A tile never changes country.** A tile under another country's unit, or under none, takes the unit of the nearest
   tile of its own landmass that has one. The two Natural Earth maps are drawn at different detail and do not agree on
   disputed lines, coasts and islands.
3. **A landmass where no tile has a unit is one province** (one- and two-tile islands, the seats).
4. **A piece is the tiles of one unit that touch, inside one landmass**, so a province never crosses a sea or a country
   border: Alaska and Hawaii stay apart from the lower 48.
5. **A piece under N tiles joins a touching piece of its landmass**, the smallest first. It prefers a piece in the same
   Natural Earth `region`, then one still under N, then the longest shared edge. **It never crosses a UK nation**
   (England, Scotland, Wales, Northern Ireland), so a whole nation stays a province even under N.
6. **No upper limit**: Sakha is 20,499 tiles on `earth-2`.

**N is a number per board, not a formula** (`provinceFloor` in `BOARD_DEFINITIONS`, `scripts/map/board.mjs`): 200 on
`earth-2` (2,097 provinces; Germany in 10), 20 on `siege-1` (782; France in 3). A rule by area would copy `earth-2`'s cut
onto `siege-1`, and the owner wants `siege-1` to group more. `earth-1` has none: it only draws history, and its
fortifies keep their landmass.

**Changing N is a regeneration and a deploy.** No tile changes id. The locks are dropped and settled again, as at the
first switch.

- **`npm run map:provinces -- <board> <N,N,...>`** draws a board's provinces at each N as PNGs of the world, Europe and
  the USA, to compare. It writes nothing to the board.
- **`npm run map:audit -- <board>`** fails on a tile in no province, a province off its tile's landmass, a province
  under N that is not a whole landmass or a whole UK nation, and a file that differs from a fresh cut.

## Names

The English names are in `static/boards/<board>/provinceNames-<hash>.json`, keyed by the provinces file.

- **One unit: its English name**, without the kind of division ("Hokkaidō", not "Hokkaidō Prefecture"). A unit whose
  English name another unit of its country has too takes its local name: Natural Earth gives Madagascar's 22 regions the
  names of its 6 old provinces.
- **All the units of one Natural Earth region, in this province alone: the region's name** ("Hauts-de-France"). Else
  the name of its largest unit.
- **A whole landmass: the landmass's name**, numbered as landmasses are ("Texas 2") when another province of its country
  has the name. **A country's whole main landmass has no name of its own**: it reads as its country ("France fortified
  Belgium").
- **Overrides** in `scripts/map/provinceNames/<board>.json`, where a better name exists ("Northern Italy", "Paris
  Basin") or Natural Earth's is wrong. Claude wrote them for the owner's review. An override names a province by the
  exact set of its units, each with its Natural Earth name so the list reads, and a point (`at`) when two provinces
  have the same units:

  ```json
  {"name": "Berlin-Brandenburg", "units": {"DEU-1572": "Brandenburg", "DEU-1599": "Berlin"}}
  ```

  **The generator fails** on an override that matches no province, a unit whose name is not the one written, two
  overrides of one province, an override of two provinces with no point, two provinces of one country named alike, and
  a province with no name. So a change of N checks the names again.
- **Translations** (`src/i18n/provinces/<board>/<tag>.json`, by the [translate
  skill](../apps/frontend/docs/i18n.md#translating)): a name another board already translates; else Natural Earth's own
  `name_xx`, when every place of that English name agrees on it and it is no longer than the English; else Haiku.

## The provinces file

`provinces-<hash>.bin` is a file of the board (format in [`map/README.md`](../map/README.md#format)).

- **Adding it renamed the manifest only.** The board keeps its name and positions hash, so it is not a new board: no
  era and no remap.
- **Every reader refuses a file cut on other borders**: its landmass ids must be the borders file's. The backend embeds
  it for fortify; the page reads it with the board's other files; the backoffice has none. On a board with no
  provinces file the page treats each landmass as a province.

## Fortify on provinces

- **Fortify, its lock and "never the same flag twice in a row" play on provinces.** A lock is kept per province, keyed
  by the provinces file (see the backend's [Fortify](../apps/backend/docs/charges.md#fortify)). A board with no provinces file
  (`earth-1`) fortifies nothing.
- **The switch dropped every landmass lock and settled every whole province to its holder with no shield.** No shield
  was taken away, and nobody got a free fortify.
- **An old ledger event keeps its `landmass`; a new one names its `province` and its provinces file.** Every reader takes
  both.
- **The wire changed hard** (`province_fortified` in place of `landmass_fortified`), so the backend and the page shipped
  together (see [A server restart reloads the page](reload-on-restart.md)).
- **The fortify missions still count tiles**, and the chat's news floor stays `fortifyNewsTiles`.
- **On the page, fortify reads provinces at every zoom, but the map is divided into provinces only past a zoom line**:
  see [The zoomed-out view](../apps/frontend/docs/zoomed-out-view.md#the-provinces-come-in-with-the-zoom), [The
  countries' outlines](../apps/frontend/docs/country-outlines.md) and [What a tile costs on the
  GPU](../apps/frontend/docs/tile-layout.md).
