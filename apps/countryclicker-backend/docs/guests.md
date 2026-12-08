# Guests

There is no sign-in, no OAuth, no Turnstile and no antibot. A guest is a row in `guests.guests`: an id, the SHA-256 of
its token, its name (generated, "Guest 4821", until it picks one) and when it came.

- `CreateGuest` makes a guest and answers its token. The page keeps it in localStorage and sends it on every call as
  the header `X-Session-Token` (a header, not a cookie, so the two domains work alike).
- `GetGuest` answers the caller, or `Unauthenticated` when the token names no guest. The page then makes a new one.
- `SetName{name}` names the caller from now on: ClickPlanet's username rules, copied (`players.NameOf` in
  `apps/backend`, here `guest.NameOf`): 3 to 15 characters after the spaces at both ends are cut, letters of one
  script, digits, underscores and single spaces, no historic scripts, no `guest_` prefix, and ClickPlanet's banned
  names (a slur or a Nazi reference, however spelled) refused as `InvalidArgument`, never saying which. The generated
  "Guest 4821" passes them. The page keeps the name in localStorage and sends it again for a new guest.
- The other modules read the caller with `guests.Callers` (`CallerOf`), handed to them in `cmd/api/main.go`. It reads
  the token through a cache (`guest.Directory`), so a click costs no query. `SetName` updates the cache.
- They hear a new name through `guests.Renames`: the matches give it to the guest's seat in a room counting down.

ClickPlanet's modules tell each other things over Redis Streams. Here one process holds four modules that only read the caller,
who sits in a room, or hand over a step, so they call each other in process (`guests.Callers`, `matches.Members`,
`funnel.Steps`): no Redis.
