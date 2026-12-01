# Pages and routes

Five pages, four plain ones and the emails' page, built by Vite as a multi-page app (`build.rollupOptions.input` in
`vite.config.ts`):

| Path | File | What |
|---|---|---|
| `/` | `index.html` | The home page. Plain HTML, and one small module for the season's countdown and the next battle's. |
| `/play` | `play.html` | The game. |
| `/archive` | `archive.html` | The map of the seasons that ended (see [A season's map](season-map.md)). The `pageRoutes` plugin serves it at that path in `npm run dev`. |
| `/auth/callback` | `auth/callback.html` | The game again, for the sign-in callback. |
| `/video` | `video.html` | The page that draws a player's video, in a hidden frame of the game (see [Player videos](player-videos.md)). The `pageRoutes` plugin serves it at that path in `npm run dev`. |
| `/privacy`, `/terms` | `privacy.html`, `terms.html` | Plain pages, no bundle. |
| `/sale`, `/refunds` | `sale.html`, `refunds.html` | The terms of sale and the refunds of a regional flag's time (see [The shop](shop.md)): plain pages, as `terms.html`. |
| `/play?submission=<id>&m=<mail id>`, `/play?flags=mine&m=<mail id>` | `play.html` | A marketing mail's links: the game opens that flag's pay page, or the account's flags, and tells promo the first click (see [Flag submissions](flag-submissions.md#a-mails-link)). |
| `/emails?k=<key>` | `emails.html` | The page a marketing mail's Unsubscribe link opens: a plain page with a small module, as the home page's countdown (below). The `pageRoutes` plugin serves it at that path in `npm run dev`. |
| `/t`, `/y`, `/r`, `/v` | `index.html` | A tracked address: its first script opens the game with the letter as the source (see [Arrivals](arrivals.md)). |
| `/<flag>`, `/<flag>/<name>` | `index.html` | A player's old address: its first script opens the game on the flag. |
| anything else | `index.html` | `not_found_handling` fallback. |

**Why `/` is not the game.** Google's brand verification, which lets anyone
sign in with Google, was refused twice: the checker runs JavaScript, saw only
the globe, and found no text that says what the app is and no visible link to
the privacy policy. A plain intro inside `#root` did not help: hidden as soon as
JavaScript ran (it flashed), the checker never saw it. So `/` is a plain page
built like `privacy.html`: what the game is, "no account needed", a Play button,
and links to both pages (and the terms of sale and the refunds since 2026-11-24), the contact address and Discord. **Keep that text and
those links on it**; they are what the verification reads.

**Only a first visit sees it.** An inline script, first in the home page's
`<head>`, sends a browser that holds `COUNTRY_STORAGE_KEY` in local storage to
`/play` with `location.replace`, before anything is painted. The game writes
that key on its first render, so a browser that opened the game once never
sees the home page again. `location.search` and `location.hash` go along, so
an old share link such as `/?f=de` still reaches the game with its query. Crawlers
have no storage and read the home page. `homePage.test.ts` pins the key in the
script to the constant. **`/#home` does not redirect**: it is the "Home page"
link at the bottom of the About modal.

**A tracked address opens the game, for a first visit too.** `/t`, `/y`, `/r`
and `/v`, alone, go to `/play?s=<letter>` with the query and the hash: every
share a player makes is `clickplanet.lol/r?f=<flag>&r=<name>`, its video's
`clickplanet.lol/v?f=…`, the bio's `clickplanet.lol/t` (see [Arrivals](arrivals.md)
and [Sharing the globe](sharing.md)). The letter wins over a query's `s`; a
letter the script does not know, or one with a second segment (`/t/kutza`), is
any other path. The script holds the letters, and `homePage.test.ts` pins them
to `SOURCES`.

**A flag's old address opens the game too.** Every share made before Nov 20
2026 is `clickplanet.lol/<flag>/<name>`, or `clickplanet.lol/<flag>` for a
guest, and many are drawn into videos. No file is at that path, so
the fallback serves the home page, and its first script, before anything is
painted, sends every browser to `/play?f=<flag>&s=r`, with `&r=<name>` when
the address has a name: the same query an old share link carried, which the
game already reads (`sharedCountry`, and the landing's tag and recruiter, see
[Arrivals](arrivals.md)). The flag and the name win over the same words in the
query; the rest of the query and the hash go along. Only a flag the game knows
counts, in any case: the build writes every code of `countries.json` into the
script (`withFlagCodes`, the `flagAddresses` plugin in `vite.config.ts`), so
`/zz`, a third segment, or `/pl/kutza/more` is any other path, as before. A
name that is not one (`%E0%A4%A`) is dropped and the game still opens on the
flag. The script keeps the page before in session storage for the game, since
`location.replace` makes the address itself the game's referrer. The home page
stays at `/`, for Google's check; crawlers and link previews of an address read
it too, as before. `homePage.test.ts` runs the script on addresses.

**A first visit keeps the query too.** `home.ts` adds `location.search` to
every link to `/play` (`app/home/playLinks.ts`), the Discord ones
(`/play?discord=join`, see [Discord pings](discord-alerts.md)) with their own
query kept, so a newcomer who opened a share link reaches the game with its flag
rather than with their time zone's.

**The game is a real file at each path**, not a fallback. The Workers fallback
is `index.html`, the home page, so a `/auth/callback` that relied on it would
land on the home page and lose the code. The `gameRoutes` plugin in
`vite.config.ts` writes `play.html` a second time as `auth/callback.html`, and
in `npm run dev` rewrites both paths to `play.html`. The registered redirect URI
is unchanged. Paths under `/play/` have no file and get the home page: the game
has no routes of its own.

**`/emails?k=<key>` is the page every marketing mail's Unsubscribe links to** (the backend's
[Promo](../../backend/docs/promo.md#the-key-and-the-page-a-mail-links-to)). Plain HTML in the home page's look, English
as the other plain pages are, and one module, `src/emails.ts` (`app/emails/emailsPage.ts`):

- **One button, Stop marketing emails**, which calls `promo.v1.EmailService/StopEmails(key)`. Then "Done." and **Turn
  them back on** (`ResumeEmails(key)`), which comes back to the first button under "They are back on.". No token: the
  key is the proof, and the page needs no session.
- **A button, never a stop on load**: mail scanners open the links before people do.
- **A key it does not know reads a plain line**: at once with no `k` or one that is not a key's shape (32 lowercase
  hex characters, `EMAIL_KEY`), with no call; once pressed for a key the server answers `NotFound`. A press that fails
  says so and leaves the button, to press again.
- **Its address holds an account's key**, so it is kept out of search engines (`<meta name="robots" content="noindex">`
  and `X-Robots-Tag: noindex` in `public/_headers`), sends no referrer (the meta and `Referrer-Policy`), loads no
  analytics beacon (`webAnalytics.test.ts`), is `no-store`, and is in no sitemap.
- **With `VITE_FAKE_BACKEND=1`** it talks to `FakeEmailsBackend`, which knows every key of the key's shape:
  `http://localhost:5173/emails?k=0123456789abcdef0123456789abcdef`.
- `emailsPage.test.ts` runs the module on `emails.html`.

**The bundle is named `play-*.js`** now, not `index-*.js`, and it is linked from
`/play`, not from `/`. The home page links `home-*.js` (`src/home.ts`), which
shares the season client's chunk with the game.
