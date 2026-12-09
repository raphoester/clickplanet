# Shared packages

Three packages at the repo's top level hold the frontend code that the games share. Only the frontend is shared: each
backend keeps its own copy (the owner's decision of 2026-12-08). The apps that use them: `apps/frontend` and
`apps/countryclicker-frontend` use the three.

## What is in them

**`packages/globe`, `@clickplanet/globe`: the generic parts of the globe.** The tiles (`tileField.ts` and the display
shaders), the painted flags (`flagAtlas.ts`, `flagSlots.ts`, `borderField.ts`, `footprintField.ts`,
`territoryLayer.ts`), the borders and the province lines (`borderLines.ts` and its worker), the bridges (`bridges.ts`,
`bridgeArcs.ts`), the hover (`tilePicker.ts`), the click glints (`clickGlints.ts`), the names shown where a player clicked (`clickPlates.ts`, `clickPlates.css`: a
plate per key over its tile, none over another, its fade), the zoom limits and the tile sizes
(`zoom.ts`, `pointSize.ts`), the scene, the earth, the air, the stars, the terrain, the capitals, the shield marks, the
blasts, the spread click's sparks and rings and the closed shape's wall, fill and rings (`spreadEffect.ts`,
`enclosureEffect.ts`, `shaders/enclosureMark`, `shaders/enclosureWave`), the sounds of the bomb, the spread and the
enclosure and the sound player (`synths.ts`, `soundPlayer.ts`, plain Web Audio), the bonus box, the
fortify waves, the frame loop with the rule that says when it draws (`frameLoop.ts`, `frameRules.ts`), the pixel
ratio (`sharpness.ts`), the virus's goo (`virusSlime.ts`, `shaders/virusSlime`), the blast's shake and the volume of
another player's bomb (`blastShake.ts`), the fix for a finger iOS never ended (`strayFingers.ts`), and, since
2026-12-09, the click's juice (`clickJuice.ts` with `clickJuice.css`, `clickBuzz.ts`, `offScreen.ts`,
`flagPictureColours.ts`). Its `domain/` holds the board's geometry
(`board.ts`, `lattice.ts`, `latticeCells.ts`, `tileChunks.ts`, `terrain.ts`, `provinces.ts`, `landmasses.ts`, the
outline files, `boardScale.ts`), the two press rules (`clickOrDrag.ts`, `holdToDrop.ts`), a click painted before the server answers
(`tileOwnership.ts`: the claim and its rollback; `clickOutcome.ts`: taken, shielded or unchanged; `clickStreak.ts`:
the streak and its pitch; `flagColors.ts`: a flag's main colours) and the few types those files share.

- **What stays in the app**: `globe.ts` (`createGlobe`, which puts the parts together for one game), `useGlobe.ts`,
  the boards (`boards.ts`, `boardsAsset.ts`), `atlasAsset.ts`, and the game's own DOM effects (the
  rally marks, the trap's jaws, …). The click's juice is in the package: the app hands it what is its own, the flag's
  colours (ClickPlanet reads a flag's picture, Country Clicker its region of the atlas), the number's format, and
  whether motion is reduced. Its jsdom test stays in ClickPlanet (`src/globe/clickJuice.test.ts`).
- **The display and territory shaders still hold ClickPlanet's marks** (mines, traps, the virus, missions, the front,
  fortify): they draw none of them on a tile the app does not mark.
- **Country Clicker's additions**, each off on ClickPlanet: Country Clicker's capital wears a gold ring on its tile
  (`setOutlineMarks`, the tiles' eighth mark) and, zoomed out, a gold band in its cell (`outlinedCell`, `NO_CELL` by
  default); `createBridgeArcs` takes the lift, ClickPlanet's arch (`ARCHED`, the default) or none (`ON_THE_SEA`);
  `bonusBox.ts` exports its faces, halo, spin and burst, so Country Clicker's box on a tile wears ClickPlanet's look;
  the blasts' aim ring takes `setInRange` (gold where the bomb may fall), for a game whose bomb has a range.
- **The click plates are one part for both games**: Country Clicker's `seatPlates.ts` fills a plate with a seat's name
  (1.6 s, a fade of 0.6 s), ClickPlanet's `playerTags.ts` with a React `PlayerTag`, the title and the name (8 s, a fade
  of 2 s; see [Player tags](../apps/frontend/docs/player-tags.md)). The package knows neither: the caller gives the
  times and fills the element.
- **The sound**: `synths.ts` holds the sounds both games play (`bomb`, `spread`, `enclose`, and the click's: `click`, `refused`, `shatter`, `bonusCaught`) and the pieces ClickPlanet's other sounds are built of
  (`tone`, `filteredNoise`, `reverb`, `blastRig`, `fall`, `detune`); its other sounds stay in its `src/app/sound/synths.ts`.
  `soundPlayer.ts` is ClickPlanet's player with the sounds and their gaps handed in: ClickPlanet hands it its 21
  sounds and its settings, Country Clicker the bomb, the spread, the enclosure and the click's four ([sound](../apps/frontend/docs/sound.md)).

**`packages/ui`, `@clickplanet/ui`: the shared look.** `tokens.css` (every colour, font, size, radius, outline and
shadow: see the page's [`DESIGN.md`](../apps/frontend/DESIGN.md)), `base.css` (the reset, the headings, the panel, the box in a panel, the
buttons, the icon button, the chips, the field, the rank's coin, `.menu-label`, `.sr-only`), and three React parts with
no game in them: `ScrollArea`, `HoldButton` and `Switch`.
**The clicks' meter** is in it since 2026-12-09, when Country Clicker got ClickPlanet's click quota: `clickBudget.ts`
(`ClickStock`, a bank as the server last told it, and its arithmetic on the page's clock: `tokensAt`, `canClick`,
`refilling`, `nextClickProgress`, `secondsToOneMore`, and `withInFlight`, the bank less the clicks sent and not yet
answered) and `ClickMeter.tsx` with `ClickMeter.css` (the count, a pip a
click up to 12 or a bar past it, the draw loop that runs only while the bank fills, the shake on a refused click, the
flash on a drained bank). The app hands it the budget, the count of refusals, and its own words and number format.
ClickPlanet's dock around it stays in its app (`ClickBudgetMeter.tsx`: the rally chip, the toll, the wait, the
sign-in offer, the popover, the frozen map, the tray), as does Country Clicker's (`.click-dock` in its `index.css`).
**The flag beside text** is in it since 2026-12-09 too: `CountryFlag.tsx` with `CountryFlag.css`, and `titleFont.ts`
(`TITLE_CAP_HEIGHT`, the height of Luckiest Guy's capitals). The flag stands in a box 1em wide and as tall as the
capitals, which sits on the text's baseline: put it inline in the line, or in a flex row with `align-items: baseline`,
never centred on the box ([`DESIGN.md`](../apps/frontend/DESIGN.md)). Its size is the font size around it; a flag with
no text beside it gets a wrapper with a `font-size` and `line-height: 0`. It is out of the accessibility tree: a flag
with no name beside it goes in a `<span role="img" aria-label="…">`. It cuts the flag from the app's atlas
(`@flag-atlas/atlas.json`, `@flag-atlas/atlasAsset.ts`), or draws the `picture` handed in. ClickPlanet's
`app/components/CountryFlag.tsx` wraps it with its sold flags' pictures (`flagsStore`); Country Clicker uses it as it
is, everywhere it draws a flag in the page. Its tests are in ClickPlanet's `src/ui/CountryFlag.test.tsx`.
**The connection card and two hooks** are in it since 2026-12-09, when Country Clicker took ClickPlanet's network
layer: `ConnectionLost.tsx` with its CSS (the card shown while the server cannot be reached; the app hands it its
words, ClickPlanet's translated line or Country Clicker's English one; its place reads ClickPlanet's `--top-centre`,
the middle of the page without it), `useConnection.ts` (the health of `packages/net` as React state) and
`usePageVisible.ts` (whether the tab shows).
**ClickPlanet's parts that Country Clicker shows too** are in it since 2026-12-09, moved out of ClickPlanet's
`src/app` so that Country Clicker has no copy of them. None reads a store, a backend or a translation: the app hands
in its words.

- `icons.tsx`: every line icon, with Country Clicker's home and bot. `BonusIcon.tsx` with its CSS: a charge's box
  picture (`BonusKind`).
- `Modal.tsx`, `Modal.css` and `useDialog.ts`: the dialog in a portal, its scrim, the focus kept inside, Escape, the
  body in a `ScrollArea`. It takes the × button's label (`closeLabel`). ClickPlanet's `app/components/Modal.tsx` wraps
  it with the panel's sound and its translated label.
- `SelectWithSearch.tsx`, its CSS and `visibleOptions.ts`: the country picker and its search. It takes the flag to
  draw, its two labels and the locale; `disabled` lists values shown last that cannot be picked, and `note` puts a
  word at the end of a row (Country Clicker's "Full"). ClickPlanet's `app/components/SelectWithSearch.tsx` and
  `visibleOptions.ts` wrap them with its flag, its words and its locale; their tests stay in ClickPlanet.
- `Tabs.tsx` and `Tabs.css`: a tab list and its panel (`Tabs`, `TabPanel`), taken out of ClickPlanet's account panel.
- `Choices.tsx`: a few values, each a button, one picked. An optional `note` says why a pick did not stay, at the
  end of the label's line (`role="alert"`): it moves no option and covers none. Country Clicker's room settings use it. `RankCoin.tsx`: a rank, a coin for the first three.
  `StatTiles.tsx`: a row of boxes, a label over a figure (`columns`, 2 when not given).
- `Bubble.tsx`: a line of text over the element that caused it, for `BUBBLE_MS` (3.5 s). `told.ts`: the queue behind
  one line of notices, where the newest shows and the one before shows again after it. ClickPlanet's news line and
  Country Clicker's notes use it.

A rule one class holds, which another rule elsewhere overrides by coming later (`.coin` under `.leader-frame-coin`),
is in `base.css`, loaded first, and not in the part's own CSS file.

Country Clicker's `index.css` imports `tokens.css` and `base.css` and overrides no token.

**The chat** is in it since 2026-12-09 (`src/chat/`): ClickPlanet's log and composer, cut loose from its stores. They
take the messages, the words, each author's name and look, and the actions as props, so neither knows a backend, a
store or a language.

- `ChatLog.tsx`: the lines grouped by sender, the scroll (pinned to the bottom, through a change of size), the "New
  messages" pill, the Unread line placed once as it opens, the seen mark it reports (`onSeen`), the flash, the quote
  and its jump, a removed message, Reply and Report. The game adds what is its own through slots: `lead` and `badges`
  beside a name, `actions` beside a balloon, `under` it, `announcement` for a line that is not a message. A feature
  with no prop is off: no `onReply`, no Reply.
- `ChatComposer.tsx`: the field, Enter, the counter, the notice, the reply bar, and a GIF picker the game hands in.
- `ChatToast.tsx` and `useNewLines.ts`: the peek at a new line and what flashes.
- `chatLog.ts` (the log's arithmetic: `addMessages`, `withRemoved`, `unseenAfter`, `startsGroup`, `quoteOf`, …),
  `chatLinks.ts` (an address in a message; `links: false` on an author leaves it text), `QuoteLine.tsx`, `chat.css`.
- Beside them, what they need: `icons.tsx`, `truncate.ts`, `useEscape.ts`, `usePageVisible.ts`, and `useEdge.ts`
  (an element's height or edge as a property of the page's root: ClickPlanet's dock, and what Country Clicker's peek
  sits over). ClickPlanet's old paths re-export them.

**What stays in the app**: the panel around them, the data (history, stream, seen mark, send) and the words.
ClickPlanet's wrappers (`app/chat/ChatLog.tsx`, `ChatComposer.tsx`) read its stores, names, flags, titles, reactions,
announcements, GIFs and catalogue; Country Clicker's `Chat.tsx` is the whole shell. `chat.css` uses tokens Country
Clicker's copy lacks: its `Chat.css` sets them on `.chat` and `.chat-toast`. The tests that render (testing-library)
stay in the apps; the pure ones are in the package.

**`packages/net`, `@clickplanet/net`: the network layer over Connect**, moved out of ClickPlanet's
`src/backends` on 2026-12-09. Country Clicker's page ran copies of two of these files, and had none of the rest: a
room that closed while a phone had the page away left it on a dead match ([its flow](../apps/countryclicker-frontend/docs/flow.md#back-from-the-background)).

- `transport.ts`: `openStream` (a server stream that reopens after a drop with a capped backoff, after a minute of
  silence, and when the page wakes: `visibilitychange`, `pageshow`, `online`, `resume`; `onResumed` after a gap,
  `stopsOn` and `onStopped` for a refusal a reconnect would only meet again), `retrying` and `retryingAtOnce`,
  `NO_TIMEOUT`, `Config`. See ClickPlanet's [Backends](../apps/frontend/docs/backends.md).
- `connection.ts`: `ConnectionHealth`, its interceptor and `followBrowser`
  ([Connection health](../apps/frontend/docs/backends.md#connection-health)).
- `restarts.ts`: the reload on a new boot id ([A server restart reloads the page](reload-on-restart.md)).
- `diag.ts`: the `?diag` report ([`?diag`](../apps/frontend/docs/diag.md)), imported first in each `main.tsx`.
- **Written for Country Clicker, off on ClickPlanet**: `openStream`'s `silenceLimitMs` (a stream that has spoken is
  dead after this long a silence, a few of its server's heartbeats; the minute without it), its `reopenOnWake` (every wake reopens the stream
  unless it spoke in the last second: a match's stream sends the whole state first, and a match cannot wait the
  minute of silence to learn that a phone cut its socket), and `renewal.ts` (`renewalInterceptor`: a unary call
  refused `Unauthenticated` renews the session once and is sent once more, as ClickPlanet's click does by hand in
  `planetBackend.ts`; ClickPlanet keeps its own).
- **What stays in the app**: the API's address (`src/backends/apiAddress.ts`, read from the app's env), the clients,
  and what each stream's messages mean. A test that needs an app's generated clients stays in the app
  (`apps/frontend/src/net/transport.test.ts`).

## How an app uses them

- **A `file:` dependency** in the app's `package.json`: `"@clickplanet/globe": "file:../../packages/globe"`. npm links
  it into `node_modules/@clickplanet/`. `npm ci && npm run build` in the app's directory is enough: nothing at the root
  is built ([Independence of the apps](app-independence.md)).
- **An import names a file**: `@clickplanet/globe/tileField.ts`, `@clickplanet/ui/base.css` (`"exports": {"./*":
  "./src/*"}`). The packages ship their source, and the app's Vite and TypeScript compile it.
- **One three, one React.** A package names them in `peerDependencies` only and has no `node_modules`. The app's
  `vite.config.ts` sets `resolve.dedupe: ["three", "react", "react-dom", "@connectrpc/connect",
  "@bufbuild/protobuf"]`, so a package's import resolves from the app. The bundle holds one three, and one Connect:
  `packages/net` tells a `ConnectError` by `instanceof`.
- **The app's flag atlas**: the globe reads it as `@flag-atlas/atlas.json`, `@flag-atlas/flagFit.json` and
  `@flag-atlas/atlasAsset.ts`. Each app maps these names to its own files, in `resolve.alias` (`vite.config.ts`) and
  in `paths` (`tsconfig.app.json`).
- **Vite**: `server.fs.allow` adds `../../packages`, so `npm run dev` serves them.
- **TypeScript**: `tsconfig.app.json` sets `preserveSymlinks` (a package file then finds `three`'s types in the app's
  `node_modules`) and includes `node_modules/@clickplanet/*/src`, so `tsc -b` checks the packages and their tests.
  Each package's own `tsconfig.json` holds the app's compiler options: esbuild reads it when it compiles a package's
  file, and `useDefineForClassFields` changes what a class compiles to.
- **ESLint**: `npm run lint` names each package's `node_modules/@clickplanet/<name>/src` that the app uses, because
  it does not follow the link by itself, and `eslint.config.js` un-ignores `node_modules/@clickplanet/`.
- **Vitest**: `test.include` adds `node_modules/@clickplanet/*/src/**/*.test.ts(x)`. A test of a package's file that
  reads the app's files (a board, the atlas) or uses the app's test libraries stays in the app, in `src/globe/`,
  `src/ui/` or `src/net/`.
- **The design tokens' test** (`designTokens.test.ts`) and the endless animations' test read the packages' files too.
- **CI**: the app's check workflow runs on a change to a package it uses (`packages/**` for ClickPlanet's page,
  `packages/**` for Country Clicker's too, since it uses both). **Workers Builds** watches the paths set in the Cloudflare dashboard:
  the `clickplanet` and `countryclicker` Workers both watch `packages/*` (set on 2026-12-08), so a change to a package
  alone deploys both pages. A new Worker that uses a package needs it too.
- **Docker** (ClickPlanet's page only): `npm run dBuild` builds from the repo root (`-f Dockerfile ../..`), and
  `Dockerfile.dockerignore` keeps only `packages/` and the app.
- **The pre-commit hook** lints ClickPlanet's page and Country Clicker's when a file under `packages/` is staged.

## Changing a package

A change to a package changes every app that uses it. Run each of those apps' checks: tests, lint, `tsc -b`, build.
