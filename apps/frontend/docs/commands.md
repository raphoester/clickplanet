# Commands

The scripts are in [`package.json`](../package.json), and the doc of each map, atlas, terrain or clip script says what
it writes. `.github/workflows/check-frontend.yml` runs lint, build and tests on every pull request that touches this
app or a package. What `package.json` does not say:

- **`npm run dev` cannot reach the production API.** `api.clickplanet.lol` allows the origin
  `https://clickplanet.lol` alone, so the browser blocks every call from `localhost`. Run a local backend
  (`VITE_API_BASE_URL=http://localhost:8080 npm run dev`: `cmd/api/example.yaml` allows `http://localhost:5173`), or
  the fake.
- **`VITE_FAKE_BACKEND=1 npm run dev` plays against fakes in the page**: a full map of the real tile count, with a
  version on every write and the server's counts, other players clicking, and every refusal the chat can show. Its
  console commands (`giveBomb()`, `closeDay()`, `startBattle()`, …) are set in `src/main.tsx`, and each feature's doc
  names its own.
- **The fake is gated on `import.meta.env.DEV` too.** An unset `VITE_*` variable is not folded away in a build, so
  without the `DEV` check the fakes would ship in the production bundle.
- **`/play?fakeBoard=earth-2`** plays another board the page carries, in fake mode only.
- **A build that keeps the fake**, to time the page as it ships:
  `NODE_ENV=development VITE_FAKE_BACKEND=1 npx vite build --mode development`. It is bundled and minified, and keeps
  `DEV`.
- **`VITE_KLIPY_KEY` turns the chat's GIFs on.** The fake needs none.
- **`npm run dBuild` builds the image from the repo root**, for `packages/`. The image is for the
  [local full stack](../../../docs/local-stack.md) alone. Its `nginx.conf` copies what the Worker does (the cache rules
  of `public/_headers`, `/play`, `/auth/callback`, the fallback to the home page): keep the two in step.
