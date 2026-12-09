# Commands

Run them in `apps/countryclicker-frontend`, after `npm ci`.

| Command | What it does |
|---|---|
| `npm run dev` | The page at `http://localhost:5173`, against `VITE_API_BASE_URL`. |
| `npm run build` | `tsc -b`, then `vite build`, then copies `static/` into `dist/static/`. CI runs this. |
| `npm test` | Vitest, once. Tests sit beside their code, `*.test.ts`. |
| `npm run lint` | ESLint. |
| `npm run proto` | Regenerates `src/gen/grpc` from `countryclicker/proto`. |
| `npm run map:generate -- d100` | Makes the board's files (see [board.md](board.md)). |
| `npm run bridges -- d100`, `npm run terrain -- d100` | The board's bridges and terrain. |
| `npm run map` | Copies `countryclicker/map/boards/` into `static/boards/` and writes `boardsAsset.ts`. |
| `npm run borderLines -- d100` | Traces the board's border lines into `static/boards/d100/` and names them in `boardsAsset.ts`. |

Type check with `./node_modules/.bin/tsc -b`, not `npx tsc`: `npx` can take the global TypeScript, and `tsc -p .`
skips the tests.

## Settings

`.env.example` lists them. `VITE_API_BASE_URL` is the backend, no trailing slash; unset, the page calls
`https://api.countryclicker.com`.

## The bindings

After a change to a `.proto` file in `countryclicker/proto`:

```sh
PATH=$PWD/node_modules/.bin:$PATH buf generate
```

Commit the files it writes in `src/gen/grpc`.

## The deploy

`wrangler.jsonc` names the Worker `countryclicker`. It serves `dist/` with the single-page fallback.
`public/_headers` keeps `/assets/*`, the board files and the atlas a year, the rest of `/static/` a week, and never
keeps the page (see [shell.md](shell.md)).
