# Search

**About 93% of new players come with no link**: they type the address or search the name after a clip. So Google must
know the name in every spelling, say plainly what the game is, and show one site: clickplanet.lol.

- **`og:title` and `twitter:title` are each page's title, never the bare `og:site_name`**: Telegram drops a title equal
  to the site name and showed the old `meta name=author` in its place. No page has that tag.
- **One description, in every place at once**: the `description`, `og:description` and `twitter:description` of
  `index.html`, `play.html` and `archive.html`, and the JSON-LD's `VideoGame`. It says why the game is not an idle
  clicker (land taken from other countries, on one live map). Change them together. Plain words: a poetic line reads as
  AI.
- **The JSON-LD's `WebSite` names "Click Planet" and "clickplanet.lol" as `alternateName`**, as Google's site-names
  guide asks: it tells Google that "click planet" in two words is our name. Google filled that search with the idle game
  "Planet Clicker".
- **Only true facts in the structured data**: no rating, no review count, no player count. Google's app result asks for
  a rating, so we get no stars. Never add a rating we did not collect.
- **A tracked address and a flag's old address are the home page**, canonical `/`. Each page names its own canonical.
- **The sitemap lists a page only when it is a real public page with its own canonical** (`public/sitemap.xml`).

## Reading Search Console

With the Composio CLI, on the owner's Google account, read only: submitting or removing anything is the owner's call.
The site is `sc-domain:clickplanet.lol`, and the data comes 2 to 3 days late.

```bash
composio execute GOOGLE_SEARCH_CONSOLE_SEARCH_ANALYTICS_QUERY -d '{"site_url": "sc-domain:clickplanet.lol", "start_date": "2026-11-14", "end_date": "2026-12-12", "dimensions": ["query"], "row_limit": 100}'
```

`"dimensions": ["device"]` splits computers from phones, `["page"]` shows where Google sends people.
`GOOGLE_SEARCH_CONSOLE_GET_SITEMAP` and `GOOGLE_SEARCH_CONSOLE_INSPECT_URL` read the sitemap and one address.

**Open check**: the Nov 2026 change aimed "click planet" at 75% click-through or more (56% before) and computers at 60%
or more (41%), with no CrazyGames page in the results. Read it from mid-December 2026.
