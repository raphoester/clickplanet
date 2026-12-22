# Commands

The scripts are in [`package.json`](../package.json), and the doc of each map, atlas, terrain or clip script says what
it writes. `.github/workflows/check-frontend.yml` runs lint, build and tests on every pull request that touches this
app or a package. What `package.json` does not say:

- **`npm run dev` cannot reach the production API.** `api.clickplanet.lol` allows the origin
  `https://clickplanet.lol` alone, so the browser blocks every call from `localhost`. Run a local backend
  (`VITE_API_BASE_URL=http://localhost:8080 npm run dev`: `cmd/api/example.yaml` allows `http://localhost:5173`), or
  the fake.
- **`VITE_FAKE_BACKEND=1 npm run dev` plays against fakes in the page**: a full map of the real tile count, with a
  version on every write and the server's counts, other players clicking, and every refusal the chat can show. Its
  console commands (`giveBomb()`, `closeDay()`, `startBattle()`, …) are set in `src/main.tsx`, and each feature's doc
  names its own.
- **The fake is gated on `import.meta.env.DEV` too.** An unset `VITE_*` variable is not folded away in a build, so
  without the `DEV` check the fakes would ship in the production bundle.
- **`/play?fakeBoard=earth-2`** plays another board the page carries, in fake mode only.
- **`npm run void:world` starts a [local world](void-art.md#play-on-a-local-world)** with the game,
  Planet and the live operator panel. It needs Go, Docker and installed packages in both frontend and
  backoffice. Ctrl+C discards that world's database.
- **`npm run void` builds [the Void](void-art.md)** with Go and the installed frontend packages.
  Open `void/dist/ClickPlanet-Void.html` for the eruption or `void/dist/ClickPlanet-Void-Manche.html`
  for a Channel crossing. `npm run void:test` checks play and native replays in Chrome.
  `npm run void:shared` starts a loopback rehearsal with the backoffice controls and a separate player view.
  `npm run void:study` regenerates the 5,100 trials, CSV and interactive report.
  Use `npm run void:study -- --channel` for 1,200 Channel trials and paired replays.
- **A build that keeps the fake**, to time the page as it ships:
  `NODE_ENV=development VITE_FAKE_BACKEND=1 npx vite build --mode development`. It is bundled and minified, and keeps
  `DEV`.
- **`VITE_KLIPY_KEY` turns the chat's GIFs on.** The fake needs none.
- **`npm run dBuild` builds the image from the repo root**, for `packages/`. The image is for the
  [local full stack](../../../docs/local-stack.md) alone. Its `nginx.conf` copies what the Worker does (the cache rules
  of `public/_headers`, `/play`, `/auth/callback`, the fallback to the home page): keep the two in step.

## Testing the wallet

In fake mode, `/play` sells through the wallet, as production does. `/play?directShop=1` uses direct checkout instead.
The [storefront](storefront.md#testing-shekels) starts signed out. The Google button simulates sign-in in place. No simulated
order goes to a provider. Reloading discards this page's fake ledger, flags and inventory.

- Inspect `wallet()` in the console. To test a delayed payment, run `fakeWallet.respondTopUp("processing")`
  before confirming a pack. Run `fakeWallet.settleTopUp("paid")` to finish the latest payment. The other
  initial replies are `"pending"`, `"failed"`, `"expired"` and the default `"paid"`.
- Run `fakeWallet.settleTopUp("reversed", id, 100)` to refund a cumulative €1.00 on that order. Omit the
  last argument for a full refund. Repeating an earlier amount leaves the balance unchanged.
- For a delayed delivery, run `fakeWallet.respondSpend("processing")` before confirming a purchase, then
  `await fakeWallet.settleSpend("delivered")` or `await fakeWallet.settleSpend("refunded")`. Pass the
  operation ID as a second argument to select an earlier spend. Check status in the game to read the receipt.
  The two response controls operate independently.
- Try `rejectSubmission()` after paying for a new flag awaiting approval. The fake returns the Shekels
  to the original buyer once. A purchased freeze uses the same inventory limit as an earned one.
