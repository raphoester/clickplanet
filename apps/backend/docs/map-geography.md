# Map geography

Which tiles touch which, and where each tile is, on each board. The lattice and the files are in
[`/map/README.md`](../../../map/README.md) and [Boards](../../../docs/boards.md); the registry of boards is in
[Boards and eras](boards-and-eras.md).

- **The server owns the map's shape.** A bonus that depends on it ("a click spreads to the adjacent tiles") is decided by
  the server: a client that named the tiles it gets would be the whole of the cheat.
- **Planet and Void share the same immutable [`cpterrain.Ground`](../internal/shared/cpterrain/ground.go).**
  [The embedded loader](../internal/shared/cpterrain/embedded) loads each shipped board once per process.
  Planet's `embedded_board` registry selects the active board and resolves carries between eras.
  Mutable claims and temporary seats stay in Planet.
- **The split between the model and the adapter is "what survives a change of input format".**
  `cpterrain.Geography` takes positions and an edge list in any order, knows nothing of icosahedra, boards or files, and
  enforces what is true of any map: tiles in range, nothing touching itself, no degree above `MaxDegree`, and **no
  one-way edge** (a tile that spreads onto a neighbour that would not spread back). `cpterrain/embedded` reads the manifest
  and the runs, rebuilds the positions and takes the edges from the lattice. Ship an edge list one day, and the lattice
  walk goes while `cpterrain.Geography` does not change.
- **The checks and the tests split on the same line.** The domain is tested on a hand-built patch of honeycomb, fast and
  with no board. `cpterrain/embedded` is tested on the real boards, and pins their numbers.
- **The boards are `generated/map/boards`**, beside `generated/proto` and for the same reason: a committed copy of
  what the root owns, written by `make map`, never edited by hand. The package is `mapdata`, since `map` is a keyword.

## Adjacency comes from the lattice

- **A tile's six neighbours are the ±1 exchanges of its barycentric coordinates on a face**; walking all 20 faces and
  keeping each move between two tiles, by their canonical ids, gives the adjacency exactly. A point on a shared edge or
  a corner needs no special case: it is reached from each of its faces, and the union gives 6, or 5 at a corner.
- **There is no tolerance in it at all.** The canonical id makes "which tile is this lattice point" a lookup.
- **Do not replace it with a radius-based nearest-neighbour search.** It is the obvious approach and it fails quietly:
  on `earth-1` the spacing varies about 25% between a face's middle and its corners, so no one radius works anywhere. A
  tuned radius gave 2,137 tiles a degree of 7, 8 and even 10.

## Positions are the page's, to the bit

- **Only `+ − × ÷` and `math.Sqrt`, in the page's order of operations, and every product converted to `float64` on its
  own.** The Go spec lets the compiler fuse a multiply into an add, and arm64 does: fused, `earth-1` hashes to
  `5e72d311` instead of `3fb28bdf`. `GOARCH=arm64 go build -gcflags=-S` of the package must show no `FMADDD`, and the
  package run as an arm64 binary under `qemu-aarch64-static` rebuilds every board to its manifest's hash.
- **`earth-1` lerps across the face's un-normalised corners, then normalises**, as three did. Normalising the corners
  first moves every point.
- **`TestEveryPositionIsThePagesToTheBit`** pins it, and the boot refuses positions that do not hash to the manifest's.

## The off-by-one

**Wire tile id = rank among the board's tiles + 1.** Positions are 0-indexed; ids on the wire are 1-based, and
`clicks.Board`, the tile map's unused slot 0 and the page all agree on it. Getting it wrong shifts every neighbourhood by
one tile, symmetrically, with a degree histogram that still looks right. `TestTileIDsAreOneBasedOverTheRuns` catches
it.

## Checked at boot, not only in the tests

**Building a board's ground fails the boot** on a file with another tile count than the manifest, runs outside the
lattice, positions that do not hash to the manifest's, a degree above 6, a one-way edge, or a capital off its own
ground. A board an arena plays is built as the arena opens, and refused there the same way. The tests cannot see the
board a container was built with, and that is what drifts. A regeneration renumbers every tile, so a process that
quietly disagrees with the page about what tile 42 is has no repair after the fact. The check costs about 0.1 s for
`earth-1`, under a second for `earth-2`.

## The reads

- **`Neighbours(id)` returns a window into the map's own table: read it, never write it.** That keeps a click
  allocation-free. **It returns nothing for a single-tile island** (250 on `earth-1`, some of them seats of island
  countries), so every reader needs an answer for an empty neighbour set; what the game does there is a rule, not a
  fact of the map.
- **`Within`, `Nearest` and `Spacing` are straight scans over the tiles**: `Spacing` runs once per board, `Within` and
  `Nearest` once per bomb or rally.
- **`clicks.Capitals`**: the boot refuses a capital off its own ground, and planet keeps only the capitals of flags a
  player can play for.
- **`clicks.Shore`, the sea, holds no tile**: the board adapter answers it by walking the lattice from the point, with
  no table of the sea's points (see [Bomb](charges.md#a-bomb-at-sea-raises-a-wave)).
- **Every tile is in a country**: the runs and the borders come from one Natural Earth query. When they did not, a tile
  in no country and a coast both had fewer than 6 neighbours, and the geometry could not tell them apart.
