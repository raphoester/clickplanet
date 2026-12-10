# Commands

Run them in `apps/countryclicker-frontend`, after `npm ci`. The scripts are in `package.json`; the board's are in
[board.md](board.md).

- **`npm run build` is what CI runs**: `tsc -b`, `vite build`, then `static/` copied into `dist/static/`.
- **Type check with `./node_modules/.bin/tsc -b`, not `npx tsc`**: `npx` can take the global TypeScript, and
  `tsc -p .` skips the tests.
- **`VITE_API_BASE_URL` unset calls production** (`https://api.countryclicker.com`). Set it, with no trailing slash, to
  play against a local backend (`.env.example`).
- **After a `.proto` edit in `countryclicker/proto`**, regenerate the bindings and commit what it writes in
  `src/gen/grpc`:

  ```sh
  PATH=$PWD/node_modules/.bin:$PATH buf generate
  ```

- **The deploy is the Worker `countryclicker`** (`wrangler.jsonc`), serving `dist/` with the single-page fallback.
  `public/_headers` keeps `/assets/*`, the board files and the atlas a year, the rest of `/static/` a week, and never
  keeps the page (see [shell.md](shell.md)).
