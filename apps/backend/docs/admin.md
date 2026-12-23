# Operator tools (`AdminService`)

Each module's operator calls are its `AdminService`, in its `admin.proto`, served on two listeners.

## The two listeners

- **The console listener is loopback only, with no authentication: loopback is its whole protection.** A
  `httpServer.consoleBindAddress` that is not a loopback `host:port` refuses the boot. It is off the router Caddy
  forwards to on purpose: one Caddyfile edit would otherwise let anybody repaint the map. Scripts on the box and the
  jobs' ssh calls use it, and a call there carries no operator. For example, a board switch's dry run:

  ```
  docker compose exec backend wget -qO- --header 'Content-Type: application/json' \
    --post-data '{"map":"world","board":"earth-2","dryRun":true}' http://127.0.0.1:8081/planet.v1.AdminService/SwitchBoard
  ```

  See `deploy/vps/README.md`, "Operator tools", and the runbook in [Boards](../../../docs/boards.md).
- **The admin listener serves every admin route again, behind the gate**, for the admin page and the connector. Caddy
  reaches it on the Docker network and sends it `/<package>.v1.AdminService/*`. An admin listener with no gate refuses
  the boot: the admin services have no authentication of their own.
- **The gate is auth's, and `cmd/api` builds it** (`auth.NewAdminGate`), since it runs outside every module: it asks auth
  who calls over the internal listener, as another module would. `cpbootstrap` knows nothing of what the gate checks.
  - **The admin page's origin alone**: any other `Origin`, or none, is refused before auth is asked. The `cp_admin`
    cookie is host-only on the API's domain, and travels from the admin page because both are one site.
  - **Then the operator**: auth's `GetOperator`, with the cookie. The flag is read on every call.
  - **A bearer token is the connector's**, judged by the token alone: see [Claude as a connector](connector.md).
  - **One `admin call` line per admitted call**, with the operator, the procedure, the request without free-text notes and the code.
    The audit
    decorators say what a call did; this line says who asked.
  - **Who called reaches the module** as `cpctx.Operator` (the account, and the app's name for a token: `Claude`), so the
    chat and player keep who made each mute, removal and rename.

**The [shop’s financial calls](shop.md#monthly-commerce) and [funnel](shop.md#shop-journeys) require an identified backoffice operator** even on the
console listener. The shop refuses calls without the operator account and calls made through a connected app.

## Void on the live map

`void.v1.AdminService.GetWorldVoid` reports the running event or the idle board. With `preview` it estimates the opening
for one to five `fronts` (default two). Each site can be automatic, an exact tile (`origin` or `spore`) or
a latitude and longitude in degrees (`originCoordinates` or `sporeCoordinates`). Use `extraSites` for fronts
three through five. A preview never reserves a tile. Check the actual tile centres, projected area and
existing claims before confirming.
`ControlWorldVoid` takes the board name, latest revision and one of `start`, `tune`, `pause`, `resume` or
`stop`. For `start`, copy `fronts`, `origin`, `spore` and the ordered `extraTiles` from the preview.
Only `start` and `tune` take a complete set of controls.

The [connector](connector.md) exposes the live controls as `void_get_world_void` and
`void_control_world_void`. The rehearsal uses `void_get_void_rehearsal` and `void_control_void_rehearsal`.

Every accepted order invalidates that revision. Ordinary pulses and strikes keep it until extinction.
A different board, server restart or competing order requires a fresh read. A timeout can follow a successful
order. Read [live status](../../backoffice/docs/ops.md#void-on-the-live-map) before trying again.
See [release and recovery](void.md#release-and-recovery) for the effect on players and scores.

## Void rehearsal

`void.v1.AdminService.GetVoidRehearsal` and `ControlVoidRehearsal` read and change the
[isolated room](void.md#shared-rehearsal) behind the [operator panel](../../backoffice/docs/ops.md#void-rehearsal).
Every command requires the last operator revision. Only a new order or terminal state changes that revision.
The invitation for a paused group is separate from the revision and grants no operator access.

## `GrantCharges`

- **The rules' caps hold**: each kind stops at the size the rule set in force gives it, and none of a kind the rules
  turn off is kept. The answer is what the account held before and after, so the operator sees what fit. It is the one
  way to give a charge no box draws.
- **An account id, never a scope**: a charge is an account's. Planet does not know which accounts exist, so an id nobody
  holds gets a row nobody reads.

## `GetReplay` and `StreamReplay`

The map at `since`, then every act on it until `until`, for the frontend's clip generator.

Use the [stream](planet-module.md#the-ledgers-reads) for a job. It sends up to 4,096 acts per message and
includes the opening, window, asides and eras in its last message. The unary call remains for older clients.

- **It names no player**: no scope and no account goes out, as on the live stream, since the clips' public files are
  made from it.
- **Each act is sent as the live stream sent it**: `planetmessage` encodes the stream and the replay alike.
- **It reads memory**, the ledger's last 72 hours: an older `since` opens at the oldest event kept.
- **It is the world's map, seen through the reverts**: an act on an arena's map is left out, a reverted take reads as if
  never played, and a window starts at a map reset or a switch of board. See [Arena battles](arenas.md),
  [A revert erases the takes it forgot](revert-erasure.md) and [The map reset](map-reset.md).

## `ArchiveLedger`

Moves the ledger's rows before a map reset to R2. **Call it only once the gamemaster kept the replay and the totals of
every season before the reset**: see [The ledger's archive](ledger-archive.md).

## `GetLedger`

Every change of the world's map the live stream showed in a window, and who made it. The admin page's home reads it
(see the backoffice's [The home page](../../backoffice/docs/home.md)); the same handler is planet's
`InternalService/GetLedger`, which the clips and the vandal squad read.

- **It answers a page at a time: 20,000 events at most, ending on a whole event.** On 2026-10-25 the admin page read 24
  hours in one call every minute (about 270,000 changes, 7 to 8 s and 100 MB or more each on the 1 GB droplet) until the
  box swapped and clicks took 300 to 600 ms. Paged, a call holds about 35 MB whatever the window.
- **The first page finds its starting position by binary search** (`postgres_ledger_positions.From`). The search allows
  a minute of timestamp reordering because a write takes its time before it acquires the ledger lock. The page checks
  the exact time window. Later pages start at the first unread position.
- **Keep the position and the ledger head as separate lower bounds.** Combining them with `GREATEST` hid the page
  position from the planner and made the vandal squad scan the full ledger twice a minute. The head stays in the
  page query so the privacy cutoff and the events share a snapshot. Postgres can read by primary key and unfold
  each event beside it (`LEFT JOIN LATERAL`), sorting only that event's changes. `plan_test.go` checks both pages.
- **The page runs with `jit` off** (`SET LOCAL`): its plan's cost made postgres compile it, 220 ms to run a query of 80.
- **A parity test runs every ledger kind through the store and the query**, so the SQL cannot drift from the stream. A
  new kind fails it until the SQL reads it.
- **It reads from the ledger's head on**: past it the address is blanked, so a change with no account would have nobody.
- **It leaves out every event a revert forgot**, so a clip's cast names nobody reverted.
- **`by` names an account, or for a change with no account its address** (`account:<id>` or `scope:<address>`), to
  compare, not to read. It names addresses, so it is an operator's read alone.
- **Plain messages, not columns of indexes, on purpose**: the contract reads as what it is. **The admin page asks for
  binary**: writing a page as JSON took the server 8 times as long.
- **A window of 72 hours at most**, the ledger's retention.

## Manual bans: `FindPlayers`, `TopPlayers`, `BanPlayer`, `UnbanPlayer`, `RevertPlayer`, `InspectPlayer`

For the patterns no watchdog catches but a person sees on the map. **A player is an account, or a scope** (`cpipscope`:
the address over IPv4, the /64 over IPv6) for takes made with no account. The ban, unban, revert and inspection take
one, never both.

**Planet finds and reverts; the antibot bans, unbans, warns and inspects.** With the antibot off, its service is absent
(`Unimplemented`).

### The ledger behind them

- **The ledger is a log of `ledger.Event`s, and only a kind's own file knows which kind it holds.** `kinds` is the only
  list of kinds, so a new kind is a type and one line there. `Load` refuses the boot on an entry that does not read back
  (`ErrUnknownKind`), so a rollback past a new kind is refused, not skipped.
- **Each act is one event**: a click that changed nothing is none, and a click planet refuses never reaches it. **A take
  by somebody else is one more take, not a replacement**: a bot painted over as fast as it paints is still in the ledger.
- **A bomb is one event**, which replays as a take with no country on each tile it cleared. So a revert undoes a bomb,
  and a bomb breaks the run of whoever it hit. It is never told as `TilesTaken`: `BombLanded` already says it.
- **`Tally` counts acts**: a click with a spread that took a neighbour is two takes, a strike or a shield is none, and a
  bomb is one take that holds nothing.
- **Memory is bounded twice; postgres is not**: 72 hours (`ledger.retention`) and 4M takes (`ledgerStorage.maxTakes`),
  the oldest dropped first, with one "the ledger is full" log. `FindPlayers` and `TopPlayers` read memory alone. A record
  never changes once written, so a replay reads without the lock. A `TopPlayers` over 4M takes takes about a second and
  never blocks a click.

### The tools

- **`FindPlayers` and `TopPlayers` show an account as one row across every scope it took from.** A phone on a mobile
  network gets a new address every few hours, and a row per scope filled the list with one player.
- **`TopPlayers` ranks by takes first, then by tiles held**: takes are what a painted-over bot cannot hide. Many takes and
  few tiles held is a player painted over as fast as it paints. No row carries a name: the admin page asks player's
  `GetPlayers`.
- **`BanPlayer` on an account bans the account alone**: a guest that sheds it with a new cookie is a second ban, on its
  scope, away. It follows the rule set in force's `bans.enforce`, and says so. **Its optional reason (500 characters) is
  kept with who banned** (the operator's account and client: Claude, the page or the console), and so is
  `UnbanPlayer`'s.
- **`ListBans` is the record of why**: every ban given and lifted on a scope, an account or both, newest first, with
  its cause (see [A ban is kept with its cause](antibot.md#a-ban-is-kept-with-its-cause)). Ask both keys of a player:
  a ban that reaches an account through its address is a row on the address.
- **Ban before reverting**: an unbanned player repaints behind the revert.
- **A known alt is banned for good, then reverted.** Ban it by its `account_id`, never its scope, for 100 years
  (`duration` `3155760000s`), then call `RevertPlayer` on the same account. The scope stays open: it is the main
  account's network too, and maybe a household's. Warn the main account (`WarnPlayer`); do not ban it.
- **`RevertPlayer` gives a tile back only while it still shows what the caller made of it**: a compare-and-set under the
  lock, so a tile retaken during the revert stays retaken. The rules and the readers: [A revert erases the takes it
  forgot](revert-erasure.md).
  - **It is paced**: a batch is a quarter of the stream's subscriber buffer, then 50 ms. Each tile is an update on every
    open stream, the clicks still arriving need the rest of the buffer, and a stream that overflows it is closed.
  - **Each tile goes back as an ordinary `TileUpdate`**, not a new event kind: open pages repaint with no frontend
    release, and the counts move so the toll prices the next click right.
  - **An account reaches every take since the season's reset, on every board; a scope only the last 72 hours**, since
    older takes keep no address.
  - **It stops at the current season**: an ended season never changes, since a change would break its scoring history,
    and its replay is a snapshot built once. Between a season's end and the next reset, the ended season is still the
    current one.
  - **It runs in the background, one at a time, and waits while an arena plays**: the call answers with an id at once,
    and `GetReverts` says how it ended (see [A revert runs in the background](revert-erasure.md#a-revert-runs-in-the-background-and-is-kept)).
  - **A reset, arena or board switch interrupts a revert**. Each batch and the final act of forgetting check the epoch
    under the same lock that protects map changes. The worker retries from the new map, keeping tiles already returned.
  - **The worker flushes the ledger before reading it** to include the latest takes. A real revert becomes `done`
    only after both the restored tiles and the ledger's forgotten marks have been flushed. This also keeps a second
    revert from bringing back paint the first erased. Once the final epoch check passes, a map switch saves the
    outgoing map itself. The worker can finish persistence without blocking the switch.
  - **A failed flush or result write retries only persistence** before another job starts. Shutdown allows ten seconds
    to finish pending writes or release a claim whose reply was lost. The map, ledger and result use separate
    transactions. A crash can leave partial effects, so at startup the single worker marks any job left running
    as `stopped`, even when an arena is open.
- **`UnbanPlayer` lifts the latest ban and forgets its offence**, so the next ban takes the step the lifted one took. **A
  ban that already ended is lifted too**: otherwise a false positive's ended ban kept its offence, one flag away from a
  week. **One call forgets one offence**: an older one still counts, since a scope may be shared. It lifts only the key
  it is given, so **a guest the jury banned needs two calls**, its account and its scope.
  - **It pardons the key for the evidence's retention (72 hours)**: the jury flags nothing on it until then. Without it,
    a rule that still read `certain` banned the caller again five minutes after the unban.
  - **It does not touch the evidence**: forgetting it would take a forget in each of the ten watchdogs. The cost: a rule
    that reads the same play the same way bans again, as a first offence, once the pardon ends. **Fix the rule** if it is
    the rule; `InspectPlayer` says which one.
  - **A pardoned caller convicts nobody**, not even the accounts it rotates with. An operator's `BanPlayer` still bans
    it: the pardon only holds off the jury.
- **`WarnPlayer` is the jury's warning given by hand** (see [A ring is warned before its ban](antibot.md)): once ever,
  never while the bans are not enforced, to the account named alone. A pardon does not stop it.
- **`InspectPlayer` says how close the antibot is to a caller**, which the ban log line cannot: that line is written only
  when a ban fires. It changes nothing. An account is read on the scope of its latest click. A watchdog that reads `clear`
  has no evidence: a watchdog words only the rule that tripped.
- **`GetCheatingCase` is what a cheating report froze**, read as numbers, and **`FreezeCheatingReports` freezes the
  reports filed before it existed**, dry run first (see [A cheating report freezes its
  evidence](antibot.md#a-cheating-report-freezes-its-evidence)). A case outlives the ledger: it is the only record of
  a ring older than 72 hours.
- **Every ban, unban, warning and revert is logged at Warn by its audit decorator**, failures and dry runs included: a
  revert's line is the only record that its tiles did not change hands through play.

## Permanent account moderation

The backoffice sends a reserved duration of 2147483647 seconds for a permanent ban or mute.
This fits the signed integer seconds in chat history and distinguishes permanent actions from defaults
and earlier 100-year bans. Both services store the last whole protobuf timestamp as the expiry, so the
same comparisons, outbox, restart recovery and manual lifts apply. A permanent mute always targets
only the account, even if its last message came from a shared address.
