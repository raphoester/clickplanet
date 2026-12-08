# Matches

A match is four nations of three seats on the board `small`, for ten minutes (the numbers are [rules](rules.md)).

## The room

- `Play{flag}` opens a room for the caller, playing for `flag`, and answers its id. A guest whose room still waits or
  plays gets that room back. A flag with no capital on the board is `InvalidArgument`.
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

## In memory

The rooms are in the process's memory (`internal/matches/internal/rooms`), ticked every 100 ms by one runner. Nothing of
a match is saved: **a deploy or a restart ends every match playing**, and the page reloads on the new boot id and opens
a new room. Accepted for slice 1.
