# A revert erases the takes it forgot

**Every history and replay reads the ledger as if a reverted player had never played, and so does the live map after
the revert.** Before, the season's map history read every take, forgotten or not: a swastika the operator had reverted
still showed in a clip's preview. A clip that shows one can get the game's TikTok and YouTube banned.

## The rule: `ledger.Erasure`

**Skipping the forgotten events is not enough.** A player who painted over a drawing before the revert took the tiles
*from* its paint, and a rewind opens each tile on what its first change took it from. So `ledger.Erasure` reads the
entries in position order:

- **A forgotten event shows nothing**: each tile it took keeps what it showed before it.
- **A kept event that takes a tile from that paint takes it from what was under it.** A take back to what was under is
  no change: no frame, no hit, no scene.
- **A strike, a shield placed or a fortify on that paint is none**: the shields stood on the forgotten paint. A bomb and
  an enclosure read their tiles the same way.
- **A tile that no longer wears the paint is read as it is.** A history's wipe and cut empty the erasure.
- **Each stage is apart**: an arena's tile is not the world's.

## A revert gives back every take of the season

- **A revert reads the world's ledger once** from the last reset through every board (`world_replay`).
  `ledger.Undoing` decodes each event once and keeps two owners per tile, with and without the caller's takes.
  Each history needs its own erasure because a later take can cover different paint in each. The final pass counts
  the differences on the stage in play. A compare-and-set restores the second owner only where the first still holds.
- **An account reaches every take since the reset**, from every scope and on every board. **None before it: an ended
  season never changes.**
- **A scope reaches the ledger's last 72 hours alone**: a take behind the head keeps no address. So revert a vandal by
  its account.
- **A transfer is undone like a move**: a revert of a receiver gives its `transfer` tiles back to the flag they wore,
  with no holder ([Tile locks](tile-locks.md)). A locked tile is never restored while its lock holds it.
- **Run again, a revert gives back what the one before could not reach**, and nothing more once all is given back.

## A revert gives back the shields its caller struck

- **A shield the reverted player struck goes back to the flag it stood for.** The ledger writes the shields each event
  leaves on a tile, so the undo knows what the tile would hold had the caller never played.
- **A take by the caller keeps them**: without it the flag never lost the tile. **A take by another flag ends them**: it
  stands with or without the caller, and a take leaves no shield.
- **A tile whose flag stayed gets its shields back only when the live map shows what the ledger last wrote** (a
  compare-and-set), so a revert run again gives no shield twice.
- **A revert only gives back**: shields the caller placed itself stay.
- **A shield cleared without a strike does not come back**: a knock-out or a cut-off by the caller clears land, shields
  and all, and the revert gives back the shields it struck alone.

## The readers

- **Every history and replay erases**: `GetMapHistory`, `GetReplay`, `GetRecentMapHistory`, `FindPlayers`,
  `TopPlayers` and `RevertPlayer`.
- **`GetLedger` leaves the forgotten events out** (`NOT forgotten`).
- **An ended season's replay is a snapshot built once the next season reset the map**, so no revert reaches it.

## The erasure before a rewind

- **A rewind needs the erasure of what came before it.** Otherwise a drawing painted before the window and
  painted over inside it opens on its paint.
- **`GetRecentMapHistory` keeps its own erasure beside [the last finished day](recent-map-history.md)** so its
  paced build can start near the window without holding up a replay.
- **`GetReplay` uses `world_replay.Erasures`** to read from the last reset, every stage apart, then move on with the
  head. It gives each caller a copy. It is read again from the reset when the forgetting changes, and for a position
  behind the one it keeps. A failed read keeps what was kept.

## The caches

- **What the reverts forgot is a count (`ledger_forgetting`)**, raised by the flush that writes a new or higher mark, in
  the same transaction. A cache built over the ledger is kept by that count, and built again after a revert.
- **Trap that broke production**: the count was a hash of the live marks, so the head passing a mark, 72 hours after a
  revert, changed it. Every season replay was then built again at once, each a read of the whole ledger. The box
  swapped, and no click got through for 11 minutes.

## Told to the other modules

- **The relay sends one `planet.v1.TakesForgotten` per event with credited takes.** Progression subtracts those takes
  from the account's totals by country. Events without credited takes leave the queue without a fact.
- **An event can lose its scope before the account revert or while it waits for delivery.** The relay reads a cleared
  scope as empty. It still uses the original account, position and tile changes to report credited takes.
- **The ledger is its outbox, as for `TilesTaken`**: the flush that sets `forgotten` records each newly forgotten event
  in `planet.ledger_forgotten_untold`, in the same transaction, and a relay tells and deletes them. A crash between the
  send and the delete tells them again: each fact names its event.
- **A revert forgets only the current season's events**, so no fact names a take of an ended season.
- **An event forgotten before this was built is never told**: progression's backfill reads them from the ledger.

## Known gaps

- **Posts already made** stay on TikTok and YouTube: take them down by hand.
- **A browser's copy** of `GetRecentMapHistory` lasts up to its step, half an hour.
- **`FindPlayers` and `TopPlayers` start from an empty erasure at memory's head**: a take back to what was under a
  drawing forgotten before the head counts as a take. They draw no map.
- **A caller reverted in two seasons keeps one mark, the later**: for 72 hours after a reset, memory shows `FindPlayers`
  and `TopPlayers` its takes of the ended season. The rows keep `forgotten`, so every history still erases them.
- **A revert inside a `GetReplay` window is no event**, so the replay rewinds across it wrong.
- **A late season reset can leave pre-wipe takes in replay.** The stored reset time is the scheduled start. The
  live map changes epoch at the actual wipe, which can be later if scoring is still reading the previous season.

## A revert runs in the background, and is kept

**`RevertPlayer` saves the request in `reverts` and returns its id.** A single runner (`planet-reverts`) does the work.
`GetReverts` reports its progress and result. Even a dry run reads the season's whole ledger and can outlast the
connector's deadline.

- **One database statement claims the oldest waiting job.** If the reply is lost, the runner releases the uncertain
  claim before taking another. This relies on a single runner. Before replay it flushes the ledger so a second
  revert sees everything its predecessor forgot.
- **A revert waits while an arena plays.** Each batch and the final `Forget` check the map epoch under the stage
  lock. A reset, board switch or arena change before that final step sends the job back to the queue. Tiles already
  restored stay restored. Replaying and waiting between batches hold no stage lock.
- **The replay must end on the live board.** If the epoch stayed stable but the recorded board disagrees, the
  job fails before restoring tiles or forgetting takes. An empty set of restorations on the correct board is valid.
- **A real revert flushes the tiles and forgotten marks before reporting success.** On a transient failure the
  runner retries the outstanding writes without replaying the season. Shutdown gives the runner up to ten seconds
  to resolve an existing claim or result. These writes are separate transactions, so a crash can leave partial work.
- **A revert still running at a boot was left by a server that died: it is `stopped` for good**, since it may be what
  killed the server. **A `failed` one never runs again on its own either**; journald names its error. Ask again by hand.
- **The record says who asked**: the operator's account, the app it connected ("Claude"), or nobody on the console.
- **The record stops naming a person when the ledger does**: a deleted account goes from its reverts, as the player and
  as the operator (`PlayerForgotten`), and a scope goes once its revert ended and the ledger keeps the address of none
  of its takes (`ledger.retention`). The rest of the row stays.

## Running a revert

1. Run it dry first (`dry_run`), read `GetReverts` until it is `done`, and check the counts.
2. Run it, and read `GetReverts` again until it ends. A revert run twice gives back nothing more.
3. journald has `admin player revert asked`, then `admin player revert` with the counts, or `failed`, `interrupted` or
   `stopped`.
