# Deploy

**A Cloudflare Worker with static assets, `clickplanet-backoffice`** (`wrangler.jsonc`). Workers Builds deploys it from
`main` on a push that changes `apps/backoffice/`. A change to `proto/` alone ships nothing: the generated code is
committed.

- **The custom domain `backoffice.clickplanet.lol` is set on the Worker in the dashboard**, not in `wrangler.jsonc`: a
  route there would make the DNS record on the first deploy.
- **`public/_headers` is the page's security.** The pages ban, revert and repaint the map, so the
  Content-Security-Policy allows no frame (`frame-ancestors 'none'`): a framed page could be clicked through. It is also
  `noindex` and sends no referrer.
- **Every host the page reaches is named in the CSP**, and nothing else: the API, the media bucket's host (a note's
  files and a submission's picture load from links the backend signs, and the videos upload there), KLIPY's media
  hosts (the chat's GIFs), and `https://media.clickplanet.lol` (the teasers' backgrounds and the flags' pictures).
  **A new API host or another bucket is a change here**, or the page shows none of those files.
