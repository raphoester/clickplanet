# Inside the planet module: concepts, not layers

- **There is no `domain` package and no `adapters` package, on purpose.** Both name a layer, and a layer is the one
  thing every part of a module has in common, so a package with that name collects whatever does not fit elsewhere.
  `internal/planet/internal/` holds **one directory per concept of the game** (`clicks`, `ledger`, `charges`, `eras`,
  `placements`, …), and each concept holds its own layers.
- **A concept's root is its domain.** The use cases under `usecases/` load, call the root and persist. A rule that can
  be tested without a port belongs in the root.
- **An adapter lives under the concept whose port it implements**, named `<tech>_<thing>_<role>`
  (`inmemory_tile_storage`, `embedded_board`). A second adapter of the same port is a sibling directory, not a new
  layer.
- **A port with a contract suite pins what every adapter must do.** `clicks.TileStorageContractSuite` (behind the
  `testing` tag) is the behaviour of the tile map: a no-op publishes nothing, a restore is a compare-and-set, a shield
  placed while a claim decides waits for its write. An adapter's suite embeds it and adds only what is its own. A port
  with one adapter and no second one coming (`ledger.Storage`) has no suite.
- **The controller is the one exception to "one directory per concept"**: `planetv1controller/` serves every concept
  over one Connect service, and only maps the wire to the use cases. Its reads are queries beside their handlers (see
  [Reads are queries](queries.md)).
- **`clicks.Geography` is an alias for the immutable [terrain model](map-geography.md).** Planet selects
  the active board and owns its claims, locks, defences, temporary seats and visible totals.
- **[Occupation](void.md#binding-the-world-adapter) hides a claim and preserves its owner.** A controller
  proposes changes using `ReadOccupation` and `ApplyOccupation`. Clicks and bonuses validate targets and
  apply damage under the tile lock. No click calls the controller. An [independent fixture](../internal/planet/internal/clicks/inmemory_tile_storage/occupation_contract_test.go)
  exercises the contract without an organism.

## Use cases

- **One package per procedure, and each declares the ports it calls.** No shared `gateways.go`: a shared port file makes
  every dependency everyone's, and the click would compile against a map reader it never calls. A dependency added to
  one use case is invisible to the others. `inmemory_tile_storage` meets several of these ports at once, which is why
  `module.go` hands it over several times.
- **`click_usecase` is the only use case with an interface (`IUseCase`)**, because the click chain decorates it. From
  the inside out: `occupation_click`, `spread_click`, `enclose_click`, `prom_click`, `throttle_click`, `reach_click`, `occupation_click.Guard`, `allegiance_click`,
  `refusal_click`, `try_click`. A concern is a wrapper and not a line inside the rule, so a process that does not want
  it leaves it out and the rule does not change.
- A world occupation may supply a price and a shared allowance for adjacent placements. Planet
  owns [temporary support](allegiance.md#temporary-support-for-an-occupation), payment, site validation
  and the ordered impact log. The occupying module owns growth policy and interprets those impacts.
- **`try_click` is outside every gate**, so a try that the refusal, the allegiance or the throttle stopped is told too
  (`ClickTried.outcome`), with the bank the click left (`dry`). It changes nothing and refuses nothing. A gate inside the
  chain would have to tell its own refusals, and three gates would tell one try.

## The ledger's reads

- **A job must never build a large answer in the game process.** Read a cursor or a page at a time and send
  bounded batches. Assemble the file on the runner. The game, postgres and Redis share a small host. Keeping
  scenes, protobuf messages and the encoded response together pushed live match data into swap. During a clips
  fetch, unrelated inputs stalled for hundreds of milliseconds. Waiting for quiet helps, but another clash can
  start during the read.
- **The clip streams each make one pass.** `StreamReplay` walks the immutable views of the retained ledger outside
  the ledger lock. It sends events as it goes, then the opening map, because rewinding a tile needs the first change
  after the start, even one past the end. `StreamMapHistory` walks postgres in position order, sending each frame
  before advancing to the next. It keeps the board state, the previous frame time and the hit counts per era and
  tile. Its last message carries the sorted hits and eras. See [The clips job](clips-job.md).
- **Memory keeps 72 hours of the ledger; postgres's `ledger_events` keeps every event**, and only blanks an event's
  address past the retention. A read of older history reads postgres.
- **`GetMapHistory` replays from the last map reset at or before `since`.** The map is blank at a reset, so what came
  before it changes nothing, and a season's history reads that season's events alone.
- **The whole ledger is read for one caller at a time** (`world_replay.PostgresReplay.Replay`). History reads
  (the gamemaster's season parts and the clips) and reverts wait in one line. Four concurrent reads of a season
  once stopped the clicks in production. A read has 10 minutes from its turn, so
  the reads ahead of it spend none of its time; a caller that leaves the line reads nothing.
- **History reads a range of positions on the primary key.** Positions follow time to a few milliseconds. The
  lookups allow one minute before the blank map and one after the requested end. Go checks the exact reset time
  and stops at the end of the window. Closing rows early still drains the result, so the upper bound matters even
  when the reader stops early. A revert reads to the live end.
- **Keep the time check out of the replay SQL.** With both time and position predicates, Postgres underestimated
  how many events matched and chose a parallel scan and sort of the ledger. `world_replay/plan_test.go` checks
  the plan and the number of rows a one-hour history actually reads. Only a revert needs the caller's account and
  network scope. History and erasure reads leave both out. Ordinary captures reuse the same
  `Erasure.PlainTake` check as the loss recap. Forgotten paint and bonuses still go through the full replay.
- **Every reader skips the events a revert forgot**, as memory replays none of them. So the holder card of a tile a
  revert gave back names the take it went back to. See [A revert erases the takes it forgot](revert-erasure.md).
- **A take with no account still holds its tile**: a deleted account's takes keep their flag and time, and the client
  shows a deleted account.
- **Every reader reads the map that plays, from each event's `map` and `board` columns**, never from times: see
  [Boards and eras](boards-and-eras.md#readers) and [Arena battles](arenas.md#the-ledgers-readers).
