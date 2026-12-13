# The map reset

**A season after season 0 starts on a blank map.** The gamemaster decides when; planet wipes the map once per reset,
and every client reads the blank map again by the path it already takes after a restart.

## Who decides, who wipes

- **The gamemaster calls `planet.v1.InternalService/ResetMap{reset_id, decided_at}` until planet answers**, a minute
  apart, and keeps the answer right after the call, so a boot asks no more. See
  [The gamemaster as a reconciler](gamemaster-reconciler.md).
- **The book of the season before comes first.** The gamemaster resets only once scoring answered that book (closed or
  missed), so the finale is read on the map it was fought on. When the reset went at the season's start, a break of 0 or
  a restart across it could wipe the map before scoring read the finale.
- **No reset while an arena battle that ended waits for its map**: the arena's end would put the old season's map back.
- **Planet wipes on a context detached from the request.** A caller that gives up (its timeout is 30 s) never stops the
  wipe halfway, and its next call finds the reset kept and gets the same answer.

## The wipe, once

- **One postgres transaction keeps the reset (`ON CONFLICT DO NOTHING`) and deletes the map's rows**: tiles, province
  locks, flags out, seats, viruses, mines and traps. **A reset kept already wipes nothing**, and a failure rolls back
  both. Only then is memory emptied.
- **The wipe takes the stage lock, then the flush lock, then the tiles lock.** A reset keeps the same map and board
  but starts a new epoch. The stage lock prevents a reset between a write and its record, or between a revert's
  epoch check and its batch. The flush lock keeps a save of the old map from landing after the wipe. Clicks wait for
  the transaction.
- **A new epoch, and every planet stream cut.** A client opens again, sees another epoch and reads the tiles, the
  holdings and the fortresses again (see [The map's version](map-version.md)). It is the path of a restart, so the
  client has no reset code of its own.
- **A reset is no new era**: the map keeps its board. An arena empties memory the same way (`Blank`), but keeps the
  world's rows and plays its own empty map (see [Arena battles](arenas.md)).
- **Every open [stake](stakes.md) is voided** in the same transaction: its marks go with the rows, and nothing moves.
- **What stays**: accounts, allegiances, charges in hand, titles, stats, bans, chat, missions, rallies (no map state) and
  the ledger.

## Replays

The ledger keeps every take, the ones before a reset too, and `GetReplay` rewinds the map from now. So it reads the
resets after its window's start:

- **A reset inside the window starts the replay at it**, on the blank map: the takes before it are left out.
- **A window that ended before a reset is refused** (`ErrBeforeReset`, `FailedPrecondition`): the map it played on is
  gone.
- **A switch of the world's board** is handled the same way (`ErrBeforeSwitch`): see
  [Boards and eras](boards-and-eras.md#readers). **An arena** is skipped, not started at, since the world's map comes
  back after it: see [Arena battles](arenas.md#the-ledgers-readers).
