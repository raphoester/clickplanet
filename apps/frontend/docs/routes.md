# Pages and routes

Vite builds a multi-page app (`build.rollupOptions.input` in `vite.config.ts`): the home page `/`, the game `/play`,
`/archive`, `/video`, `/emails`, and plain pages with no bundle (`/privacy`, `/terms`, `/sale`, `/refunds`). Any other
path gets `index.html`, the Worker's `not_found_handling` fallback. The game has no routes of its own.

- **`/` is not the game, because of Google's brand verification**, which lets anyone sign in with Google. It was
  refused twice: the checker runs JavaScript, saw only the globe, and found no text that says what the app is and no
  link to the privacy policy. A plain intro inside `#root` did not help: hidden once JavaScript ran, the checker never
  saw it. So `/` is a plain page: what the game is, "no account needed", Play, and links to the privacy policy, the
  terms, the terms of sale and the refunds, the contact address and Discord. **Keep that text and those links on it.**
- **Only a first visit sees it.** An inline script, first in the home page's `<head>`, sends a browser that holds
  `COUNTRY_STORAGE_KEY` to `/play` with `location.replace` before anything is painted, the query and the hash with it.
  The game writes that key on its first render. Crawlers have no storage and read the home page. `homePage.test.ts`
  pins the key in the script to the constant. `/#home` does not redirect: it is the About modal's "Home page" link.
- **A tracked address opens the game, for a first visit too**: `/t`, `/y`, `/r` and `/v` go to `/play?s=<letter>`
  with the query and the hash. Every share a player makes is one (`/r?f=<flag>&r=<name>`; see
  [Arrivals](arrivals.md), [Sharing the globe](sharing.md)). `homePage.test.ts` pins the script's letters to `SOURCES`.
- **A flag's old address opens the game too**: shares made before the tracked addresses are `/<flag>/<name>` or
  `/<flag>`, and many are drawn into videos. The fallback serves the home page, and its first script sends the browser
  to `/play?f=<flag>&s=r` (and `&r=<name>`), the query an old share link carried. Only a flag the game knows counts:
  the build writes every code of `countries.json` into the script (the `flagAddresses` plugin). The script keeps the
  page before in session storage, since `location.replace` makes the address itself the game's referrer.
- **A first visit keeps its query**: `home.ts` adds `location.search` to every link to `/play`, so a newcomer who
  opened a share link reaches the game with its flag rather than with its time zone's.
- **The game is a real file at `/auth/callback`**, not the fallback: the fallback is the home page, so the sign-in
  callback would land there and lose its code. The `gameRoutes` plugin writes `play.html` a second time as
  `auth/callback.html`.
- **`/emails?k=<key>`, a marketing mail's Unsubscribe page, stops only on a press**, never on load: mail scanners open
  the links before people do. The key is the proof, so the page needs no session. **Its address holds an account's key**,
  so it is kept out of search (`noindex` in the meta and in `_headers`), sends no referrer, loads no analytics beacon, is
  `no-store`, and is in no sitemap. See the backend's
  [Promo](../../backend/docs/promo.md#the-key-and-the-page-a-mail-links-to).
- **A marketing mail's links open the game on a flag's pay page or the account's flags** (`/play?submission=<id>&m=…`,
  `?flags=mine`): see [Flag submissions](flag-submissions.md#a-mails-link).
