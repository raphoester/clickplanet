# Static assets

## Every generated file is content-addressed

**Each generated file's name carries a hash of its content** (`atlas-<hash>.png`, `runs-<hash>.bin`, …). `public/_headers`
caches `/static/*` for a week and each hash-named file for a year as `immutable`, so a regenerated file under a stable
name would be served stale. A new kind of hash-named file needs its own `_headers` rule. Each has a generated TS module
that holds its current URL (`boardsAsset.ts`, `atlasAsset.ts`, `reactionsAsset.ts`, `anthemsAsset.ts`): never edit
these by hand, and never add a `?ts=` cache-buster, which defeats the cache.

**A redrawn `/static` file gets a new name**, the logo too (`logo-planet.svg`): under its old name a returning player keeps
the old picture for a week. `favicon.png` keeps its name, since an installed service worker shows it in notifications.

## The boards

- **`static/boards/<board>/` is a generated copy of `/map`**, as `src/gen/grpc/` is a copy of the proto contract. The
  backend and the backoffice read the same boards. `npm run map` copies every board, removes copies of files `/map`
  no longer has and rewrites `boardsAsset.ts`. The regeneration checklist and the file formats are in
  [`/map/README.md`](../../../map/README.md). Commit every copy, or the apps disagree on what a tile id means.
- **The page's own files of a board are not in `/map`**, since the backend has no use for them: the border lines and
  province lines (`npm run borderLines`), the landmass names (`npm run landmassNames`), the province names (`npm run
  provinces`). **Regenerate the lines whenever the runs, the borders or the provinces change**: the province lines name
  the outline and provinces file they were traced with, and the globe refuses another.
- **`copy:static` fails the build on a board missing any of its files**, and names the command that writes it.
- **No photo of the earth is served.** `scripts/map/earth.jpg` is read by `npm run terrain` alone (see [The
  terrain](terrain.md)).

## Landmass names

- **Natural Earth names only the big islands, so the generator also reads Wikidata's islands**:
  `scripts/map/names/islands.json`, written by `npm run islands` and committed, so every run of the generator reads the
  same list. An island names the landmass nearest its point only when its area is close to the landmass's (0.2 to 1.5
  times): no islet names a stretch of coast, and New Guinea does not name Indonesia's Papua. It never moves a country's
  name to its capital's landmass.
- **Hand fixes go in `scripts/map/landmassNames/<board>.json`**, each with the generated name it replaces (`was`). The
  generator fails when a landmass no longer has that name (a regeneration renumbers landmasses), and on two landmasses
  of one country named alike.

## Other generated files

- **The flag atlas** (`npm run atlas`). A flag with no picture wears the atlas's blank, which the page finds where no
  picture is: a repack must leave some empty room. Sold flags' pictures are drawn under it in the same texture at
  runtime; the file never changes for them.
- **The mail wordmark** (`npm run mail:wordmark`). Gmail draws no web font, so "ClickPlanet" in Luckiest Guy is a
  picture at the top of every mail. The backend links it by a URL written by hand in
  `internal/shared/cpletterhead/wordmark.go`, since it cannot read this app's files; the script prints the URL.
  **Never remove an old wordmark**: a sent mail links it for good, so a new one goes beside it. The frontend deploys
  before the backend restarts (see [A server restart reloads the page](../../../docs/reload-on-restart.md)), so a new
  wordmark is live before a mail names it.
- **The social preview, `og-image-<hash>.jpg`** (`npm run og-image`, which also rewrites its URL in `index.html`,
  `play.html` and `archive.html`). It is content-addressed because scrapers cache a preview by its URL: under a fixed
  name, a new screenshot still showed the old one. A new size needs `og:image:width` and `og:image:height` changed in
  the three pages.

### Retake the preview's source

The source, `static/og-source.png`, is the home page's hero, kept in the repo and not deployed. It must not show the
chat, which holds players' own words.

1. Take it from the live site with a fresh profile (a returning player is sent to the game), at 1840 × 962, the
   narrowest window the whole hero fits in, at 2×:

   ```bash
   "/Applications/Google Chrome.app/Contents/MacOS/Google Chrome" --headless=new --mute-audio \
     --hide-scrollbars --force-device-scale-factor=2 --window-size=1840,962 \
     --user-data-dir="$(mktemp -d)" --virtual-time-budget=5000 \
     --screenshot=static/og-source.png https://clickplanet.lol/
   ```

   When the hero itself changes, take it from `npm run dev` before the deploy, with the same flags on
   `http://localhost:5173/`. Not with `VITE_FAKE_BACKEND=1`: the fake's season pill would show.
2. Stop Chrome once the file is there: it may not exit.
3. Run `npm run og-image`. It letterboxes onto black rather than crop.

## The plain pages

- **`public/` holds `_headers`, `robots.txt` and `sitemap.xml`.** Without them, every unmatched path, `/robots.txt`
  included, answers 200 with `index.html`: a crawler asking for the rules got an HTML page. Nothing under `/static/` may
  be disallowed in `robots.txt`: scrapers fetch the preview there.
- **`index.html`, `privacy.html`, `terms.html`, `sale.html` and `refunds.html` are plain pages**: no WebGL, no bundle,
  so a crawler reads them as they are. The asset handler serves them without the extension (`/privacy`, `/terms`).
- **The home page sells the game, not its mechanics**: country against country on one live planet. What only makes
  sense once playing (sign-in, bonus boxes) stays in the game. Its hero counts are written by hand (plain HTML cannot
  read them): the tiles from `earth-2`'s manifest, the flags from `static/countries/countries.json`. Its screenshots
  (`static/home/*.jpg`) are taken with a fresh profile, the chat
  folded and no player's name. They have fixed names under a week of cache,
  so a retake takes a new name.
- **The privacy policy states retention periods, so it goes stale when the backend's do**: `ledger.retention`,
  `antiBot.evidence.retention`, `chat.storage.retention`, `support.retention` and `auth.sessions.guestTTL` in
  `deploy/vps/backend.yaml`, and `roll_keep_for` in the Caddyfile. Change one, change the page and its date. It also
  names who keeps a note's photos (Cloudflare, for an R2 bucket), what Google and Discord send us, and a "Google user
  data" section that Google's brand verification reads: a new Google scope, provider or field changes the page.
- **`terms.html` exists because Discord asks for its URL to allow OAuth sign-in.** `BannedModal` and `WarningModal` link
  its "Play fair" section by `id="play-fair"`: keep the id if the heading changes.
- **Cloudflare Web Analytics counts page views, with no cookie.** `/auth/callback` has no beacon: its URL holds the
  one-time code, and its referrer (Google or Discord) would read as a source of visitors; the build fails if one is
  left. `"spa": false`, because the pages are real pages and the home page's section links are not views. No page sends
  a Content-Security-Policy; one added later must allow `static.cloudflareinsights.com`, `cloudflareinsights.com` and
  `https://media.clickplanet.lol` (the sold flags' pictures).
- **The TikTok, YouTube and Instagram links are written once, in `src/links.ts`**, and fed to the plain pages through
  Vite. `links.test.ts` fails on one pasted into a page, and on a Discord invite: the pages link `/play?discord=join`,
  the game's Discord sign-in (see [Discord pings](discord-alerts.md)).
