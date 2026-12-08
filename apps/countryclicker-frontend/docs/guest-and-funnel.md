# The guest and the funnel

## The guest

Players are guests only: no sign-in, no Turnstile, no cookie. `src/backends/session.ts`.

- The guest's token is in `localStorage` under `countryclicker-guest`.
- Each call sends it in the `X-Session-Token` header.
- With no token, the page calls `GuestService.CreateGuest` and keeps the token it answers.
- With a token, it calls `GetGuest`. A token the server answers `Unauthenticated` to makes a new guest.
- The name the guest picked is in `localStorage` under `countryclicker-name`. When the guest's name is not it (a new
  guest), the page calls `SetName` with it.

## The arrival

Once the page has a guest, it calls `FunnelService.Arrive` once per page load, with:

- `host`: the page's host,
- `source`: the `?s=` tag, if any,
- `referrer`: the host of `document.referrer`, if any.

`src/domain/landing.ts` reads them.

## The beats

Every 30 seconds while the page shows (`document.visibilityState` is `visible`), the page calls `FunnelService.Beat`.
A hidden tab sends none.

## A server restart reloads the page

ClickPlanet's `restarts.ts`, unchanged: each answer carries `X-Server-Boot`. When it changes, the page reloads, so an
old page never runs against a new wire.
