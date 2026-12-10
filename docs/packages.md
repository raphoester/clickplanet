# Shared packages

Three packages hold the frontend code the two games share: `packages/globe` (the globe's generic parts),
`packages/ui` (the design tokens, the base CSS and the React parts with no game in them) and `packages/net` (the network
layer over Connect). ClickPlanet's page and Country Clicker's page use all three. Each package's `CLAUDE.md` says what
is in it.

## What goes in a package

- **Only the frontend is shared. Each backend keeps its own copy** (the owner's decision when Country Clicker started).
- **A package knows no store, no backend and no language.** The app hands in its words, its number format, its data
  and its actions. A feature with no prop is off: no `onReply`, no Reply.
- **The app keeps what makes it one game**: the assembly of the globe (`globe.ts`, `createGlobe`), its boards and flag
  atlas, its own DOM effects, the panels around the shared parts, the API's address, the clients, and what each
  stream's messages mean.
- **A part written for one game is off for the other by default.** Country Clicker's capital ring and band, the bridge
  arcs' lift, and `packages/net`'s `silenceLimitMs`, `reopenOnWake` and `renewal.ts` change nothing on ClickPlanet.
- **The display and territory shaders still hold ClickPlanet's marks** (mines, traps, the virus, missions, the front,
  fortify). They draw none of them on a tile the app does not mark.
- **A CSS rule that another rule elsewhere overrides by coming later lives in `base.css`**, loaded first, not in the
  part's own CSS file.
- **A test of a package's file that reads an app's files** (a board, the atlas, its generated clients) **or uses the
  app's test libraries stays in the app**, in `src/globe/`, `src/ui/` or `src/net/`. The pure tests are in the package.
- **Why `packages/net` was shared**: Country Clicker's page ran copies of two of its files and none of the rest, and a
  room that closed while a phone had the page in the background left it on a dead match.

## How an app uses them

- **A `file:` dependency** in the app's `package.json` (`"@clickplanet/globe": "file:../../packages/globe"`). npm links
  it into `node_modules/@clickplanet/`, and `npm ci && npm run build` in the app is enough
  ([Independence of the apps](app-independence.md)).
- **A package ships its source.** An import names a file (`@clickplanet/globe/tileField.ts`; `"exports": {"./*":
  "./src/*"}`), and the app's Vite and TypeScript compile it.
- **One three, one React, one Connect.** A package names them in `peerDependencies` only and has no `node_modules`. The
  app's `resolve.dedupe` lists `three`, `react`, `react-dom`, `@connectrpc/connect` and `@bufbuild/protobuf`, so a
  package's import resolves from the app. Two copies of Connect would break `packages/net`, which tells a
  `ConnectError` by `instanceof`.
- **The flag atlas is the app's.** The globe imports `@flag-atlas/atlas.json`, `@flag-atlas/flagFit.json` and
  `@flag-atlas/atlasAsset.ts`, and each app maps them to its own files in `resolve.alias` and in `tsconfig.app.json`'s
  `paths`.
- **TypeScript**: `preserveSymlinks`, so a package's file finds `three`'s types in the app's `node_modules`; and the
  app includes `node_modules/@clickplanet/*/src`, so `tsc -b` checks the packages. Each package's own `tsconfig.json`
  holds the app's compiler options, because esbuild reads it when it compiles a package's file, and
  `useDefineForClassFields` changes what a class compiles to.
- **Vite** adds `../../packages` to `server.fs.allow`. **Vitest** adds the packages' tests to `test.include`.
  **ESLint** does not follow the link: `npm run lint` names each package's path, and `eslint.config.js` un-ignores
  `node_modules/@clickplanet/`.
- **CI and Workers Builds watch `packages/`.** Each page's check workflow runs on a change there, and the Workers
  `clickplanet` and `countryclicker` watch `packages/*` (set in the Cloudflare dashboard), so a change to a package alone
  deploys both pages. **A new Worker that uses a package needs that watch path too.**
- **Docker**: ClickPlanet's page builds from the repo root (`-f Dockerfile ../..`), and `Dockerfile.dockerignore` keeps
  only `packages/` and the app.

## Changing a package

A change to a package changes every app that uses it. Run each of those apps' checks: tests, lint, `tsc -b`, build.
