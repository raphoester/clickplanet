# The page's shell

**`index.html` and `public/` are copies of ClickPlanet's `play.html` and `public/`**, with Country Clicker's name,
description and address. When ClickPlanet's shell changes, change this one too.

## A page from an older build

The same problem as ClickPlanet's, with the same two answers ([its doc](../../frontend/docs/stale-build.md)): the page
is never kept (`Cache-Control: no-store` on `/` and `/index.html`), and a failed `/assets/` file reloads the page, at
most twice in a minute.

**The guard is an inline copy, not a shared file.** It must run before any `/assets/` file loads, so it is the first
inline script in `index.html`, and an inline script cannot come from a package. Only its `sessionStorage` key differs
(`countryclicker-stale-reload`). A fix to the guard in `apps/frontend/play.html` must be made here too; this shows any
other difference:

```sh
diff <(sed -n '/Before every \/assets\/ file/,/<\/script>/p' ../frontend/play.html) \
     <(sed -n '/Before every \/assets\/ file/,/<\/script>/p' index.html)
```

## What a link shows

`index.html` has the description, the canonical address and the `og:` and `twitter:` tags, so a room link sent in a chat
shows a card. **No picture yet**: there is no icon and no share image, so no `<link rel="icon">`, no `og:image`, and
`twitter:card` is `summary`. When both exist, add the tags as in `play.html`, set `twitter:card` to
`summary_large_image`, and keep the share image a year in `_headers`.

## What is not copied

- The `/auth/callback` script and headers: there is no sign-in.
- The AdSense tag: no ads.
- The Cloudflare Web Analytics beacon: it reads ClickPlanet's token at build.
- The `_headers` rules for files and pages this app does not have.
- The viewport: this page locks the page zoom, on purpose.
