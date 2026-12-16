# Minigames (`internal/minigames/`)

**The plane match, the loop match and Flag Chase each play over one province.** The server runs the simulation.
The page sends what the player pressed and draws what it hears. See also the
frontend's [Minigames](../../frontend/docs/minigames.md).

## The contract

- **A minigame is a Go interface (`minigame.Minigame`): `Play(ctx, Setup)` runs one match to its end and returns a
  strict ranking of its teams.** The caller (the practice room or a clash) seats the players, the minigame plays
  them. Each game implements the same contract.
- **A clash that pays by rank must never split a pot.** Plane and loop rank by land held at the end, then kills,
  then fewer deaths. Flag Chase ranks by possession, longest run and interceptions. Each game uses the match seed
  to break any remaining tie.
- **No forfeit: a match ends only at its time**, the owner's rule ("let's not punish bad connections"). A pilot whose
  page goes silent keeps the seat, and the plane flies on with its last command. The page can come back at any time
  before the end by reopening `ListenForEvents`. The match snapshot's `heard` is the latest sequence the server
  accepted, including queued commands. Number the next command above it. A tick's `ack` is the last sequence played.
- **Logging lives in decorators.** `log_minigame` logs the match and `log_reports` logs each accepted pilot report.

## In memory, records in postgres

- **A running match lives in the process's memory only**, as Country Clicker's matches do. A tick (1/30 s) is too
  often for a database, and a match lasts two minutes.
- **A restart ends every running match.** The match is lost, not resumed: its ranking is never written. The page sees
  its stream come back with no match and says the match ended (see the frontend's doc).
- **The result is the record (`records`, the module's own schema)**: one row per match with its teams and ranking.
  Nothing else is kept.
- **A played result is never dropped while the process runs.** A booked match's write that fails is made again, the
  wait doubling up to a minute, until it lands; meanwhile the result answers `GetMatch` from memory, and the players
  are free. Only a restart in that window loses it, as it loses a running match. Without this, one failed write
  cancelled a clash that was played.

## The wire

- **One server stream (`ListenForEvents`) carries the room, the match start, every tick and the end**, in one envelope
  with heartbeats, as every other stream (see [Live streams](live-streams.md)). A tick is told only to its match's
  pilots.
- **Inputs go up by unary calls** (`SendInputs`, `SendLoopInputs` or `SendFlagInputs`). Connect on the browser has
  no client stream.
  The page sends its 30 commands a second as one call every 66 ms, without waiting for the calls before it (as a
  click is sent), so the commands come at the same pace at any lag. The numbers keep the order: the server plays a
  command only above the last it played.
- **An input call never waits for a tick's fan-out** (Flag Chase). `SendFlagInputs` takes the match's lock, and the
  hub's lock is shared by every match and every stream. A tick steps and copies its state under the match's lock,
  lets go of it, then tells the watchers and every pilot under one hold of the hub's lock (`Hub.Fan`); a second lock
  (`out`) keeps the end after the last tick. When the tick told each pilot under the match's lock, a load test on a
  busy CPU had input calls wait up to 1.1 s on it. The plane and loop ticks still tell under their match's lock.
  `MINIGAMES_MEASURE=1 TestMeasureInputStalls` measures input calls and tick lateness under load.
- **Joining, leaving, sending inputs and opening `ListenForEvents` need a signed-in player** (`caller.PilotOf`).
  A guest with a session can use `WatchMatch`.
- **A rate limit per account sits after the session check** (`minigamesv1controller.NewLimitInterceptor`, as the
  flags' upload limit). All three input procedures share about 20 calls a second (burst 10). Join and leave share
  about 1 a second (burst 3) with match reports.
  A refusal is `ResourceExhausted`. The page sends 15 a second; the burst covers a phone that sends late calls at once.
- **Existing message fields keep their numbers.** Clients that predate Flag Chase can skip its match and tick
  events as unknown fields. The plane and loop messages retain their existing formats.
- **A match that stops before its end tells its pilots `MatchCalledOff`**, never `MatchOver`: its clash was cancelled,
  the server stopped, or the match panicked. It counts for nothing.
- **The largest clash fits a weak phone link.** A 4-country 5v5 (20 pilots, about 38,600 cells) sends each pilot a
  156 KB `MatchStarted`, then about 73 KB/s (590 kbit/s) of ticks, every plane in every tick. The hub closes a listener
  90 events (3 s) behind; the page then reconnects and gets the match as it is. A 1 Mbit/s link with a 1.5 s stall
  keeps its stream to the end (`TestAPhoneOnASlowLinkKeepsItsStreamThroughA5v5`), so a normal 4G link (5 Mbit/s and
  more) is far from the limit. Measure again with `MINIGAMES_MEASURE=1` before a match grows.

## Match lag

Match the pilot lines to `a minigame ended` by `match`. The latter records how late this game's
ticks started against their deadlines, in ms (`tick_late_max_ms` and `ticks_late_over_10_ms`).
Compare those with gaps at the page to separate server delays from network and drawing stalls.

`ReportMatchStats` accepts a signed-in pilot's first valid report during a booked match or
within one minute of its end. The booking keeps unreported seats in memory only. It supplies
the game and flag. `network_country` is the two-letter Cloudflare country, blank if unknown.
No account, name or address goes in the report line. The bounded numbers are diagnostic only.

Each pilot reports input RTT p50/p95, tick gaps p50/p95/max and counts over 100/250 ms,
correction count and p50/p95/max tiles, knock count, extrapolated and frozen frame shares, FPS p50/p5,
frames over 50 ms, elapsed and hidden seconds, and touch or mouse. Hidden time is excluded
from lag measurements. In Flag Chase each tick that starts or extends the reporting pilot's
spin counts once in `knocks`. Its throw is excluded from `corrections` and the size distribution.
The server bounds each count at 9,000 and checks that the median, p95 and maximum are
nonnegative and ordered. Older clients omit `knocks` and `correction_p50_tiles`. Both default
to zero, and their correction distribution can include throws.

```sh
journalctl CONTAINER_TAG=cp-backend -o cat | grep -E 'a minigame (pilot reported|ended)'
```

## Watching a match (`WatchMatch`)

- **Anyone with a session watches a running match by its id, a guest too, except its own pilots** (they fly it:
  `FailedPrecondition`). A clash's match id is the clash's id, so the clashes give the page nothing new. The stream
  sends a heartbeat, the current `PlaneMatch`, `LoopMatch` or `FlagMatch` with `watching` set, each tick, then
  `MatchOver` or `MatchCalledOff`, and closes. A match not running here is `NotFound`. A watcher has no seat and
  cannot send inputs.
- **A frame is encoded once for every watcher** (`live.Frame`, `minigamemessage.Shared`): the first stream that sends
  it marshals the tick, and every stream then sends the same bytes, held as the message's unknown fields. A watcher's
  stream builds and encodes nothing of its own; a pilot's stream encodes its own tick, which carries its own `ack`.
  This holds because the page reads binary protobuf (`useBinaryFormat`) and does not ask Connect for compression:
  JSON would drop unknown fields, and compression would run once per stream. So a JSON call of `WatchMatch` is
  refused (`InvalidArgument`, `ErrJSON`) and never gets empty frames.
- **The watchers live in the hub by match** (`Hub.Watch`, `Show`, `EndWatch`): the match shows each frame once, and
  a match's end, or its call-off, closes every watch of it. A watcher a whole backlog (3 s) behind is dropped, as a
  pilot's listener is; its page opens the watch again and gets the match as it is.
- **The pilots hear how many watch** in each tick's `watchers` field, read from the hub once a tick.
- **Caps and a rate limit, in the module's config** (`minigames.watch`): 50 watchers a match (`perMatch`), 200 on the
  server (`total`), both `ResourceExhausted` with the reason in the message; and the watches an account or an address
  (its /64) opens, about 1 a second with a burst of 5 (`opens`), in `NewLimitInterceptor` as the other limits. A
  reconnect is a new watch, so the burst covers a few drops.
- **What one caller holds at once is capped too, or one address fills the server's 200 in minutes.** An address (an
  IPv4 address or an IPv6 /64, `cpipscope`) holds 3 watches (`perAddress`); a fourth is refused, `ResourceExhausted`.
  An account holds 1 (`perAccount`), but its newest watch ends its oldest rather than being refused: a page that
  reopens after a network change would otherwise be refused by its own old stream, which the server holds until a
  send fails, a minute or more. The ended stream gets `Aborted` (`ErrReplaced`), which the page shows and does not
  reopen, so two tabs of one account do not take the watch from each other in a loop.
- **The measure** (`MINIGAMES_MEASURE=1`, `TestMeasureWatchersOfAFourCountryFiveAFiveMatch`): a 4-country 5v5 on a
  real Connect server over HTTP, its streams read by another process so the CPU counted is the server's alone, on the
  owner's 12-core Mac. The match alone takes about 1.7% of a core and its 20 pilots' streams 0.13% each. A watcher
  reads the same bytes a second as a pilot at the same moment, 75 to 90 KB/s as the match fills with shots, and
  costs 0.06 to 0.09% of a core: 50 watchers add about 3% of a core. The server's limit is its bandwidth, not its
  CPU: 200 watchers send about 18 MB/s (144 Mbit/s) for the 2 minutes of a match. Measure again before raising a cap.

## Inputs: one buffer per pilot (`inputs`)

- **Players come from everywhere: a round trip of 40 to 250 ms, ±30 ms of jitter, lost calls and stalls of a few
  hundred ms.** The page predicts its own pilot tick for tick from the last server state with its unacknowledged
  commands replayed. Any tick the server plays without the pilot's command shifts that timeline, and the page snaps
  back. Playing one command a tick and draining a backlog in one tick did this at every stall and every lost call, and
  Flag Chase's page, which replayed at most 9 commands, snapped 0.35 tile on every tick at 250 ms. The owner, 30 to 50
  ms from the server, called Flag Chase "basically unplayable".
- **Each command is played on its own step of its pilot, in all three games** (`inputs.Buffer`). When a pilot's queue is
  empty the server holds it (`Freeze`: it does not move that tick) and owes it the tick. When the late commands come,
  it plays one extra step of that pilot alone a tick (`Advance`) until it owes nothing. So a late command still lands on
  its own step, and the pilot's path is the one its page predicted. Rivals see the pilot pause, then catch up.
- **A hold lasts at most 15 ticks in a row (0.5 s), and only while the pilot's page has called within 1 s.** A 300 ms
  stall plus jitter fits; a page that is gone flies on with its last command, as before (no forfeit). The round's
  start counts as heard: a pilot waits for its first command rather than flying the round trip without it.
- **The buffer adapts to each link.** It keeps a depth of 0 to 5 commands: two starved ticks in a window of 60 add one,
  a window where 2 always waited removes one. It catches up only above that depth, or above depth + 2, so a jittery link
  stops alternating holds and catch-ups.
- **A lost call's commands are played with the heading before them** (a gap of at most 3 numbers): the server keeps the
  pilot's timeline instead of skipping a step. A larger gap is another tab taking over, and is not filled.
- **A dead pilot does not catch up.** Its comeback is set on the server's clock, and the page replays one command per
  tick of that clock; a catch-up while dead moved the comeback to another command and corrected by tiles.
- **The queue keeps the newest 60 commands (2 s).** Past that the oldest are dropped; Flag Chase drops a plain steer
  before a bonus tap (`kind.Drop`).
- **Contacts, steals, cuts and knock-outs stay the server's**: the buffer changes only when a pilot's own step is played.
- **The match's end line (`a minigame ended`) tells how each pilot's link fared** (`lag`, by country, in seat order):
  `late` (ticks held for a late command), `missed` (ticks played without the pilot's command, past the hold or while
  silent) and `gap_ms` (the longest wait between two calls with commands). No account or address.
- **The measure** (`go test -tags testing -run OnALaggy -v ./internal/minigames/...`): each game flies one pilot over a
  simulated link (40, 150 and 250 ms, ±30 ms, 1% of calls lost, a 300 ms uplink stall every 10 s), the page's
  prediction played by the same Go sim on a clone of each tick's world. It counts jumps of the predicted pilot over 0.1
  tile when a tick comes, per minute. Before: Loop 51 to 68, Flag Chase 82 to 84 (every tick at 250 ms), the Plane 28
  to 35 (its 8-tick hold was spent by the start and never given back). After: Loop 1, Flag Chase 1 to 5, the Plane 0.
  What remains is the server's own news: a rival's knock-out, or a lost command at a wall turning the other way.

## The plane match (`planes`, `planematches`)

- **`planes` is the lab's simulation (`apps/battle-lab-plane` on its branch, round 5.1) ported to Go**, step for step,
  with its tests' numbers (forts, loops, bombs, pads, knock-out). A change to the feel changes `planes.DefaultRules`
  and those tests, never the page.
- **The server plays each command on its own step** ([Inputs](#inputs-one-buffer-per-pilot-inputs)) and judges shots
  at the time it was sent for (lag compensation by the command's `view`), as the lab did. The page predicts only its own plane.
- **Only the Loop command loops** (the page's Loop button, or Down or S on a keyboard). A steer, however sharp, turns
  at the turn rate. The lab looped on a steer past 120°, and new players looped without knowing why.
- **A steer made during a loop is flown when the loop ends**, on the server and on the page (the lab dropped it). The
  page draws a loop's end up to one tick before the command that ends it, so a thumb move in that gap was lost and the
  turn showed 2 to 5 frames late.
- **The ground comes from planet** (`planet.v1.InternalService/GetProvinceGround`, over loopback): a province's tiles on
  the board it names, resampled to the match's density. The match never reads planet's map: no tile is at stake.
- **Every country starts with the same number of cells, at most one apart** (`planes/split.go`). A match pays by rank
  and land ranks first, so the start must be fair: a plain k-means split gave Brokopondo 65/35, and each tested match
  ended in its start order. The split:
  - lays one seed per country on a ring round the ground's middle, along its long axis, so the parts meet there;
  - gives each cell to the seed fewest steps away over the ground less the seed's weight, and moves the weights until
    the counts match. A part is then one piece, even round a lake: the cells on a cell's way to its seed share its seed.
    Straight-line distance split parts across lakes and fjords;
  - moves the last cells across the borders, each one whose loss keeps its part in one piece, until no two parts are
    more than one cell apart;
  - tries three turns of the ring and keeps the one where most countries border each other, then the most compact;
  - draws which country takes which part from the match's seed, never from the seats. The practice duel splits the
    same way.
- **The shape decides the rest.** Ground the match's density cuts off (an island) goes whole to the nearest part, so
  that country holds two pieces. On a long province (Sakhalin, Debub) three or four countries form a chain: compact
  parts cannot all touch. Every country touches the ground's edge: none is shut in. The tests run on 13 real `earth-2`
  provinces in `planes/testdata` (long, with lakes, fjords and islands), copied once from planet's answer, at 2 to 4
  countries of 1 to 5 pilots. `MINIGAMES_MEASURE=1` flies pilots that play to win through whole matches and logs how
  much land changes hands.
- **Each match runs its own goroutine**; planet's click path shares no lock with it. One match costs under a percent
  of a core (see the measure test in `minigamemessage`).

## The loop match (`loops`, `loopmatches`)

- **`loops` is the loop lab's simulation (`apps/battle-lab-loop` on its branch, round 5.1) ported to Go, without its
  bots**: leave your land and your head lays a trail; come back and the trail and all it closes in are yours; a head
  that enters a rival's open trail cuts it. The numbers are the lab's: 10.5 tiles a second, 2.33 radians a second of
  turn for each tile a second, 1,600 tiles a pilot, 2-minute rounds, a 2 s comeback, a home disk of 5.6 tiles, a head
  may cross its last 3 trail tiles. A change to the feel changes `loops.DefaultRules` and the tests, never the page.
- **The page mirrors the sim tick for tick to predict its own pilot**, as the plane's `dogfight.ts` does: one step of
  1/30 s per tick, sub-steps of 0.1 tile, and every rule in plain arrays over the tiles. The lab's TypeScript is the
  same math. The server's state wins: a float that differs between Go and JavaScript costs a correction, never a
  different capture.
- **A head that meets the edge (or a lake's shore) slides along it, and keeps turning the way it first turned**:
  at the first meeting it takes the free heading nearest its aim, in steps of 0.13 radians either way, preferring one
  with ground 1.2 tiles ahead, and remembers that way. While it remembers, each meeting takes the first free heading
  turning that way. It forgets when its heading comes within a tick's turn of its aim, or when its aim pulls it that
  same way. Choosing the nearest heading at each meeting froze a head aimed into a concave corner, which turned left
  and right in turn; now it follows the wall out. The page's predictor mirrors this rule, and each tick sends the way
  each head remembers (`LoopPilotState.side`), so a replay of unacked commands turns the same way.
- **A capture floods from the province's outer edge**: every tile the edge cannot reach without crossing the team's
  land or a teammate's trail is taken. A lake's shore is no edge, so a loop round a lake takes its shore. Ground the
  match's density cuts off (an island) stays in the match, never reached, never taken; homes are on the largest piece.
- **A capture is one event (`LoopCapture`) with every tile it took**, never a message per tile. So are a cut's lost
  tiles (`LoopCut`) and a comeback's home (`LoopRespawn`). A tick carries each pilot's new trail tiles only; the match's
  start carries the owners and every open trail, so a page that opens mid-match draws the match as it is.
- **A cut costs the cut pilot the land it took outside its team's home**, the lab's paper.io rule. In a team of one
  that is all its land outside home, as in the lab. In a team, a cut never costs what a teammate took: one careless
  pilot must not wipe a team of five. The comeback retakes the whole home disk, even tiles a rival took meanwhile (not
  a trail on it).
- **A team shares its land and its home**: one disk per country, 5.6 tiles times the square root of its pilots, so a
  team's home holds about 100 tiles a pilot, as the lab's. Teammates never cut each other: a head passes a teammate's
  trail without laying its own on it. A rival whose head or trail a loop closes in is cut.
- **Homes sit as the lab's do** (as far apart as a honeycomb of each team's share of the land, deep enough inside the
  edge for the disk), and **the seed draws which country takes which home**, never the seats. The lab gave its human
  the roomiest.
- **The ranking is the land held at the end, then cuts made, then fewer cuts taken, then the seed**, as the plane's:
  cuts are the loop's other skill, and a team cut less lost less. Land is a count of tiles: every team plays the same
  tiles, so it ranks as the share does.
- **The grid is the plane's** (`planes.NewGround` over planet's `GetProvinceGround`): north up, not turned to the
  world lattice as the lab's, so the page draws both games' ground with one code.
- **Inputs are a heading** (`SendLoopInputs`, the same rate limit as `SendInputs`): one command a tick, at most 16 a
  call, each played on its own step ([Inputs](#inputs-one-buffer-per-pilot-inputs)). No shot to aim, so no judging in the
  past. Commands sent in the intro wait in the queue for time 0, and an empty call is accepted: the page times empty calls in the intro to
  start its pilot early by the round trip (the page's [Loop battle](../../frontend/docs/loop-battle.md)).

## Flag Chase (`flags`, `flagmatches`)

The [four-pilot replay](../../frontend/docs/minigames.md#replay-a-four-pilot-match) uses the
match's input buffers and protobuf stream. On a catch-up tick, both steering steps check
the same match time for spin and bonus deadlines. A held pilot skips movement while the
match clock advances. The server settles contacts, handoffs and ribbon growth once per
tick, then sets the boost for the following movement. The page needs the moving hook
and the trimmed trail to predict that boost.

- **The server runs one step every 1/30 s.** The 2.2 s countdown ends with a tick at zero. Only positive ticks
  advance the aircraft, possession and ribbon. The default round lasts 120 s, or 3,600 scoring ticks.
- **Each group of up to eight pilots adds one flag.** Rounds with up to eight pilots keep the central opening.
  At 9 and 17 pilots a second and third race opens. The first hook starts in the deepest
  clearing. Each following site balances distance to the nearest hook against clearance from shore.
  The server distributes each country's pilots evenly across sites and seats each team in an arc.
  Pilots can change targets at any time. A pilot can carry only one flag and must wait until the next
  tick after losing it to claim another. A country can hold several flags at once.
- **A pilot sends a heading in radians and an optional `activate`** using `SendFlagInputs` and the same
  `LoopCommand` as Loop. Each call carries at most 16 commands. Non-finite headings and unknown pickup
  kinds invalidate the batch. The server ignores repeated or older sequence numbers and plays each
  command on its own step ([Inputs](#inputs-one-buffer-per-pilot-inputs)). At its 60 it drops a plain steer
  before a bonus tap, so the first activation of each kind survives a long gap. The tick acknowledges the last
  processed sequence even when a requested bonus was unavailable.
- **A `FlagMatch` supplies every ribbon, oldest point first**, at the start, on reconnect and when a watch opens.
  The first flag keeps the original `FlagState` fields and `FlagMatch.trail`. Additional flags keep their
  order in `FlagState.additional` with their own hook, carrier, grace deadline, streak, width, gust and trail.
  A `FlagTick` omits all trails. For each flag with a carrier on a positive tick, append its hook once
  and keep its newest `trail_count` points. A carrier of `-1` means that flag awaits pickup. Both streams
  subscribe before reading their snapshot and skip queued ticks already in it.
- **Contact works across the province**, including the neutral opening. Allies pass through each other. A
  knockout spins a pilot for 0.6 s with another 1.2 s of recovery. Overlapping rivals collide on the
  first tick when both are solid again, even if they never moved apart. A shield absorbs the entire
  uninterrupted contact while both pilots remain solid. Carriers are immune and pass through each other.
  An open hook takes precedence over its carrier's hull. An escort can still block a steal on that tick.
  The server resolves contacts once per tick across all flags. Any ribbon boosts a pilot carrying no flag.
- **Every pilot can stock all three pickups.** Each drop goes to the closest pilot who has room for that
  kind and is not spinning. Otherwise it stays until collected or replaced. Each pilot can hold two
  `gust_charges`, five `shield_charges` and three `fire_charges`. Stock survives knockouts and steals.
  Only collection changes `pickup_tick` and `pickup_kind`. Each flag has its own lightning drops.
  The shared shield and auto-fire waves rotate among active carriers and resolve before contacts.
- **One command can spend one charge before movement.** The match must be running, the pilot must
  have finished spinning and the same effect must be inactive. Effects of different kinds can overlap.
  Their deadlines `gust_until`, `shield_until` and `fire_until` are exclusive and measured in match seconds.
  Carriers turn at 1.25 times the base rate. Lightning grants 1.55 times base speed and 1.6 times the turn
  rate for 1.2 s, replacing the ribbon boost. The legacy state-level `gust_until` mirrors the first flag's
  carrier. A shield absorbs one collision or shot within six seconds. A carrier spends it to block one
  otherwise successful steal, keeping that ring safe for another 0.6 s. Auto-fire lasts five seconds.
- **The server selects auto-fire targets.** Live shots travel in `FlagState.shots` and include the
  owner's pilot index and expiry in match seconds. The server checks immunity on launch and impact.
  Hits resolve before body contact and steals. A successful defensive knockout earns one interception.
  Carriers may fire and keep shots in flight after a steal. They are immune to incoming fire.
- **Scores follow team order.** Possession (`ticks`) sums one tick per flag held. The longest uninterrupted
  individual run (`best`) and each flag's current `streak` count 30 Hz ticks. A defensive knockout earns
  a single interception regardless of how many flags the team holds. Divide durations by 30 for seconds.
  Match time, `safe_until` and `spin_until` are already in seconds. Rank by most possession, then
  longest run, then most interceptions, then the seed.
- **The existing standing fields carry the three ranking values** in `MatchOver`, `GetMatch` and the database.
  For a `flags` record, `tiles` holds possession ticks, `kills` holds best-run ticks and `deaths` holds the
  interception count. All three sort descending. The recorded place preserves the seed's tie-break.
- **The live result includes each best ribbon** in `Standing.flag_trail`. Capture the last scored tick
  before a steal, or the final tick of an unbroken run. A spectator who joined late gets the same paths.
  The historical record keeps only the ranking and scores.
- **The playable ground is the largest connected piece.** The server sends only those cells and includes
  the wall-following direction in `FlagPilot.side` for prediction at narrow turns.

## Booked matches (`booked`)

- **Another module books a match by its id** (`minigames.v1.InternalService/PlayMatch`, today the
  [clashes](clashes.md)) and reads its end with `GetMatch`. A booking runs as the practice's matches do, in memory, so
  a restart loses it and `GetMatch` answers `NotFound`: the caller cancels. The ranking is read from the records once
  the match ended.
- **The booking names its game** (`PlayMatchRequest.game`, the `Game` enum of the practice), and `booked` runs it
  with that game's matches and records it under that game's kind. One `booked` covers all three games, so a player
  may sit in only one match that counts, whatever its game. A booking with no game
  is refused (`InvalidArgument`): playing the plane by default would fight another game than the one bet on.
- **Booking is idempotent by the match id**: a match running or recorded answers as booked. A player already in a
  booked match is refused (`FailedPrecondition`).
- **`StopMatch` stops a booked match** (a clash cancelled while it plays): its players are free at once, its pilots
  hear `MatchCalledOff`, and it is never recorded, so `GetMatch` then answers `NotFound`. A match not running here
  changes nothing. Without it, a cancelled clash's match flew on to a Victory that gave nothing, and kept its players
  booked: their next clash was refused and cancelled.
- **A panic in a booked or a practice match is recovered**: the match ends as a failure (logged), its players are
  free, and its clash learns it is lost. It never takes the process down.
- **A booked match takes its players out of practice** (`Practice.Withdraw`): their seats are freed, and a practice
  match one of them flies stops, unrecorded and not logged as a failure. Practice must never void a match that
  counts. The booked match waits up to 5 s for those matches to stop before it starts.

## The practice room (`practice`)

- **The testers' entry, off by default** (`minigames.practice.enabled`; on on the droplet, where the owner tests the
  plane: anyone signed in who knows the page's address may fly). Two pilots, one country
  each, start a match `startDelay` (5 s) later over one fixed province (`board`, `province`). No clash, no bets, no
  tiles at stake.
- **Two seats only, one per country**: practice is a duel. A third pilot is refused (`ResourceExhausted`), and so is
  a second pilot for a country already seated (`AlreadyExists`). The plane match itself plays teams: a clash books up
  to four countries of five pilots, and the page draws them.
- **One switch opens three rooms.** Plane, Loop and Flag Chase each offer a duel on the same province.
  `JoinPractice` and `LeavePractice` default to Plane when older pages omit `game`. The stream lists the three
  rooms in that order, each with its `game`.
- **A pilot holds at most one seat.** Changing rooms releases the other seats under the same locks, even if two
  joins arrive together. A pilot in any game gets `Aborted` on join. A booking reserves its pilots before it
  withdraws them from practice, closing the gap while the match fetches its ground.
- **A seat's country is a flag planet lets players play now** (`InvalidArgument` if not). The pilot still chooses it.
  Planet owns that rule, so the room asks it at each join (`GetFlagPlayable`) and keeps no flag list of its own.
