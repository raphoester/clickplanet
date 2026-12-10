# Sized by the board

**Every count of tiles, length and zoom the game was tuned on is `earth-1`'s, and reads the board it is drawn on**, by
the one rule of [Boards](../../../docs/boards.md#sizes-read-the-board): what pays keeps its tile count, and what
describes the map scales. The page's copy of the rule is `@clickplanet/globe/domain/boardScale.ts`, the same as the
backend's and the backoffice's, from the same reference spacing. On `earth-1` the ratio is exactly 1, so every value is
the old one to the bit.

- **A threshold is a function of a `BoardScale`, not module state.** The game page plays one board for its life (a
  change reloads it, see [The board the page draws](board-reload.md)), but the archive, the clips and the player's video
  draw several boards in one page. So each globe takes its own scale from the board it is built on.
- **A new count, length or zoom tuned by eye goes through `scaledCount`, `scaledLength` or `scaledZoom`**: the fortify
  news, the clips' thresholds, the heatmap's cell, the max zoom, a tile's disc and spacing on screen, the neighbours'
  reach, the blast and spread effects, the fake backend's lengths.
- **The server's radii need no scale**: a bomb's and a rally's radius come with the rules, as rings times the board's
  spacing. The territory layer's cells and the pick come from the lattice.

## What does not scale

- **What pays, or counts clicks**: a fortify target's 25 missing tiles, the front guide's 50 takes, the ghosts' raids of
  3 to 8 takes, the antibot's thresholds.
- **What is geographic**: the clips' 10° cells, their fronts and framing, the bridges' dots (about 38 km apart), the
  chunks the page culls by (0.1 rad), and the provinces' line (7 km of ground a CSS pixel): a province is about 500 km
  across on every board (see [The zoomed-out view](zoomed-out-view.md#the-provinces-come-in-with-the-zoom)).
- **What measures work**: the map's batches of 10,000 tiles, the ghosts' search of 4,000 tiles.
