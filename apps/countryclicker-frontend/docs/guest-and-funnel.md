# The guest and the funnel

**Players are guests only: no sign-in, no Turnstile, no cookie** (`src/backends/session.ts`). The token is in
`localStorage` (`countryclicker-guest`) and goes on each call as the header `X-Session-Token`.

- **The guest is read or made once per page**: `ensureGuest` keeps its pending answer, as ClickPlanet's session mint
  does, so React StrictMode's second effect makes no second guest.
- **A token the server answers `Unauthenticated` to makes a new guest**, at the load and mid-page alike
  ([the network layer](flow.md#the-network-layer)). The page then sends it the name the browser kept.
- **The arrival is told once per page load** (`FunnelService.Arrive`): the host, the `?s=` tag and the referrer's host.
- **A beat goes every 30 s only while the page shows**: a hidden tab sends none.
- **A server restart reloads the page**: ClickPlanet's `restarts.ts`, from `packages/net`, reloads when `X-Server-Boot`
  changes, so an old page never runs against a new wire.
