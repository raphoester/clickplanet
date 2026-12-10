# Testing

`vitest`, with each test beside its file as `*.test.ts(x)`. The shared packages' own tests run here too (see
[Shared packages](../../../docs/packages.md)).

- **The suite runs on node by default.** Most of it is domain logic with no DOM. A file that renders opts in with
  `// @vitest-environment jsdom` on its first line, so the rest do not pay for a jsdom each.
- **No test needs a WebGL context.** `TileField` is plain arrays, and `TilePicker` picks on the CPU.
- **Two boards to test on** (`src/testdata/boards.ts`): `earth-1`, as the page serves it, and `fixture-1`, a coarse
  earth cut from it (2,998 tiles). `npm run map:fixture` writes the fixture into every app's test data. It is never in
  `static/` or the bundle. What reads the board is tested on both: today's values on `earth-1`, scaled on `fixture-1`
  (see [Sized by the board](board-scale.md)).
- **The geometry is tested on every shipped board** (`BOARDS`): each rebuilds to its hash, puts every tile in its own
  cell and keeps its chunks whole.
