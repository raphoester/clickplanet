# Independence of the apps

- **Each app builds from its own directory.** Each under `apps/` keeps its own manifest (`package.json` or `go.mod`),
  and its directory is its Workers Builds or Docker context. Nothing at the root is built to build or run an app.
- **The one thing an app reads from outside its directory is a shared package** (`packages/globe`, `packages/ui`,
  `packages/net`), linked as a `file:` dependency ([Shared packages](packages.md)). npm resolves it from the app's
  directory, so `npm ci && npm run build` there still builds the app.
- **Shared sources are copied, not read from the root at build time.** `proto/`, `map/`, `quiz/` and
  `docs/moderation.md` each generate a committed copy into the app that needs them. The flags the game ships with are
  the page's `apps/frontend/static/countries/countries.json`, and the backend keeps a committed copy (`make flags`,
  checked by `make check-flags`).
- **`apps/backoffice` imports nothing from `apps/frontend`**, though both are React. It is a third app with its own
  Worker, not a page of the game. `apps/mailroom` is a fourth, with its own `go.mod`.
- **No root build tooling** (Nx, Turborepo, …) while the apps share no more than the contract, the map, the quiz bank,
  the moderation policy and the three frontend packages.
