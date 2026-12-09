# The guest and the funnel

## The guest

Players are guests only: no sign-in, no Turnstile, no cookie. `src/backends/session.ts`.

- The guest's token is in `localStorage` under `countryclicker-guest`.
- Each call sends it in the `X-Session-Token` header.
- With no token, the page calls `GuestService.CreateGuest` and keeps the token it answers. The guest is read or made
  once per page: `ensureGuest` keeps its pending answer (`once` in `src/backends/backends.ts`, as ClickPlanet's session
  mint keeps its pending one), so React StrictMode's second effect in dev makes no second guest.
- With a token, it calls `GetGuest`. A token the server answers `Unauthenticated` to makes a new guest, at the load
  and in the middle of a page's life alike ([the network layer](flow.md#the-network-layer)).
- The name the guest picked is in `localStorage` under `countryclicker-name`. When the guest's name is not it (a new
  guest), the page calls `SetName` with it.

## The arrival

Once the page has a guest, it calls `FunnelService.Arrive` once per page load, kept like the guest, with:

- `host`: the page's host,
- `source`: the `?s=` tag, if any,
- `referrer`: the host of `document.referrer`, if any.

`src/domain/landing.ts` reads them.

## The beats

Every 30 seconds while the page shows (`document.visibilityState` is `visible`), the page calls `FunnelService.Beat`.
A hidden tab sends none.

## A server restart reloads the page

ClickPlanet's `restarts.ts`, from the shared package `packages/net`: each answer carries `X-Server-Boot`. When it changes, the page reloads, so an
old page never runs against a new wire.
