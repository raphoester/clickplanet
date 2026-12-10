# The countries' outlines

`borderLines.ts` draws a dark line between one country's tiles and the next.

## Where the line runs

- **The line is the edge of each country's tiles, not the real border.** It runs along the cell edges (the honeycomb
  around the tiles) between two tiles of different countries, so Natural Earth's border moves by up to half a tile. A
  line on the real border would cut through tiles, and a cut tile reads as split while it belongs to one side. On the
  cell edges, the line runs in the gap between the discs and never crosses a tile.
- **The line is straight along the cell edges**, one piece per cell edge, turning 60° at each corner as the cells do. A
  smooth curve (a B-spline) was dropped: the tiles are drawn as straight hexagons, so a curve round them read worse,
  and on `earth-2` its pieces were most of the vertices a frame drew. Straight is a quarter of the pieces zoomed in.
- **A corner is where the ground's cells meet**: a lattice triangle's centroid on its face's flat grid, as the
  territory layer and the pick find cells (`cellOf`, see [The zoomed-out view](zoomed-out-view.md)). The true Voronoi
  corners (circumcentres) were used first: they are another tiling, and zoomed in the line ran beside the hexagons,
  cutting into a lake's cell. A cell edge on an edge of the icosahedron bends where it crosses into the next face's
  grid, so it is two pieces. `borderLinesFile.test.ts` checks every corner of every shipped board.
- **The coast is the tiles' edge and nothing else.** A one-tile lake gets its own ring; a one-tile bay is drawn as a
  bay. Smoothing the coast (a sea point joined to the land when four of its six neighbours agreed) ran the line up to
  two tiles out over water nobody can click.
- **A run ends at every junction** (three countries meet, or a land border meets the sea), so each run lies between one
  pair of landmasses. **Each run names its two landmasses** (the sea is 0), so one territory's outline can be lit alone
  and a mission's ground outlined. The generator refuses a run that changes landmass.

## How it is drawn

- **The width is set in screen pixels, not on the sphere**: each piece is a quad (a thin rectangle of two triangles)
  laid out in pixels. The camera covers a planet half a screen tall to a tile as big as a thumb, and only a fixed
  pixel width survives that range.
- **Two passes, one on each side of the tiles; the handover schedule picks** (see [The zoomed-out
  view](zoomed-out-view.md)). Zoomed in, the under pass sits just inside the tiles, so the discs hide it and it shows
  only in the gaps. **It is half the gap between two discs** (`underWidthOf`), at 0.15 grey: a thin grey line read as
  one more of the ground's own darker cell edges, a cream line looked like a lit territory or the reach's rings, and a
  black 1.3 px line looked like a bar drawn over the planet. Zoomed out, the painted flags cover the gap, so an over
  pass draws on top: thinner and 70% black, so a red flag gets a dark red edge as in the season-end clips. Neither pass
  writes depth, so a coast comes out a little darker during the handover.
- **The highlight and the mission outline are more passes over the same pieces.** The vertex shader (the GPU program
  that places each piece) drops every piece that does not border the lit territory or the mission's ground.
- **Only the pieces in sight are drawn** (see [The tiles out of sight are not drawn](far-side.md)).
- **The handover reads the board's tiles** (`createBorderLines(data, scale)`): it moves at the zoom where the board's
  own tiles take the frame (see [Sized by the board](board-scale.md)).

## From orbit: fewer pieces, the same ink

**From orbit, the over and highlight passes draw a coarse set of pieces.** At the landing view of `earth-2` a cell
edge is half a pixel, and the over pass drew 112k quads, about six over each pixel of the line. `coarseOutlinesOf`
makes five coarse sets (0.5 to 2 cell edges, √2 apart). Each drops inner corners that lie within its tolerance of the
straight piece that replaces them, but keeps every junction and run end, so no corner moves. Before each frame `cull`
picks the coarsest set whose tolerance is at most half a drawing-buffer pixel on screen. The camera is orthographic (no
perspective), so nothing on the globe shows longer than it is, and the bound holds up to the edge of the globe. Result:
23k pieces instead of 112k, the GPU time a fifth.

- **Five sets, not one**: the zoom changes how long a cell edge is on screen, and one set would be too coarse zoomed in.
- **A coarse piece inks as its cell edges did.** The many overlapping small quads stacked their 70% black to nearly
  solid; one long piece covers a pixel once and came out a third lighter. So each piece carries how many cell edges it
  stands for and their slant, and the `STACKED` shader inks `1 − (1 − a)^k`. `borderLines.test.ts` checks the ink is
  within 15%.
- **A piece never dips under the tiles**: a straight chord cuts under the sphere, so its middle is kept within a fifth
  of the over pass's lift (`MOST_DIP`).
- **A ring keeps its corner farthest from its start**, so a one-tile lake is never a point.
- **Built in a worker** (`borderLinesWorker.ts`), beside the lattice's worker; the page builds them itself if the worker
  fails. The main thread only makes the GPU buffers.

## Province lines

**Province lines are the cell edges between two provinces of one country** (see
[Provinces](../../../docs/provinces.md)). They are a second kind of line with their own pieces, coarse sets and passes.

- **From orbit they show only past the provinces' line** (see [The provinces come in with the
  zoom](zoomed-out-view.md#the-provinces-come-in-with-the-zoom)), light grey, their ink fading with the provinces'
  frames.
- **Zoomed in they darken as the tiles grow, and are dashed.** Light grey could not be seen on the green ground, where a
  province is the ground fortify plays on. Dark, they read as well as a country border; dashed, they are not taken for
  one. Each piece rounds the dash period to a whole number with a dash on each end, so every corner is inked.
- **A province is lit by its whole outline**: its province lines plus its stretch of the country lines. The province
  lines file names the provinces on either side of each piece of the country lines for this. That pass always draws the
  fine cell edges, since a coarse piece of coast can run past where a province ends; it costs only while a province is
  lit.
- **The province lines load once the globe is up**, not with the files it waits for: the landing view draws none.

## The files

`npm run borderLines -- <board>` writes `borderLines-<hash>.bin` and, for a board with provinces,
`provinceLines-<hash>.bin`, from the board's runs, borders and provinces alone (formats in
[`/map/README.md`](../../../map/README.md#format)). It walks the whole lattice, sea included, because a coast needs the
sea around it. **They stay out of `/map`**: the backend has no use for them. Where a tile is and who owns it are the
game's rules and are shared; how thick a line is drawn is this app's.

- **Each corner after a run's first is stored as its difference from the one before**, as small varints (numbers in
  as few bytes as they need). The old three plain int16s per corner packed poorly with brotli, and the file was most of
  what `earth-2`'s globe waited for: 767 KB packed before, 179 KB after.
- **The province lines file names the outline file and the provinces file it was traced with**, and the globe refuses
  another. Regenerate it whenever the runs, the borders or the provinces change.
