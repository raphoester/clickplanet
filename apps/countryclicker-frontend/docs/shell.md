# The page's shell

`index.html` and `public/` are copies of ClickPlanet's `play.html` and `public/`, with Country Clicker's name,
description and address. When ClickPlanet's shell changes, change this one too.

## A page from an older build

The same problem as ClickPlanet's, with the same two answers: read
[its doc](../../frontend/docs/stale-build.md) for the incident of 2026-11-18 and how the guard works.

- **The page is never kept**: `Cache-Control: no-store` on `/` and `/index.html` in `public/_headers`.
- **A failed `/assets/` file reloads the page, at most twice in a minute**: the first inline script in `index.html`,
  before every `/assets/` tag Vite writes into `<head>`. It is ClickPlanet's script, line for line; only the
  `sessionStorage` key differs, `countryclicker-stale-reload`.

**The script is a copy, not a shared file.** It must run before any `/assets/` file loads, so it is inline, and an
inline script cannot come from a package: each app's HTML is its own. A fix to the guard in `apps/frontend/play.html`
must be made here too. This command shows any difference but the key and the doc's name:

```sh
diff <(sed -n '/Before every \/assets\/ file/,/<\/script>/p' ../frontend/play.html) \
     <(sed -n '/Before every \/assets\/ file/,/<\/script>/p' index.html)
```

**Checked** on 2026-12-09 in headless Chrome against the built page, served with the single-page fallback (a missing
file answers `index.html`, as the Worker does):

| Case | Loads of `/` | Then |
|---|---|---|
| the current build | 1 | the game's script loads |
| the entry script missing, for good | 3 | stops |
| the entry script missing on the first load only | 2 | the game's script loads |

## What a link shows

`index.html` has the description, the canonical address `https://countryclicker.com/`, and the `og:` and `twitter:`
tags, so a room link sent in a chat shows a card with the name and the description.

**No picture yet.** There is no icon and no share image, so the page has no `<link rel="icon">`, no `og:image` and no
`twitter:image`, and `twitter:card` is `summary`. ClickPlanet's icon is a drawn file, and its share image is a
screenshot of its home page cut by `npm run og-image`. When Country Clicker has both, add the tags as in `play.html`,
set `twitter:card` to `summary_large_image`, and keep the share image a year in `_headers`.

## Search

`public/robots.txt` allows everything and names `public/sitemap.xml`, which lists the one page. `_headers` keeps both
an hour.

## What is not copied

- The script for `/auth/callback`, and that path's headers: there is no sign-in.
- The AdSense tag: no ads.
- The Cloudflare Web Analytics beacon: it reads ClickPlanet's token at build.
- The `_headers` rules for files this app does not have (`waters`, `og-image`, `reactions`, `anthems`, `mail`) and
  for pages it does not have (`/play`, `/archive`, `/video`, `/emails`).
- The viewport: this page locks the page zoom, on purpose.
- The body's background before the CSS loads is this page's `--ground`, not ClickPlanet's sky.
