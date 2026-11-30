# A revert erases the takes it forgot

**Every history and replay reads the ledger as if a reverted player had never played, and so does the live map after
the revert** (2026-11-23). On 2026-11-23 a
preview of a clips saga showed, at 20 Nov 17:36 UTC, a swastika in the US Midwest. A clip that shows one can get the
game's TikTok and YouTube banned.

**What happened**: one account painted a swastika (90 tiles, `nov17-us` in the vandal squad's samples) and more around
it for Germany on `earth-1`, 16 Nov 18:45 to 17 Nov 15:35 UTC; the operator reverted it on 17 Nov, and all 133 takes are
`forgotten`. The world switched to `earth-2` on 18 Nov with the clean map. But the season's map history
(`GetMapHistory`) read every take, forgotten or not: it replayed the drawing on `earth-1`, carried it onto `earth-2` at
the cut, and nobody took those tiles of Ireland's after, so it stayed in every frame. On the live map it never
existed on `earth-2`.

## The rule: `ledger.Erasure`

`RevertPlayer` gives the tiles back ([below](#a-revert-gives-back-every-take-of-the-season), and see [Operator tools](admin.md#manual-bans-findplayers-topplayers-banplayer-unbanplayer-revertplayer-inspectplayer))
and then forgets the caller's events: memory keeps the mark (`Forget`), and the flush writes `ledger_forgotten` or
`ledger_forgotten_accounts` and sets `ledger_events.forgotten` on its events, in one transaction. Skipping those events
is not enough: a player who painted over the drawing before the revert took the tiles **from** its paint, and a rewind
opens each tile on what its first change took it from. So the readers saw the whole drawing at the start of the window.

`ledger.Erasure` takes each entry in position order (`Erasure.Read`), with `Entry.Forgotten`:

- **A forgotten event shows nothing.** Each tile it took keeps what it showed before it (`under`), and the paint it
  left (`paint`).
- **A kept event that takes a tile from that paint takes it from what was under it.** A take back to it (Ireland
  painting Ireland's tiles back over the drawing) is no change: no frame, no hit, no scene, no run.
- **A strike, a shield placed or a fortify on that paint is none**: the shields stood on the forgotten paint.
- **A bomb, an enclosure** read their tiles the same way: a cleared tile owns what was under, a tile that was nobody's
  under is not cleared, a shield struck on the paint is not struck.
- **A tile that no longer wears the paint is read as it is**: a revert giving it back and a reset leave no event, and
  the next event's previous owner names what they did. A history's `Wipe` and `Cut` empty the erasure too.
- **Each stage is apart**: an arena's tile is not the world's.

## A revert gives back every take of the season

**A revert makes the live map what every history shows** (2026-11-23, after #930): each tile back to what it would show
had the caller never played. `revert_player_usecase` reads the world's ledger from postgres, from the last reset to now,
on every board (`world_replay`, the reader `GetMapHistory` uses: each era on its board, the carry-over at each switch,
each reset). `ledger.Undoing` plays it twice to its end: with the caller's events, and as if it never made them (each
through the erasure, the caller's own events read whatever an earlier revert forgot of them). A tile of the map in play
where the two differ, and where the live map still shows the first, goes back to the second (`Restore`, a compare-and-set,
paced as before). Then `Forget` marks the events it read: the current season's alone (see [Operator
tools](admin.md#manual-bans-findplayers-topplayers-banplayer-unbanplayer-revertplayer-inspectplayer)).

- **An account reaches every take since the reset**, from every scope and on every board: a take of `earth-1` that the
  switch carried onto `earth-2` is given back on `earth-2`'s tiles that still show it. **None before it**: an ended
  season never changes (since 2026-11-30).
- **A scope reaches the ledger's last 72 hours**: a take behind the head keeps no address, so nothing names it.
- **`touched`** counts the tiles of the map in play the caller's takes changed, **`held`** those that still show it.
- **Run again, a revert gives back what the one before could not reach**, and nothing more once all is given back.
- **The read is the season's whole ledger**, as `GetMapHistory`'s, once per call, dry or not, in line with the other
  whole reads, and from the season's first position: no ended season's row is read (`world_replay.PostgresReplay`, see
  [Inside the planet module](planet-module.md)).

**Until then a revert read the ledger in memory, 72 hours, and forgot more than it gave back.** An account's mark
forgets every event of the account in postgres (#731), but the live map kept its takes older than 72 hours. Before #930
no history read the column, so it did not show; after it, the season's history erased takes the live map still held.
Measured on 2026-11-23 against the live map's opening of `earth-2` (clips run 45174314995, tiles no take touched on
`earth-2` since): 3,586 tiles wrong.

- **Cameroon, 2,345 tiles**: a German account took them on `earth-2` on 18 Nov, 16:00 to 18:00 UTC, and was reverted on
  23 Nov. The live map kept Germany; the history showed Sweden, what was under.
- **Ireland in the US, about 830 tiles**: Irish takes of 8 to 11 Nov on `earth-1`, forgotten by a later revert. The
  live map kept them; the history showed what was under them (Latvia, Israel, Brazil, the US).
- **German paint on Irish ground, 218 tiles**: a German drawing of 8 and 11 Nov ("LaS…" and blobs) that nobody
  reverted. The reverted Irish player had painted over it, so the history, with the Irish takes gone, showed it again.
- **84 tiles**: reverts before 2026-11-10 (#731) gave tiles back but set no `forgotten`, so every history still showed
  the reverted takes (76 tiles four alts took for Israel on 6 Nov, which a revert of their address gave back to
  Ireland).

Each one is put right by running its revert again ([Production's rows](#productions-rows)): the live map then shows
what the history shows, "LaS…" included, as if the reverted player never played.

## A revert gives back the shields its caller struck

**A shield the reverted player struck goes back to the flag it stood for** (2026-11-24). Before, a revert gave back
each tile's owner and no shield: a player who struck two of a tile's three shields left it with one after the revert,
and a tile it struck bare and took went back with none.

The ledger writes the shields each event leaves on a tile: a strike, a placement and a fortify say how many stand after
it. `ledger.Undoing` reads them on the map with the caller's events (`brokenShields`), for each tile the caller struck:

- **The shields the ledger last wrote on the tile**, and **the ones it would hold had the caller never played**. A
  strike of the caller takes one from the first alone. A shield another player placed, or struck, on the flag the
  caller struck, changes both.
- **A take by the caller keeps them**: without it the flag never lost the tile. So does a take back by that flag: without
  the caller it was never taken.
- **A take by another flag ends them**: that take stands with or without the caller, and a take leaves no shield.
- **A strike on the paint of a player reverted before is none**, as the erasure reads it.
- **A switch of board splits both** over the new tiles as the switch split the shields (`clicks.ShareOf`, 3, 3, 2, 2).
  A reset ends them.

Each tile then goes back by one `clicks.Restoration`:

- **A tile the caller took** goes back to the flag with the shields it struck (`Shields`), as before when the live map
  still shows the caller's paint. The shields on the paint go.
- **A tile whose flag stayed** gets its shields back (`Was` to `Shields`) only when the live map shows the shields the
  ledger last wrote (`Was`): a compare-and-set, so a revert run again gives no shield twice, and a shield placed or
  struck since the read keeps the tile as it is until the next run.
- **It only gives back**: shields the caller placed itself stay.
- **`shields`** in the answer counts the shields `held` gives back. Each tile is an ordinary `TileUpdate` with its
  shields, on every stream.

**A shield cleared without a strike does not come back**: a knock-out or a cut-off by the caller clears a flag's land,
shields and all, and the revert gives the land back with the shields it struck alone.

## The readers

| read | who reads it | before 2026-11-23 | now |
| --- | --- | --- | --- |
| `GetMapHistory` (`history_query`, `ledger.History`) | the clips' sagas and paths, the `/archive` replay and heatmap | every take, forgotten or not | erased |
| `GetReplay` (memory `ReplayThrough`, `ledger.Footage`) | the clips' replay | forgotten takes skipped, a tile painted over them opened on the drawing | erased, from the erasure before the head |
| `GetRecentMapHistory` (`recent_history_query`, `ledger.Rewind`) | the players' videos | the same, and the answer kept for the step | erased, from the erasure before the head, built again after a revert |
| `GetLedger` (`changes_query`) | the clips' cast, the vandal squad, the backoffice Home | every take | the forgotten events left out (`NOT forgotten`) |
| `GetSeasonReplay` (the gamemaster) | `/archive` | `GetMapHistory` kept for good, and a day in the browser | a snapshot built once the map after the season is reset, which no revert reaches; a day in the browser |
| `FindPlayers`, `TopPlayers` (memory `Replay`) | the operator | forgotten takes skipped | erased |
| `RevertPlayer` (`world_replay`, `ledger.Undoing`) | the operator | the memory `Replay`, 72 hours | erased, from the reset, every board |

**A revert of a player who painted over a reverted one gives back what was under the drawing**: before #930, it gave
back the drawing's paint, on the live map. And a take back to the paint under a drawing counts no take in `TopPlayers`
and `FindPlayers`.

The Hall of Fame's race reads scoring's points and shares, and draws no map: nothing to erase.

## The erasure before the head

**The two rewinds see through a drawing older than the ledger's head** (2026-11-23). `GetRecentMapHistory` and
`GetReplay` read the ledger from its head (72 hours back) and rewind from the map now: each tile opens on what its first
change took it from. Until then each started its erasure empty at the head. So a drawing a revert forgot, painted more
than 72 hours before the window and painted over inside it, opened on its paint: the paint was the previous owner of the
take over it.

`world_replay.Erasures` keeps the erasure of every event before the head. It reads postgres as `world_replay` reads the
season: from the last reset, every stage apart, wiped at each reset and each switch of board.

- **`Before(position)` gives each caller a copy** (`Erasure.Clone`). The 24 hours ask it at `ledger_head`. `GetReplay`
  asks it at memory's head: `world_replay.KeptReplay` gives it to memory's `ReplayThrough`, which reads its events from
  the head through it.
- **It moves on with the head**: it reads only the rows between the position it keeps and the new one, by the primary
  key, with the resets and switches between them.
- **It is read again from the reset** when the forgetting changes (a revert that forgets more), and for a position
  behind the one it keeps (memory's head is ahead of postgres's for a second after each sweep). This read is not in
  `PostgresReplay`'s line: a few seconds, 1.6 MB kept ([Cost](#cost)), and the 24 hours wait on it 2 minutes at most.
- **A failed read keeps what was kept**: it moves a copy on, and keeps the copy only when the read ends well.

## The caches

**What the reverts forgot is named by `forgetting.Forgetting`** (`planetv1controller/forgetting`): the count in
`ledger_forgetting`, which names no caller. The flush raises it by one when it writes a mark or raises one, in the
transaction that writes the mark and the `forgotten` column of its events (see [Durability](durability.md)). A revert
that forgets nothing more (a mark at or below the one kept) leaves it, and so does the head passing a mark: the mark
leaves, but the rows keep `forgotten`, so no map changes.

**Until 2026-11-30 it was a hash of the live marks**, and the head passing a mark, 72 hours after its revert, changed it.
On 2026-11-29 the marks of the reverts of 2026-11-26 left with the head (16:37 to 16:49 and 19:42 to 20:03 UTC), and
every season part the gamemaster kept was stale. At 20:16 two players opened the season replays: the four parts
(seasons 0 and 1, each with its finale) were built again at once, each a read of the whole ledger. The backend grew by
about 1 GB on the 4 GB box, postgres lost its page cache, the box swapped, and no click got through from 20:26 to 20:37.
Each part hit its 10 minutes, nothing was kept, and a second wave started at 20:39. The same came smaller at 13:07 (3
parts, after a deploy) and 17:31 (2 parts). The next day a part was built again only after a revert, and planet read
its whole ledger for one caller at a time (see [Inside the planet module](planet-module.md)). Since the snapshots
(2026-11-30) no revert reaches an ended season, and each part is built once (see [The
gamemaster](gamemaster.md#an-ended-seasons-replay)): `GetMapHistory` has no `kept` any more.

- **`GetRecentMapHistory` keeps its answer by step and forgetting**: a revert builds the step again at the next call.
- **The erasure before the head is kept by forgetting** ([above](#the-erasure-before-the-head)): a revert reads it again
  from the reset at the next call of either rewind.
- Both read the forgetting before the history, so a revert during a build makes the next call build again.

## Told to the other modules

**Each event a revert forgets is told as `planet.v1.TakesForgotten`** (built 2026-11-30): the takes of one ledger event, by
the flag that took them and the flag each tile wore before, its account and its position. Progression takes them off
its takes by country (see [Progression](progression.md#takes-by-country)). Until then no module heard a revert: the stats, the
standings and the missions still count a reverted take, and only the readers of the ledger above skipped it.

- **The ledger is its outbox, as for `TilesTaken`.** The flush that writes a mark sets `forgotten` on its events and
  records each event it newly forgets in `planet.ledger_forgotten_untold`, in the same statement and transaction: an
  event forgotten already, by a revert before, is not recorded again. `relay_forgotten_usecase` (its own runner,
  `planet-forgotten-relay`, on the ledger relay's tick) reads up to 1,000 of them by position, decodes each row
  (`ledger.EventOf`), tells the ones with a take a player made (`Taking.Credited`, the rule `TilesTaken` tells by), and
  deletes the positions it read. A crash between the send and the delete tells them again: each fact names its event.
  A row that does not decode fails the batch, logged at Error each tick, rather than lose it.
- **One fact per event, never split**: an enclose of a continent forgotten is a few hundred previous owners, never a
  tile each.
- **A revert forgets only the current season's events** (since 2026-11-30): an account's since the last reset, on
  every board, and a scope's since the later of the reset and the ledger's head. So no fact names a take of an ended
  season, and progression's takes by country of a reverted account lose the current season's takes alone. Before, a
  revert by account forgot its events of every season: those rows stay forgotten, and the snapshots of seasons 0 and 1
  were built as they were.
- **An event forgotten before the deploy that told them is never told**: progression's backfill reads them from the ledger (see
  [Progression](progression.md#the-backfill-of-the-takes-by-country)). An anonymized take (a deleted account's) names no account, and is told
  to nobody.

## What is left

- **The posts already made.** A clip posted before the revert is on TikTok and YouTube: take it down by hand.
- **A browser's copy**: `GetRecentMapHistory` up to its step, half an hour.
- **A revert by scope** reaches the last 72 hours alone: revert a vandal by its account.
- **A caller reverted in two seasons keeps one mark, the later**: for the 72 hours after a reset, memory shows
  `FindPlayers` and `TopPlayers` its takes of the ended season that the earlier revert forgot. The rows keep
  `forgotten`, so every history and replay still erases them.
- **`FindPlayers` and `TopPlayers`** read memory's ledger from an empty erasure at its head: a take back to what was
  under a drawing forgotten before the head counts as a take. They draw no map.
- **A swastika nobody reverted**: the vandal squad flags what it sees, and the operator reverts its painter.
- **A reset after a forgotten bomb** that left a tile blank, retaken after the reset, reads it taken from what was under
  the paint before the reset: a flag, never the drawing.

## Cost

The 24 hours read the ledger from the head (72 hours, about 470,000 rows) and no longer from the window's start, to see
through a drawing older than the window: about three times the rows sent, once per step. Not measured on production.
An event the erasure reads costs three more walks of it while a forgotten paint is not painted over, and none
otherwise.

**The erasure before the head** (measured 2026-11-23, laptop): a synthetic season of 3.5 million takes over 22 days
(Season 1 since its reset on 1 Nov, at production's ~157,000 rows a day), 1 in 100 forgotten, the head 470,000 rows from
the end. The first read, 3,030,000 rows, took 3.6 s warm and 10 to 15 s cold. Postgres read them in 1.9 s by the
primary key; the rest is the rows sent to the backend. It kept 1.6 MB. The next read, 5 minutes on (550 rows), took 4 to
16 ms. The first read comes at the first call after a boot, and again after each revert. Not measured on production's
box (2 vCPUs).

## Deploy

One backend deploy. No migration and no rebuild of stored frames: no frame is stored. Each history is built at its
next read; `/archive`'s from the boot on, as after every deploy. The frontend and the backoffice only regenerated
`planet/v1/internal` bindings, which they do not call.

**The revert of the whole season** (2026-11-23): one backend deploy, no migration. The frontend and the backoffice
regenerated `planet/v1/admin` bindings for `RevertPlayer`'s description, which the connector reads too.

**The erasure before the head** (2026-11-23): one backend deploy, no migration and no wire change. The first call of
either rewind after the boot reads the season once.

**The shields** (2026-11-24): one backend deploy, no migration. `RevertPlayerResponse.shields` is a new field: the
frontend regenerated its `planet/v1/admin` bindings, and the backoffice too, whose Revert tool shows it in the dry
run.

**A revert stops at the current season** (2026-11-30): migration `20261130132626_forgotten_from` (the marks'
`from_position`, 0 for the marks already kept, which forgot from the start), one backend deploy with the gamemaster's
snapshots (see [The gamemaster](gamemaster.md#an-ended-seasons-replay)).

**The forgotten events told** (built 2026-11-30): migration `20261130100126_ledger_forgotten_untold`, one backend deploy;
progression's `BackfillTakesByCountry` after it. The frontend and the backoffice regenerated `planet/v1` bindings they
do not call.

## Production's rows

Done on 2026-11-23, 14:54 to 15:27 UTC, through the connector, 25 accounts, each first dry, the owner's OK on the
counts, then run: 5,109 tiles given back on the live map.

- **The 16 accounts reverted since the season's reset, run again**: 4,454 tiles (1,760 in Cameroon, 1,533 of the
  Irish land in the US, 1,161 elsewhere). The other 12 held nothing more, and each run forgot what a revert before
  #731 never marked.
- **The four alts of 6 Nov's revert by address, by their accounts**: 455 tiles, all of one alt.
- **The painters of the swastikas the season's history still showed**: a scan of every hourly frame with the vandal
  squad's reading found seven, on `earth-1` from 2 to 8 Nov, painted by six accounts nobody had reverted (one had been,
  before #731). Four more readings were players painting one over, in the flag of the land around, which shows
  nothing. 200 tiles; the other five painters held none.

**Checked after**: a fresh `GetMapHistory` equals the live map (`planet.tiles`) on every tile but the ones played after
it was read, and the same scan finds no swastika in any frame. A revert inside a `GetReplay` window is no event, so the
replay rewinds across it wrong: 145 Cameroon tiles a Swedish fortify crossed opened on Sweden in the replay of 15:27.

**A revert reads the whole season** (about 70 seconds at 1.2 million events, with the box busy): the connector answers
"not responding" after about a minute while the server goes on. Read the `admin player revert` line in journald before
running one again; one run twice gives back nothing more.

## Tests

`ledger/erasure_test.go` (a take from the paint, a take back to what was under, a strike, a shield and a fortify, a
tile given back or reset, a paint painted twice, a bomb and an enclosure, a wipe and another stage), `history_test.go`
and `rewind_test.go` (a drawing in no frame and no hit, one reverted before a switch of board not carried over), `revert_player_usecase` (the paint never back on the live map),
`replay_usecase` (the replay of a drawing painted over), the postgres suites of `history_query`, `recent_history_query`
(the drawing before the day, the step built again after a revert), `changes_query` and `forgetting`.

A revert stops at the current season: `revert_player_usecase`'s (an account's take of an ended season never forgotten,
dry or not), `world_replay`'s (a revert reads from the last reset, and answers the positions it read),
`postgres_ledger_store`'s (a mark forgets and tells nothing before the season it was read from, and its span reads
back) and memory's (a mark hides nothing before it).

The revert of the whole season's: `ledger/undoing_test.go` (two scopes on one flag, a bomber, a bomb of another scope, a
run back to where it started, an account across scopes, an arena's take, a revert run again, a reverted player's paint
under the caller's, a take carried over a switch of board, a reset), and `revert_player_usecase`'s (the batches, a
dry run, the interleaving, an interrupted run, an account, a bomb, an arena, a switch of board, a revert run again).
`history_query`'s postgres suite reads through `world_replay`.

The erasure before the head: `world_replay`'s postgres suite (what a revert forgot before a position; moved on with no
row read twice; read again after a revert and for a position behind; a reset and a switch of board; the primary key),
memory's `ReplayThrough`, `rewind_test.go` (a rewind from an erasure), and `replay_usecase` and `recent_history_query`
(a drawing forgotten before the head and painted over in the window opens on what was under it; a revert reads what it
forgot before the head again).

The shields: `ledger/undoing_test.go` (a tile struck and kept, struck bare and taken, the shields others placed and
struck since, a take by another flag, a take back by the flag struck, a live map that does not show what the ledger
wrote, a bomb's strike, a strike on a forgotten paint, a switch of board), `revert_player_usecase`'s (a dry run, the
run, and a run again that gives none twice), `inmemory_tile_storage`'s `restore_test.go` (the shields set under the
lock, told to the streams, tallied, flushed, and none twice).

The forgotten events told: `postgres_ledger_store`'s suite (each event a mark forgets waits to be told once, in order;
one forgotten already is not told again) and `relay_forgotten_usecase`'s (each event told once with its tiles by flag,
a bomb and a take of no account told to nobody, a failed send marks nothing, a row that does not decode holds its
batch); the e2e smoke test (a revert takes a take off the player's takes by country).
