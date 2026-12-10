# Boards on the page

**A tile id is a place on its board alone** (see the root's [Boards](../../../docs/boards.md)). Every answer that names
tiles names their board, and the page places them on that board, never on one it assumed.

## Every board, by name

- **`npm run map` bundles every board in `/map/boards`**: its manifest, its runs and its capitals, in `src/gen/map/`.
  The capitals are bundled as text (`?raw`): a `?url` of a file that small becomes a `data:` address, which the CSP's
  `connect-src` refuses.
- **`boardOf(name)` refuses a board the page does not carry, and an answer that names none.** The page shows the
  refusal where the tiles would be drawn, and the rest of what it read.
- **A board's positions are rebuilt once, the first time an answer names it** (`loadPlaces`), and kept for the page
  load. A failed read is forgotten, so Try again reads it again.
- **`lattice.ts` is the backoffice's own copy of the game page's lattice**, to the bit, in the same order of operations
  (see [Tile positions](../../frontend/docs/tile-positions.md)). A rebuild whose hash differs from the manifest's is
  logged and kept.

| page | the board it places tiles on |
| --- | --- |
| Home, the heatmap | `GetLedgerResponse.board`, the board the world plays |
| Graffiti | each `Graffiti.board`, each board read once |
| Flag submissions | `GetTerritoriesResponse.board`; a submission's capital is in degrees, on no board |
| Download a replay | none (below) |
| Game rules | none: it lists the boards' names for `arena.board` |

No page of the backoffice reads `GetMapHistory` or the season replay.

## Download a replay

**The page draws nothing of a replay, and the file keeps its eras** (`GetReplayResponse.eras`): the board the world
played at the span's start, then each board it switched to, with when. An event's tile ids are on the board of the era
in force at its time, so whatever plays the file (the frontend's `npm run clip`) can place each event on its board. The
file is made in memory (a `blob:` link), which the CSP allows.

## Sizes read the board

**A number tuned on `earth-1` reads the board's spacing** (`scaleOf` in `scale.ts`, the rule the backend and the game
page apply too): a count of tiles scales with the board's density, a length with its spacing, a zoom inversely. On
`earth-1` every number comes out as it was, to the bit (`scale.test.ts`).

- **Scaled**: the heatmap's tile width, how far a drawing's first tile looks for its neighbour, the step of a tile with
  no neighbour.
- **Left as they are, since they are not the ground's**: the heatmap's readout in degrees, its glow, a drawing's margin
  (counted in its own tiles), and the Game rules' counts, which the server reads.

## Tests on a second board

**`src/testdata/boards/fixture-1/` is the tests' second board**, a coarse earth written by the game page's `npm run
map:fixture`. **It is never bundled**: only `testBoards.ts` reads it, from the file system. The tests rebuild it to its
hash, scale its numbers, and play a Home and a replay across a switch from `earth-1` to it.
