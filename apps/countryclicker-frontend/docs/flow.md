# The flow

`src/app/App.tsx` holds the page. Its screens: home with the list of rooms, joining, then the match in its three
phases.

## The flag

`src/domain/flagChoice.ts`. The flag is `?f=` when the board has a capital for it, else the country of the browser's
time zone (moment-timezone), else `fr`. Only flags in the board's capitals file can be played.

## Play

The big Play button calls `MatchService.Play({flag})`, then `ListenForEvents` on the match it answers. The server picks
the room: one counting down with a seat for the flag, the most guests first, else a new one. Play never asks to change
flag.

## The list of rooms

Under Play, home shows every room still to play (`ListRooms`, read every 3 s while home shows): the flags in it with
their guests, the seats taken, the countdown, or Playing. A playing room cannot be joined. A tap on a room counting down
joins it with the flag (`JoinRoom`).

## The room link

Copy link in the room copies `/?r=<match id>` (no share sheet). A page opened on it, once it has its guest, calls
`GetCurrentMatch` first: a guest already in a room goes there. Else it calls `JoinRoom` with the flag, and drops `?r=`
from the address. `src/domain/rooms.ts` reads and writes the link.

A join answers one of: a seat (the room), the flag full there, the match started ("This match has started"), or the
room gone ("This room is gone"). When the flag is full, the page listens to the room with no seat and shows its seats
with "France is full here. Pick another flag." and the flag list. A pick calls `JoinRoom` again; Back goes home.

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

While the phase is countdown: the time left to `countdown_ends_at`, and the seats, filled or empty, with each guest's
flag. Bots are seats with `bot` set, named like "Bot 3". The state comes again at each join, leave and flag change.

Change flag opens the flag list (`src/app/components/FlagList.tsx`, a copy of ClickPlanet's `SelectWithSearch`): a flag
with no seat is marked Full and cannot be picked (`hasSeat`: its nation holds `seats_per_nation`, or the room has all its
nations). The server also refuses a new nation whose capital touches another's; the page then shows "Japan is full
here". A pick calls `ChangeFlag`. The flag cannot change once the match plays. The flag picked is the one Play again uses.

## The match

While the phase is playing: the time left to `ends_at`, and the nations with their live tile counts, most first. Your
nation is marked in gold. `you` is unset for a caller with no seat; then no nation is yours.

A click on a tile calls `Click`. The page paints nothing until the stream sends the take. A refused click shows a short
note: `ResourceExhausted` is too fast, `FailedPrecondition` is out of reach, anything else is a miss.

## The result

On `MatchEnded`: the winner, the ranking with each nation's tiles, your tiles, and Play again, which starts over at
Play.
