# A page from an older build

**A deploy removes the files of the build before it, and HTML answers for them.** The Workers asset handler serves the
current build's `dist/` alone, and `not_found_handling: "single-page-application"` answers any other path with
`index.html`, 200, under the `/assets/*` rule's year-long `immutable` cache. So a page of an older build that asks for
one of its `/assets/` files gets HTML: its module script is refused, a stylesheet dropped, a lazy chunk fails. iOS
restores a tab from its cache without asking the server, so a page kept from before a deploy runs again. On a day of a
dozen deploys this left `/play` blank on an iPhone.

Two things keep it from happening, and from staying:

- **The pages that load `/assets/` files are never stored**: `Cache-Control: no-store` in `public/_headers`.
  `max-age=0, must-revalidate` was not enough: a browser may still store the page and show it again without asking.
- **A failed `/assets/` file reloads the page, at most twice in a minute.** An inline script in `play.html`, before
  every `/assets/` tag, hears an `error` from any element under `/assets/` and Vite's `vite:preloadError`. One page
  reloads once, however many of them fire.
  - **The first reload** is plain: the page is never stored, so it comes back current.
  - **The second, within 60 s**, first asks again for every `/assets/` file the page asked for, with
    `cache: "reload"`. A browser that once got the HTML fallback for a file of the current build (a deploy's race) keeps
    it a year under that name, and only a request past the cache replaces it. Every file is asked for because WebKit's
    error for a lazy chunk does not name it.
  - **Then it stops**, so a build that is broken itself reloads twice, not forever. The tries are kept in
    `sessionStorage`. With no `sessionStorage` it never reloads.

**Why not a 404 for a missing `/assets/` file.** The fallback cannot be turned off: a tracked address (`/t`, `/r?f=…`)
or a player's old one (`/<flag>/<name>`) has no file and reaches the game through it (see
[Pages and routes](routes.md)). A 404 for `/assets/` alone takes a Worker script that runs before those paths, and on
Workers' free plan a day past its request limit fails every request that runs it. A 404 would also carry the
`immutable` cache.

**Not covered**: the `/static/` files read with `fetch` (the boards). They are content-addressed, and an old build asks
for them only while its own files are still in the cache.
