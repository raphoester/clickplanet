# Scoring

**A points accountant: it knows books, rounds and grants, by the ids it is given.** A book gathers the points of its
rounds and grants, and each player's takes. Scoring knows no season, day, battle, finale, clock or rule set, and never
names the gamemaster: the gamemaster owns time and calls it (see [The gamemaster](gamemaster.md)). Until 2026-10-28
scoring kept a calendar, rule sets and a clock of its own beside the gamemaster's.

**Planet never imports, calls or hears scoring.** Scoring asks planet what each country holds and which flags are out
(`GetTerritories`): when a round opens, when it closes, and for a live round.

A [seasonal move](move-offer.md) or [transfer](tile-locks.md) changes the ground held and the share of the map.
It grants no take. Gamemaster supplies the actual round times to Planet, which closes seasonal moves an hour
before the day ends.

Planet excludes [world Void](void.md#binding-the-world-adapter) occupations from those same holdings.
If a flag opens with 100 tiles and 10 are occupied by close, it holds 90 with a gain of −10. If the
occupation lasts into the next round and nothing else changes, it opens at 90 and gains zero. Releasing
those 10 during that round restores 100 with a gain of 10. Strikes and releases award no PvP takes.

## The calls

- **The gamemaster's four calls (`OpenBook`, `OpenRound`, `CloseRound`, `CloseBook`) are idempotent by their ids**:
  checked on what the store found, and again by the insert (`ON CONFLICT DO NOTHING`). A refusal is
  `FailedPrecondition`; any other failure is `Internal`, and the gamemaster calls again a minute later.
- **A round kept keeps its start and its ranking, and takes the call's times until it is scored** (2026-11-28): a
  battle whose points change while it runs is opened again with its new times. A scored round keeps the times it was
  scored at.
- **A round told `from_nothing`, or a book's first round, keeps no start and reads no map.** A new season opens on a
  blank map, but planet wipes it on another runner, so the wipe can land after the round opened. An arena battle's
  round opens once its blank map plays.
- **Nothing freezes the map for a close**: a round closed late is scored from the map as it is then.
- **A round or a book never opened is kept missed, and answers `missed_at`** at that close and every one after.
  Nothing scores it, and nothing waits on it.
- **No open lands after a close answered missed.** The gamemaster's call has a timeout, so an open whose caller gave up
  may still run when the close of the same id comes. The open's "missed? then insert" and the close's "open? then keep
  it missed" each run in one transaction that first takes the same advisory lock on the id. A plain check on both sides
  would not do under READ COMMITTED: each could miss the other's row. The close reads the map and scores outside the
  lock, so planet is never called under it.
- **Scoring never picks a book's tiebreak**: the close names it (the season's finale, or none).
- **A flag mission's points come as a grant**: the flag missions call `GrantPoints` under the mission's id. A grant is
  kept for good by its id (`ON CONFLICT DO NOTHING`), so a call made again grants nothing more and answers OK. A bad id
  or no time is `InvalidArgument`, no country or no points `FailedPrecondition`: the same call is refused again. A
  grant needs no book open when it comes: the books read the grants by time.

## The rules

- **A round places its countries from the map at its end by the ranking the gamemaster named, and keeps it.** A round
  keeps its ranking and a scored round its results, so a new rule is a new ranking, never a change to one that kept
  rounds use.
- **A day: the ground held and the ground gained** (`HeldAndGainRanking`; the owner, 2026-11-10): the sum of the two
  ranks, the gain's rank breaking a tie, and every country placed scores. On the gain alone, a flag that held a fifth
  of the map scored nothing for it, and the players had come to conquer ground. On the ground held alone, Ireland won
  every day of season 1 until 2026-11-06.
- **Daily gain excludes transfers on both sides.** From the tiles held now, subtract the opening count and the tiles
  received, then add back the tiles given away. A flag can give away more than it held at the start. The difference
  is signed, and a tile won before a move or lost after it still counts for the flag that won or lost it.
  Both the live read and the close ask Planet for net transfers since the round's start. The first day uses the same
  calculation with an empty start. Closed results stay as scored.
- **A battle: its fighters** (`FightersRanking`, 2026-11-12): only the countries whose players took a tile in the round
  are placed, by the sum of their ranks on the tiles held at the end and the tiles taken. Before, a capital that
  survived untouched scored by its 1-tile hold, and an eliminated country scored nothing. A battle counts from nothing,
  so the ground held is the ground won.
- **A knock-out battle: survival first** (`KnockOutRanking`; the owner, 2026-11-21): the flags still standing at the
  end first, ranked among themselves as fighters, then the flags knocked out, the last one out first. On the Capital
  Siege of 2026-11-21, North Korea alone stood, but Ireland took the most tiles and won by the fighters' rule. The close
  reads who is out with the tiles, once, so no event can come late.
- **`GainRanking`, the gain alone, scores only the rounds kept with it**: no new round is opened with it.
- **A book's table ranks by points, then rounds won, then the tiebreak round's points.**
- **A grant counts in every book open at its time**, and wins no round. **A take counts in every book and round open
  at its time**, even when it is told after the close.

## The standings

- **A player's tally in a book is the tiles it took for its main flag, the flag it took the most for**, so a player
  cannot add up several flags. A tie keeps the flag that got there first. A country's board is every player who took
  tiles for it, so a player is on the board of each flag it took for.
- **Each take counts once**: each tally and each round keeps a mark, the ledger position and index past the last take
  counted. So a take told twice, or a batch told again one event at a time, counts once, and the takes of one spread or
  enclose, which share a position, each count.
- **A strike on a shield, a refused click and a revert publish no take**, so they change no score.
- **The take groups keep their old names** (`seasons-standings`, `seasons-rounds`): a new name is a new group, which
  reads the stream again from its start.

## Who may be ranked

- **A board ranks a player: an account with a username, not asked deleted.** A guest has its tiles and its tally, and
  no rank.
- **Scoring keeps its own copy of both facts, from player's events, and filters in SQL.** Until 2026-11-06 each page of
  a board asked player about its rows, so a board waited on player, and a change of player's `Player` touched scoring.
  Names and colors are the page's, from player's nameplates.
- **The latest departure decision wins**: `PlayerLeaving` and `PlayerReturned` come on two streams, in either order.

## The reads

- **`GetRankPoints(times)` is a rule, not a read**: it needs no round, so promo names a battle's points before it
  starts. The points table stays in scoring alone: no other module keeps a copy.
- **`GetTable` lists the book's rounds opened and not scored yet** (`open_round_ids`), whose points the table lacks.
  The flag missions wait on them.
- **`GetRound` answers what each country held when the round opened** and, for a live day, the same signed
  `net_transfers` that the ranking used. The page can update gains from the map between reads.
- **The stream reads each key once, whatever the number of streams** (`inprocess_feed`): each key a stream follows is
  read on its own clock (boards 2 s, scores and rounds 10 s) and sent only when it changed. Nothing tells a feed that
  something moved: a read sees every change the same way.
