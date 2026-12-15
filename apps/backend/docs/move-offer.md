# The seasonal territory move

Every identified account, including a guest, may move its remaining territory to any playable flag once per season.
The normal flag picker offers this for free. Only a move that would change at least one tile when it is asked spends
it.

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

## The answer, then the repaint

**`MoveTiles` spends the move and answers. A runner repaints the land after.** One transaction for the whole repaint
failed every move of a big holding: the upsert of 10,000 tiles passed its 500 ms statement timeout. A
[revert](revert-erasure.md#a-revert-runs-in-the-background-and-is-kept) runs in the background for the same reason.

- **The answer is one small transaction**: the destination held open under the catalog's lock, the allegiance's lock
  taken without waiting, the decision made again on the tiles the move would change now, the move spent as `pending`
  in `season_moves`, and the account pledged to the destination. That decision dates the spend and the one-hour wait.
  [Gamemaster protects the plan](gamemaster.md) through the decision.
- **Its transaction must reach its commit before the plan expires or the moves close, and within four seconds.** Past
  that, or on a busy allegiance lock, the move is refused and nothing is spent. A commit sent in time can land later
  and still spend the move. Nothing in memory waits on its commit: a lost commit reply leaves a spent move that the
  runner applies, or nothing.
- **Every second, the runner (`planet-moves`) applies the oldest pending move it can.** Under the stage lock, it
  repaints every tile the account holds then and the move would change: one change on the streams and one `move`
  event, dated at the repaint. It writes the ledger, then the tiles, then marks the move `applied`. A destination
  closed in between keeps the land, as every closed flag does.
- **It waits while the world's map does not play, and while the rules lock or freeze it.** A move also waits for the
  plays of its account begun before the runner first read it, and the moves after it go first. Such a play may have
  read the old flag: its tile moves too, once it lands. The read saw the answer's commit, so a play begun later reads
  the new flag: an account that never stops playing holds its own move back only until those plays land. A play that
  cannot read the flag still paints the one its page names, as [any play](allegiance.md) does. The answer's time
  cannot replace the read, as its commit can land later. The runner keeps the read's time in memory: after a restart
  it reads the move again, later, and waits for more plays, never fewer.
- **The event enters the ledger just after the repaint, as a click's does.** Encoding thousands of tiles takes
  milliseconds: a click on a moved tile in that time comes before the move in the ledger, and a replay shows that tile
  wrong.
- **A repaint is idempotent, so a move not marked `applied` repaints again after a restart**, on what the account holds
  then. A stop lets the runner end the move it started. A failed write is tried again with no second repaint, past the
  close too. The runner writes the ledger first, so a crash between its two writes records the move twice rather than
  never. But the periodic flush can write the tiles first: as for any play, a hard kill can then lose the move's
  event, and with it the move's line in the chat.
- **A move not applied by a minute after the moves close is dropped, and stays spent.** The last hour before scoring
  takes no move, and a later repaint could land on the next season's map. The minute lets a move asked just before the
  close land. Only an outage or a lock until the close keeps a move waiting that long.
- **A move that waits keeps what its answer decided.** An edit that ends the day sooner does not move its deadline,
  and after the hour's wait, the move repaints land its account took for a newer pledge. Only an outage or a lock
  makes a move wait that long.
- **The caller's address stays only while the move waits**, for its `move` event. The ledger keeps it 72 hours.
- **The down migration refuses while a move waits.**

## Effects

The [holder](tile-holders.md) and shields stay with each tile, including capitals. A [locked](tile-locks.md) tile does
not move: it keeps its flag until its lock is freed or transferred. A province made whole changes its lock unless a
flag that lost no tile holds it. Mines, traps and infections leave as on other owner changes.
Replays, history, clips, holder cards and standings see the changed land. [Daily gain](scoring.md) excludes the
repaint for the destination and each previous flag. The relay emits `TilesMoved` without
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
