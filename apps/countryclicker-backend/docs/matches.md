# Matches

A match is four nations of three seats on the board `small`, for ten minutes (the numbers are [rules](rules.md)).

## The room

- `Play{flag}` opens a room for the caller, playing for `flag`, and answers its id. A guest whose room still waits or
  plays gets that room back. A flag with no capital on the board is `InvalidArgument`.
- `GetCurrentMatch{}` answers the id of the room the caller waits or plays in, or none. A page that reloads calls it.
- The countdown starts when the room opens and never resets. At its end, the other nations are drawn from the board's
  flags, each with a capital that is not one of the others' nor touching one, and bots ("Bot 5") fill every empty seat.
- Each nation starts on its capital. All other land is neutral.

## Clicks

`Click{match_id, tile}` takes the tile for the caller's nation when:

| Refusal | Code |
|---|---|
| the caller has no seat in the match | `PermissionDenied` |
| the match does not play (countdown or ended) | `FailedPrecondition` |
| the tile is already the nation's | `FailedPrecondition` |
| the tile is not next to the nation's land, nor across a bridge from it | `FailedPrecondition` |
| past the cap (4 a second, 8 at once, per guest) | `ResourceExhausted` |
| no such tile | `InvalidArgument` |
| no such match | `NotFound` |

A neutral or an enemy tile takes one click. Bridges are ClickPlanet's reach, copied: a bridge's ends touch.

## Bots

Bots live in the engine and write straight to the match's map. Each waits its difficulty's interval (normal: 1 s), give
or take 40%, then takes a tile its nation's land reaches: a neutral one four times in five while there is one, an
enemy's otherwise. Their seats say `bot`.

## The end

At ten minutes the nation with the most tiles wins (a tie goes to the lower index). The result names the winner, the
ranking, and the tiles the caller's own takes hold.

## The stream

`ListenForEvents{match_id}` sends the whole `MatchState` first, then each `TileTaken`, a new `MatchState` when the
phase changes, `MatchEnded` at the end, and a `Heartbeat` every `streamHeartbeat`. `you` is the caller's seat, unset
for a caller with no seat. A listener 512 events behind is dropped; its page reconnects and reads the state again. An
ended room stays two minutes, for a page that reconnects to read its result, then goes.

## A deploy pauses a match

The rooms play in the process's memory (`internal/matches/internal/rooms`), ticked every 100 ms by one runner. The same
runner keeps every room still to play in postgres every 2 s, and once more when the process stops (SIGTERM). It is
ClickPlanet's map pattern, copied: a flush every interval and a last one at the stop, and the pool closes only after it
(`cppg.CloseAfter`), since closers run before the runners stop.

| Table (schema `matches`) | One row per | Holds |
|---|---|---|
| `rooms` | room | board, phase (`countdown` or `playing`), `time_left`, version, the rules in force for the match, `kept_at` |
| `nations` | nation | its flag and capital |
| `players` | human seat | name, nation, guest, takes, `clicks` (what the cap still allows) |
| `bots` | bot seat | name, nation, takes, `wait` (to its next click) |
| `tiles` | tile a take holds | the seat. A keep writes only the tiles taken since the last one; a failed keep's are written by the next. A capital no take has changed has no row. |

- **The clock pauses.** A room keeps the time it had left (`time_left`, a bot's `wait`), not a deadline. At boot,
  every kept room resumes with that time from the moment the server is back: the time the server was down is not
  played. Same for a countdown.
- **An ended match is not resumed.** The keep after its end deletes its rows (the funnel's steps are in their own
  schema and stay). The room stays in memory two minutes for its result, and goes only once its rows are gone.
- **The boot refuses a room that does not restore**: a board, a rule set or a seat that does not fit. A board change
  needs the kept rooms emptied by hand (`DELETE FROM matches.rooms`).
- **The page** reloads on the new boot id ([reload on restart](../../../docs/reload-on-restart.md)), calls
  `GetCurrentMatch` and listens to its match again.

At most 200 rooms × 12 seats: a keep is six statements in one transaction, whatever the count.
