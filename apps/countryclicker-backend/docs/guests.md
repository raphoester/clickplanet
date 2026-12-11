# Guests

**There is no sign-in, no OAuth, no Turnstile and no antibot**: a guest is a row in `guests.guests` with the SHA-256 of
its token and a name ("Guest 4821" until it picks one). A drawn name the rules below refuse ("Guest 1488") is drawn
again.

- **The token travels as the header `X-Session-Token`, not as a cookie**, so the page's two domains work alike. A token
  the server does not know is `Unauthenticated`, and the page makes a new guest.
- **A name follows ClickPlanet's username rules, copied** (`guest.NameOf` from `players.NameOf`). A refused name is
  `InvalidArgument`, never saying why.
- **The banned names are ClickPlanet's list, plus "nigga" and the spellings no folding reaches** ("nigguh", "niqqa").
  ClickPlanet keeps that word in a name and its daily audit renames what the list misses
  ([moderation](../../../docs/moderation.md)); here nothing renames a guest. One g ("Niger", "Niga") or one q
  ("Niqab") passes. `make phrases` copies only the chat's list, which keeps the word as ClickPlanet's does.
- **A click costs no query**: the other modules read the caller through a cache (`guest.Directory`). `SetName` updates
  it, and it drops a guest no call named for a day.
- **No Redis**: ClickPlanet's modules tell each other things over Redis Streams, but here one process holds four modules
  that only read the caller, who sits in a room, or hand over a step. They call each other in process
  (`guests.Callers`, `guests.Renames`, `matches.Members`, `funnel.Steps`).
