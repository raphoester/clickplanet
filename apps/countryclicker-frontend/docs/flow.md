# The flow

`src/app/App.tsx` holds the page. Its screens: home, joining, then the match in its three phases.

## The flag

`src/domain/flagChoice.ts`. The flag is `?f=` when the board has a capital for it, else the country of the browser's
time zone (moment-timezone), else `fr`. Only flags in the board's capitals file can be played.

## Play

The big Play button calls `MatchService.Play({flag})`, then `ListenForEvents` on the match it answers.

The stream sends the match's state first, then each tile taken, then the end. `src/backends/backends.ts` turns each
event into a `MatchUpdate`; `src/domain/match.ts` applies it. A take whose version the match already counts changes
nothing, so a reopened stream that sends the state again does no harm.

The stream is ClickPlanet's `openStream`: it reopens after 500 ms, doubling up to 30 s, and stops on `NotFound` or
`Unauthenticated`.

## A server restart

A deploy pauses the match on the server. The stream reopens until the server is back, its first answer carries the new
boot id and the page reloads ([guest-and-funnel.md](guest-and-funnel.md)). Once it has its guest, the page calls
`GetCurrentMatch`: when the guest waits or plays in a room, the page goes straight to that match, with the time it had
left. It never opens a new room on a reload.

## The room

While the phase is countdown: the time left to `countdown_ends_at`, and the seats, filled or empty. Bots are seats
with `bot` set, named like "Bot 3".

## The match

While the phase is playing: the time left to `ends_at`, and the nations with their live tile counts, most first. Your
nation is marked in gold. `you` is unset for a caller with no seat; then no nation is yours.

A click on a tile calls `Click`. The page paints nothing until the stream sends the take. A refused click shows a short
note: `ResourceExhausted` is too fast, `FailedPrecondition` is out of reach, anything else is a miss.

## The result

On `MatchEnded`: the winner, the ranking with each nation's tiles, your tiles, and Play again, which starts over at
Play.
