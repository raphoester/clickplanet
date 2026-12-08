# Guests

There is no sign-in, no OAuth, no Turnstile and no antibot. A guest is a row in `guests.guests`: an id, the SHA-256 of
its token, a generated name ("Guest 4821") and when it came.

- `CreateGuest` makes a guest and answers its token. The page keeps it in localStorage and sends it on every call as
  the header `X-Session-Token` (a header, not a cookie, so the two domains work alike).
- `GetGuest` answers the caller, or `Unauthenticated` when the token names no guest. The page then makes a new one.
- The other modules read the caller with `guests.Callers` (`CallerOf`), handed to them in `cmd/api/main.go`. It reads
  the token through a cache (`guest.Directory`), so a click costs no query.

ClickPlanet's modules tell each other things over Redis Streams. Here one process holds three modules that only read the caller
or hand over a step, so they call each other in process (`guests.Callers`, `funnel.Steps`): no Redis.
