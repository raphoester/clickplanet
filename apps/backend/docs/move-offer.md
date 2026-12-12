# The seasonal territory move

Every identified account, including a guest, may move its remaining territory to any playable flag once per season.
The normal flag picker offers this for free. Only a successful move that changes at least one tile spends it.

## One decision in Planet

The two public calls are `GamemasterService.GetMoveOffer` and `GamemasterService.MoveTiles`. Both require an
identified session. Gamemaster supplies the authenticated account and obtains a fresh plan for each call. The write
also carries the season the player confirmed, so a late request cannot spend next season's move.

- Gamemaster passes the active book, start, expected map reset and round times through its existing calls to
  Planet. It supplies a scoring day end only during a day with no battle, outstanding close or outstanding reset.
  A battle can move that end. Its own end is useful for a later read, never a playable day.
- Planet's `moves.Policy` decides both the query and the command. The facts expire five seconds after the read
  starts. The latest applied map reset must match. Season zero starts without one. The world must be playing,
  unfrozen and unlocked, with the [allegiance wait](allegiance.md) over. The final hour starts exactly one hour
  before the supplied day end. A missing window gives no permission.
- The query returns available, used, paused or empty, with the season, number of tiles held, any one flag holding
  all of them, the move cutoff, round end, next flag change and optional acquisition prompt. A closed destination
  or a flag out of play cannot receive a move. The command checks again under lock.
- The [context map](context-map-arrows.md) keeps the same module pairs and patterns. The two internal calls
  extend the existing gamemaster → planet relationship. Planet imports neither the calendar nor scoring.

## Prompts and play

`FlagHeld` records a dismissible prompt for an opening or claim. `FlagOpened` can arrive later on a separate
stream, so opening the catalog entry refreshes any waiting accounts too. Duplicate or older facts cannot revive
a dismissal. Only playable, useful prompts from this season appear. A newer acquisition can prompt again.
`ClickService.KeepTiles` dismisses that prompt alone. It leaves the allowance, allegiance and wait intact.
An account's streams hear `MoveOfferChanged` to refresh. Map writes never consult the prompt table.

## Commit and recovery

Planet takes the stage, flush and map locks, selects only the account's current tiles that would change, and saves
outstanding placements. It prepares the changed rows without repainting the live board. With the ledger also locked,
one PostgreSQL transaction takes the account's existing allegiance lock, rechecks eligibility and reserves the
account, season and destination in `season_moves`. The unique pair prevents a second winner. A busy allegiance
lock refuses the move immediately so a concurrent pledge checking the board can finish.

The transaction writes the new allegiance and its full one-hour wait, tile rows, affected province locks and hazards,
the unsaved ledger tail and a single `move` event. A successful move starts the wait even when some land already
belongs to the current flag. Publication follows commit. A stream receives one group, expanded to contiguous map
versions. This synchronous path holds the world lock during the database write. Large moves can delay other plays.

A crash before commit rolls the transaction back. A crash after commit restores the exact rows and event at boot.
A retry encounters the spent allowance and cannot rescan newly acquired tiles into the move. No worker resumes a
partial repaint. The existing [single-instance requirement](durability.md) applies.

A missing commit reply leaves both locks held. A fresh connection waits for the insert into `season_moves`
to settle, then checks the exact transaction ID with PostgreSQL's `pg_xact_status`. A commit publishes the
prepared event and map once. A rollback publishes neither. A spent allowance alone cannot identify the writer.
If the outcome cannot be established within one second, Planet stops the process without a shutdown flush.
Flushing old memory could erase a committed event. Boot also waits out any outstanding insert before loading
the map and ledger. As for a hard kill, other unflushed play can be lost.

## Effects

The [holder](tile-holders.md) and shields stay with each tile, including capitals. A province made whole changes
its lock unless a flag that lost no tile holds it. Mines, traps and infections leave as on other owner changes.
Replays, history, clips, holder cards and standings see the changed land. The relay emits `TilesMoved` without
`TilesTaken`. It grants no XP, mission progress, take credits or bonuses. Reverts still use the recorded previous
owners. Approvals, flag time, payments, credits and holder rights keep their own rules. A refund or dispute can close
a flag. It leaves moved tiles and spent allowances in place.

## Rollout

Stop the old single writer and let it flush. Apply the Planet migration at backend startup before accepting traffic.
It copies past moved offers and also checks old offers for a durable move event left before an answer. Historical
rows have no season ID, so usage compares their time with the authoritative start. Waiting, kept and empty offers
alone consume nothing. A historical repaint with neither a recorded answer nor ledger evidence cannot be identified.
The down migration refuses to discard new spends.

Deploy the matching web client with the backend and refresh old tabs. The old public Planet move endpoints are gone.
An older page can still show its old blocking dialog. Avoid running or rolling back to that writer after migration.
No production setting changes are required.
