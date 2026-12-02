# Operator tools (`AdminService`)

**A second router, on a loopback listener: the console.** `props.AdminRPC.Mount` is `props.RPC.Mount` for services an operator calls: same builder, same error net, but `cpbootstrap` serves them on `httpServer.consoleBindAddress` instead of the public router — logging middleware only, no CORS. Empty serves no admin listener; anything but a loopback `host:port` refuses the boot, both in `ServerConfig.Validate` and again in `Run`, and a port already taken refuses it too. They have no authentication, so loopback is their whole protection, and they are off the router Caddy forwards to on purpose: one Caddyfile edit would otherwise let anybody repaint the map. In production they are reached with `docker compose exec backend wget`; see `deploy/vps/README.md`, "Operator tools".

**The admin listener serves every admin service again, for the admin page.**
`httpServer.adminBindAddress` is not loopback (Caddy reaches it on the Docker network), so `cpbootstrap`
builds every admin route a second time behind `Options.AdminGate`: its middlewares around the router, its
interceptors inside the error net (`rpcRoutes.mountBehind`). `cpbootstrap` knows nothing of what the gate checks.
An address with an empty gate, or a gate holding a nil, refuses the boot: the admin services have no authentication
of their own. Empty serves no admin listener.

**The gate is auth's (`internal/auth/internal/admingate`), and `cmd/api` builds it** with `auth.NewAdminGate`,
from `auth.admin.origin` and the internal listener's address, since it runs outside the module: it asks auth
who calls over the internal listener, as another module would. No origin is no admin page, and so no gate; an
origin with auth off refuses the boot.

- **The admin page's origin alone** (`admission.Page`): a call whose `Origin` is another, or none, is
  `permission_denied` before anything is asked. Scripts on the box use the console listener. The router answers CORS
  for that origin alone, with credentials.
- **Then who calls**, but for the admin sign-in calls (`admission.Page.SignIn`: start, complete, sign out), which
  are made before a session exists: `admit_usecase` asks `auth.v1.InternalService/GetOperator` with the cookie
  (`rpc_operators`, 2s), and `guard` maps the answer: no session `unauthenticated`, anybody but an operator
  `permission_denied`. `log_admit` logs each refusal (`admin call refused`), with its origin and never the cookie.
- **A line per admitted call** (`log_calls`, inside the guard): `admin call` with the operator's account id, the
  procedure, the request as JSON and the code, reads included. The audit decorators say what a call did; this line
  says who asked it.
- **Who calls reaches the module that answers**: the guard puts it on the call's context as `cpctx.Operator` (the
  operator's account, and the app's name for a token's call: `Claude`), the one value of the gate a module reads. The
  chat and player keep it with what an operator did, in the moderation history (see [Chat](chat.md#the-moderation-history)).
  A call on the console listener passes no gate, and carries nobody.

Caddy sends `/<package>.v1.AdminService/*` on the API's domain to it, so `cp_admin`, which is host-only on that
domain, travels from the admin page, a page of the same site. A call with `Authorization: Bearer` is an app the
operator connected, judged by its token alone: see [Claude as a connector](connector.md).

The admin page is `apps/backoffice` (its [`CLAUDE.md`](../../backoffice/CLAUDE.md)). `planet.v1.AdminService` is the main one, in `proto/planet/v1/admin.proto`; `player.v1.AdminService` (`proto/player/v1/admin.proto`) has `RenamePlayer`, the username an operator gives, `ListRenames`, the renames made, and the reads that name players, `GetPlayers`, `SearchPlayers` and `GetPlayer`, the accounts holding an address, `SearchPlayersByEmail`, and who plays now, `GetRoster` — see [Player](player.md); `progression.v1.AdminService` (`proto/progression/v1/admin.proto`) has `ReconcileTitles`, `BackfillDaysPlayed`, the days played counted once from the ledger, `BackfillTakesByCountry`, the takes by country filled once from the ledger (see [The backfill of the takes by country](progression.md#the-backfill-of-the-takes-by-country)), `ReconcileLevels`, every linked account's level set again from its stats, `ForgiveMissedDay`, one UTC day an account missed counted on its streak and never as a day played (see [A forgiven day](progression.md#a-forgiven-day)), `GrantSeasonTop`, a season's Top 1, 2 or 3 given to one player (see [Season titles](season-titles.md#the-seasons-best-players)), `GrantFreezes`, streak freezes given to an account, and `GetRules` and `SaveRuleSet`, the most freezes an account may hold (see [Streak freezes](progression.md#streak-freezes)), and `GetProgress`, how far one account went — see [Progression](progression.md); `chat.v1.AdminService` (`proto/chat/v1/admin.proto`) has `Mute`, `Unmute`, `GetMute`, `RemoveMessage`, `GetMessage`, `ListMessages` and `ListModeration`, each mute, unmute and removal made, with its reason and who made it, and `SetRaidMode` and `GetRaidMode`, the guests' posts refused for a while — see [Mutes](chat.md#mutes), [Removals](chat.md#removals), [The moderation history](chat.md#the-moderation-history) and [Raid mode](chat.md#raid-mode); `support.v1.AdminService` (`proto/support/v1/admin.proto`) has `ListNotes`, `AnswerNote` and `CloseNote`, a note answered by email or closed with no answer, `ListReports` and `DecideReport` — see [Support](support.md); `publishing.v1.AdminService` (`proto/publishing/v1/admin.proto`) has `ListSnapshots` and `ListRows`, the daily snapshots of the posts' numbers the server takes, which the admin page reads — see [The posts' numbers](post-stats.md); `promo.v1.AdminService` (`proto/promo/v1/admin.proto`) has the teasers' background library (`CreateBackgroundUpload`, `KeepBackground`, `ListBackgrounds`, `RemoveBackground`) and each rule set's cards (`GetCards`, `SaveCards`) — see [Promo](promo.md); `publishing.v1.AdminService` (`proto/publishing/v1/admin.proto`) has the posts on the game's own TikTok and YouTube, which the jobs that post call over ssh: `CreateMediaUpload`, `GetRoom`, `PlanPost`, `SchedulePost` and `ListPosts` — see [Publishing](publishing.md); `auth.v1.AdminService` (`proto/auth/v1/admin.proto`) has the admin page's own sign-in and `WhoAmI` — see [Operators](auth.md#operators) — and `CountArrivals`, the accounts made each day by source — see [Arrivals](arrivals.md#counting-them); `antibot.v1.AdminService` (`proto/antibot/v1/admin.proto`) has `BanPlayer`, `UnbanPlayer`, `WarnPlayer` and `InspectPlayer` — see [Manual bans](#manual-bans-findplayers-topplayers-banplayer-unbanplayer-revertplayer-inspectplayer) — and `GetRules` and `SaveRuleSet`, the rule sets the antibot judges with — see [The antibot's rules](antibot-rules.md); `vandalsquad.v1.AdminService` (`proto/vandalsquad/v1/admin.proto`) has `ListGraffiti`, the swastikas players painted on the map that the squad flagged, each with a link to it — see [The vandal squad](vandalsquad.md); `bonuses.v1.AdminService` (`proto/bonuses/v1/admin.proto`) has `GetRules` and `SaveRuleSet`, the rule sets the boxes and the quizzes are offered by — see [The offers](bonuses.md#its-rule-sets) — and `ListQuizQuestions`, every question with how hard it is — see [How hard each quiz question is](quiz-difficulty.md#the-operators-list). `planetv1controller.AdminService` is its bag of handlers, the way `ClickService` is.

## `GrantCharges`

`GrantCharges(account_id, refills, bombs, enclosures, spread_clicks, shields, viruses, mines, rallies, traps)`, each a count, runs `charges/usecases/grant_charges_usecase`, wrapped in `audit_grant_charges`: it gives one account any of the nine charges, as a box would. It is the one way to give a virus, a mine, a rally or a trap while no box draws one ([The trap](trap.md), [The virus](virus.md), [The mine](mine.md), [The rally](rally.md)).

- **The caps hold**: `Held.Granted` is the rule, so each kind stops at the rule set's size for it (`charges.refill.held`, `charges.bomb.held`, `charges.virus.held`, `charges.enclose.held`, `charges.spread.clicks`, `charges.shield.held`, `charges.mine.held`, `charges.rally.held`, `charges.trap.held`), and none of a kind the rules turn off is kept (a bomb while `charges.bomb.off`, an enclosure while `charges.enclose.off`). The answer is what the account held `before` and `after`, so the operator sees what fit.
- **An account id, never a scope**: a charge is an account's (`charges.ParseHolder`). A grant of nothing is `InvalidArgument` (`ErrNothingToGrant`). Planet does not know which accounts exist, so an id nobody holds gets a row nobody reads.
- **Nothing pushes it**: the player sees it on the next `GetCharges`, at its next page load.

## `ReleaseAllegiance`

`ReleaseAllegiance(account_id)` is `allegiances.Book.Release`, wrapped in `audit_release`: it lifts the account's
hour of wait after a change of flag (see [Allegiance](allegiance.md)), so its next change goes at once.

- **The flag stays**: the player picks the new one, and that change starts a new wait.
- **A lock of the rules in force still holds.** The answer says `locked`, so the operator knows the change waits for
  the battle's set to end.
- **An id that is no account is `InvalidArgument`.** An account with no flag keeps no row: its first flag is free
  anyway.

## A player's Discord link: `alerts.v1.AdminService`

`GetPlayerLink(account_id)` reads the account's Discord link, and `UnlinkPlayer(account_id)` forgets it and takes the
flag's role and the nickname the bot gave off the Discord user, who stays in the server: the game then offers that
account to join Discord again, which is how the offer is tried. `LinkMembers()` links every account signed in with
Discord that has no link and whose user is in the server already, with its flag's role, gives every linked one its
username as its nickname, and answers how many it linked, how many it named, how many are not in the server, and how
many it could not link or name. Served only while the alerts module is on. See [Discord pings](alerts.md#the-players-a-sign-in-never-joined-linkmembers).

## `GetReplay`

`GetReplay(since, until)` runs `ledger/usecases/replay_usecase`: the map as it was at `since` (`opening`, a
`GetMapResponse` that names its board), and every act on it from `since` until `until` (unset: now), each with its time
and as the live stream sent it, and `eras`, the world's eras the window covers (see [Boards and
eras](boards-and-eras.md)): the acts of the world's map on the board it plays, as each event names them. The frontend's clip generator plays it back (see its [Clips](../../frontend/docs/clips.md)).

- **An event shows what every screen saw** (`Event.Show`), as `ledger.Scene`s: a click, a strike, a shield placed
  and each tile a spread took or struck is a `Change` (a `clicks.TileUpdate` and the shields the tile held before),
  and a spread is then one `Bonus` too, for its effect; a bomb is its `clicks.Blast`, and an enclosure its
  `ledger.Enclosure` with every tile it took or struck, as the live stream sends each as one event. So a replay goes
  out as `tile_update`, `bomb_dropped`, `tiles_spread` and `tiles_enclosed`, which `planetv1controller/planetmessage`
  encodes for the stream and the replay alike. An enclosure has no wall: the ledger does not keep it.
- **`ledger.Footage` rewinds the map**: each tile opens on what it held before its first scene at or after `since`,
  owner and shields apart, and every other tile on the map now. It reads the scenes past `until` too, to rewind
  across them. The use case reads the map before the ledger, so a change made between the two reads is rewound.
- **What a revert forgot is seen through**: memory's `ReplayThrough` reads the ledger as if the reverted caller never
  played (`ledger.Erasure`), from the erasure of every event before its head (`world_replay.KeptReplay`, since
  2026-11-23), so a tile painted over a reverted drawing opens on what was under it, even when the drawing is older than
  the 72 hours memory keeps, and the take back to that is no scene. A revert writes no event: a tile it gave back opens
  as it is now. See [A revert erases the takes it forgot](revert-erasure.md#the-erasure-before-the-head).
- **It is the world's map**: an act made while an arena's map played is left out, and each stretch of the window that
  played one is in `asides`. While an arena plays, it rewinds from the world's map as postgres keeps it. See [Arena
  battles](arenas.md#the-ledgers-readers).
- **It starts at a reset or a switch of the world's board** inside the window, on the blank map or the map carried
  over, and a window that ended before either is `FailedPrecondition` (`ErrBeforeReset`, `ErrBeforeSwitch`): see [The
  map reset](map-reset.md#replays) and [Boards and eras](boards-and-eras.md#readers).
- **It reads memory**, like the other tools here: a `since` older than `ledger.retention` (72h) opens on the map at
  the oldest event kept. It changes nothing and logs nothing. A `since` that is not before `until` is
  `InvalidArgument` (`replay_usecase.ErrInvalidWindow`).
- **Nothing in it names a player**: no scope and no account goes out, as on the live stream.
- A day of production is about 40,000 events, a few MB of JSON.

## `GetRules`, `SaveRuleSet`

The rule sets an operator reads and writes; a save of the one that plays now takes over at once: see [Rules](rules.md). The backoffice's Game
rules page calls both.

## `SwitchBoard`

Moves the world's map onto another board, its land carried over, once: each new tile takes the flag and holder of the
old tile it comes from, the shields are split across the new tiles, the mines and traps move, live viruses end, and every page
reloads onto the new board. Refused while an arena is open, for a board this build does not carry or has no carry-over
to, for the board the world plays, and for any map but `world`. `dry_run` answers the same counts and changes nothing.
No take: nobody gains tiles, XP or a mission's progress. See [Boards and eras](boards-and-eras.md#the-worlds-switch-of-board-switchboard),
and the operator's runbook in [Boards](../../../docs/boards.md#the-operators-runbook). On the console listener:

```
docker compose exec backend wget -qO- --header 'Content-Type: application/json' \
  --post-data '{"map":"world","board":"earth-2","dryRun":true}' http://127.0.0.1:8081/planet.v1.AdminService/SwitchBoard
```

## `ArchiveLedger`

Moves the ledger's rows before a map reset (`reset_id`, `season-2`) to R2 and deletes them from postgres, in the
background, a file at a time. Refused until the ledger's head passes the reset (72 h). Call it only once the gamemaster
has kept the replay and the totals of every season before the reset. `dry_run` answers the same counts and orders
nothing. See [The ledger's archive](ledger-archive.md). On the console listener:

```
docker compose exec backend wget -qO- --header 'Content-Type: application/json' \
  --post-data '{"resetId":"season-2","dryRun":true}' http://127.0.0.1:8081/planet.v1.AdminService/ArchiveLedger
```

## The rule schedule: `gamemaster.v1.AdminService`

`GetSchedule`, `AddEntry`, `EditEntry`, `DeleteEntry`: the entries that decide the rule set planet, the antibot and the
offers play, and the battles scoring is told to score, at their times. Only an entry to come changes. `GetSeasons`,
`AddSeason`, `EditSeason`, `DeleteSeason`: the seasons, as breaks and lengths. See [The gamemaster
module](gamemaster.md). The backoffice's Rule schedule and Seasons pages call them. Scoring has no operator calls: it
keeps no rule.

## `GetLedger`, `GetTerritories`

**What the admin page's home reads, none of it shaped for it**: the page counts, charts and draws on its own side
(`apps/backoffice`'s [The home page](../../backoffice/docs/home.md)), so a new view of the game needs no new endpoint.

- **`GetLedger(since, until, page)`** is a query (`get_ledger_handler/changes_query`), as `account_takes_query` is: every
  change of the world's map the live stream showed in the window, on the board it plays, which the answer names
  (`board`; none made on an arena's map or another board, as each event names them, see [Arena
  battles](arenas.md#the-ledgers-readers)), oldest first, and who made it, straight from `planet.ledger_events` in
  SQL, with no domain type on the way: `by` to compare, and `account_id`, empty for a change no account made. **The
  same handler is planet's `InternalService/GetLedger`**, which the clips module reads for a run's cast (see [The
  players a clip names](clip-appearances.md)). A take and a strike are the click (`clicked`); the tiles a spread or an
  enclosure took or struck, the tiles a bomb emptied, and a shield placed or raised, are changes of their own,
  unfolded from each kind's payload. A shield a bomb struck is left out: the ledger keeps no owner for it.
  - **A page at a time**: the changes of at most `PageEvents` (20,000) events, about 30,000 changes, with `next_page`
    to read the next (empty on the last), as `ListRows` pages. A page ends on a whole event, so a bomb's tiles are
    never split. The cursor is the position of the next event; a page this query never gave is `InvalidArgument`
    (`ErrInvalidPage`). **Why**: on 2026-10-25 the admin page read 24 hours in one call every minute, about 270,000
    changes: 7 to 8s and 100 MB or more each on the 1 GB droplet, until it swapped and clicks took 300 to 600ms. Paged,
    a call holds about 35 MB whatever the window (measured on a ledger of production's size: 253 MB for 72 hours in
    one call).
  - **One pass over the page**: the page's events by the primary key, each unfolded beside it (`LEFT JOIN LATERAL`), so
    postgres sorts only the changes of one event (`Incremental Sort`, in memory). It was a CTE scanned 7 times and a
    sort of the whole window, both written to temp files. An event with no change (a bomb in the sea) is still a row,
    tile 0, so the page counts it and the answer leaves it out. **The page runs with `jit` off** (`SET LOCAL`, in a
    read-only transaction): its plan's cost is high enough for postgres to compile it, 220ms to run it in 80.
  - **An event a revert forgot is left out** (`NOT forgotten`), so the clips' cast names nobody reverted.
  - **A parity test runs every kind** (`ledger.Kinds()`) through the store and asks the query for what `Event.Show`
    shows, so the SQL cannot drift from the stream. A new kind fails it until the SQL reads it.
  - **It reads from the head on** (`ledger_head`): past it the address is blanked, so a change with no account would
    have nobody. The primary key finds the page from there, and `plan_test.go` pins it with the incremental sort.
    The first page still walks the index from the head to `since`: about 30ms on a laptop for 48 hours skipped.
  - **Who** is the account, or for a change with no account its address, as every operator tool names a player, in
    one string to compare and not to read: `account:<id>` or `scope:<address>`. It names addresses, so it is an operator's read only: never the replay, which goes into the clips' public
    artifacts and names nobody.
  - **Each change is a `LedgerChange`**: when, the `TileUpdate` as the live stream sent it, and who. The answer is
    the changes alone: the window is the caller's, so nothing of the request is sent back. Plain messages
    rather than columns of indexes, on purpose: the contract reads as what it is. **The admin page asks for binary**:
    writing a page as JSON took the server 8 times as long as binary (35ms against 4ms on a laptop).
  - **A window of 72 hours at most**, the ledger's retention, and `since` before `until` (unset: now); anything else is
    `InvalidArgument` (`changes_query.ErrInvalidWindow`). It changes nothing and logs nothing. The last second of
    changes, not flushed yet, is not in it.
- **`GetTerritories`** is the internal service's, handler and all: the tiles each country holds now, how many of them on
  each country's land, the shields on them, and the map's size.

## Manual bans: `FindPlayers`, `TopPlayers`, `BanPlayer`, `UnbanPlayer`, `RevertPlayer`, `InspectPlayer`

For the patterns no watchdog catches but a person sees on the map. A player is an **account**, or a **scope** (`cpipscope`: the address over IPv4, the /64 over IPv6) for takes made with no account. `BanPlayer`, `UnbanPlayer`, `RevertPlayer` and `InspectPlayer` take a `scope` (any address) **or** an `account_id`, never both (`ledger.ParseCaller` and `bans.ParseCaller`; both, neither or a malformed id is `InvalidArgument`).

**Planet finds and reverts; the antibot bans, unbans, warns and inspects.** `FindPlayers`, `TopPlayers` and `RevertPlayer` are `planet.v1.AdminService`'s. `BanPlayer`, `UnbanPlayer`, `WarnPlayer` and `InspectPlayer` are `antibot.v1.AdminService`'s (`proto/antibot/v1/admin.proto`), since the antibot became a module (see [Anti-bot](antibot.md)).

- **Off, the antibot answers nothing**: its module is not built, so `antibot.v1` 404s (`Unimplemented` to the page), where it answered `FailedPrecondition` before.

- **`ledger` remembers every act of a player on the map**: who, when, the flag, the tile, and what it did to each tile, oldest first. `ledger.Recording` is the tile writer the click chain, `drop_bomb_usecase` and `place_shield_usecase` write through, with one method per act (`Click`, `Spread`, `Enclose`, `Clear`, `Shield`), so each act is one event, a click that changed nothing is none, and a click or a bomb planet refuses never reaches it. The ledger relay tells `planet.v1.TilesTaken` for each event that took tiles with an account, once it is flushed (see [The composite layer](composite-layer.md#what-may-not-be-lost-the-outbox)). A take by somebody else is one more take, not a replacement: a bot painted over as fast as it paints is still in the ledger. Reverts write nothing; they show as a change the ledger never saw.
- **The ledger is a log of `ledger.Event`s, and nothing outside a kind's own file asks which kind it holds.** An event does two things: `Replay(see)` hands over each tile it changed, as a `Taking`, and `Entry()` writes it down. `ledger.EventOf(entry)` reads one back through `kinds`, the catalog, which is the only list of kinds. So the storage, the store, `Runs`, `Tally` and the publisher see events and changes, never a kind, and **a new kind is a type and one line in `kinds`**. A take replays as itself.
- **The kinds**: a click that took a tile is a `Taking`, and one a shield stopped a `Striking`, which replays nothing. A spread or an enclosure is one event beside the click's (`Spreading`, `Enclosing`): the `clicks.Impact` of each tile it took or struck, sorted by tile, replayed as a take of each tile it took. A shield placed is a `Shielding`, and replays nothing. **`Tally` counts acts**: a click with a spread that took a neighbour is two takes in `TopPlayers`, and a strike or a shield is none. `TilesTaken` still names every tile taken, each with its index, so the stats and scoring count tiles as before.
- **A bomb is one event** (`ledger.Bombing`): who dropped it, when, and the blast as the map cleared it. `drop_bomb_usecase` clears through `Recording.Clear`, and the map's `Clear` reports the flag each tile wore under its own lock (`clicks.Blast.Owners`). A refused drop never reaches it; a bomb in the sea is kept too, and clears nothing. It replays as a take with no country on each tile it cleared, by the bomber. **So a revert undoes a bomb**: a bomber's run on each tile it cleared goes back to the flag it wore, while the tile is still empty, and a bomb breaks the run of whoever it hit. **`Tally` counts takes by event**: a bomb is one take for the bomber in `TopPlayers` and holds nothing, it ends the hold of each tile it hit, and it matches no flag in `FindPlayers`. It is never published, since every tile it changed is a clear: `BombLanded` already says it.
- **The rules are in the `ledger` root**. A caller (`ledger.Caller`, a scope or an account) **holds** a tile when the tile's latest take is its own and the tile still wears that paint. A revert gives a tile back to what it would show had the caller never played, if it still shows what the caller made of it (`Undoing`: the season's map twice, with and without the caller; another scope's take since ends it: A il→ps, B ps→de, A de→ps goes back to `de`). An account follows itself across scopes. `Tally` gathers players for `FindPlayers` and `TopPlayers`, `Undoing` computes the revert, `ByTakes` and `Top` rank and cut. `FindPlayers` and `TopPlayers` act on the current board's events alone, as each event names its board (`ledger.OnBoard`); `RevertPlayer` reads every board since the reset and gives back on the world's map on its board (see [A revert erases the takes it forgot](revert-erasure.md#a-revert-gives-back-every-take-of-the-season)). The use cases only replay the ledger into these, filter through their ports, and call them. The tests for each interleaving are in `ledger_test.go` and `revert_player_usecase`'s.
- **Kept in memory and flushed to postgres** (`inmemory_ledger_storage`, behind `ledger.Storage`; see [Durability](durability.md)). Postgres keeps every event for good, without its scope once memory has dropped it; the tools here read memory alone. In memory it is an append-only log of 24-byte records in 1.5 MiB chunks, one per entry, scopes and accounts interned in one table per chunk and countries and kinds in others, so an old chunk takes its strings when it goes. An entry's payload sits beside its record in the chunk, in position order, and a take has none. `Replay` reads each entry back through `EventOf`; `Load` refuses the boot on one that does not read back (`ErrUnknownKind`), so a rollback past a new kind is refused, not skipped. A record is never changed once written, so `Replay` copies the chunk headers under the lock and reads without it: a `TopPlayers` over 4M takes takes ~1s and never blocks a click. `Forget(caller, position)` hides a reverted scope's or account's takes up to the replay it was computed from, so a take made mid-revert still counts.
- **Memory is bounded twice; postgres is not.** `ledger.retention` (72h) drops takes from memory by age, each `ledger.sweepInterval`; `ledgerStorage.maxTakes` (4M) drops the oldest first when a busy stretch fills it, and logs "the ledger is full" once. Production is thousands of clicks per 5 minutes (`clicks_total`), and a spread click takes up to 7 tiles: 15 takes a second fill 4M in three days. Measured at 4M before the account: ~85 MiB heap. The account and the kind add 4 bytes each a take, about 30 MiB more at the cap (not measured).
- **`FindPlayers(flag, area, limit)`** lists every player that took a tile for `flag` on `area`'s ground (empty is the whole map), latest take first, with any refusal planet holds on its scope or its account — whichever ends last. It reads planet's own refused callers, every listed player in one query (`refusals.Book.Refusals`), so a ban the antibot does not enforce shows nothing. It has no offence: planet keeps none, and `InspectPlayer` says it. **An account is one row across every scope it took from**, with `account_id`, and its `scope` is the one of its latest take, as `InspectPlayer` reads it. Until 2026-10-23 each account on a scope was its own row, so a phone on a mobile network, which gets a new address every few hours, filled the list with one player. The ground comes from the borders of the board in play (`clicks.Played`), built by `embedded_board.Registry` from the board's borders file the frontend paints flags from — see [Map geography](map-geography.md). A borders file of another tile count than its manifest refuses the board.
- **`TopPlayers(limit)`** is the same over every flag and the whole map, **most takes first, then most tiles held**, then latest take. Takes lead because they are what a painted-over bot cannot hide. Every player, in both answers, carries `tiles` (held) and `takes` (every take, a tile taken twice counting twice), `active_for` (last take minus first take), and `tiles_per_minute` and `takes_per_minute` over that. A player with `takes` high and `tiles` near zero is painting and being painted over. **`flag_country_id` is the flag it took the most tiles for**, held or painted over since, and of a tie the first by id (`Tally.pickFlags`); a bomb takes no tile for any flag, so a player that only bombed has none. In `FindPlayers` it counts only the takes the list counts, so it is the flag asked. No row carries a name: the admin page asks `player.v1.AdminService/GetPlayers` for those.
- **`BanPlayer(scope | account_id, duration)`** is `bans.Book.Ban`, and refuses the caller's clicks, bombs and shields alike, a moment later, once planet has the command: the same record, ladder and table as a watchdog's ban, and it counts as an offence. It skips `reflagInterval`, and an empty duration takes the ladder's step. Any address is accepted and banned as its scope (`cpipscope.Parse`). **An account is banned alone**: the operator named no scope, and a guest that sheds it with a new cookie is a second ban on its scope away. **It follows the rule `bans.enforce` of the set in force**, and says so in `enforced`.
- **`RevertPlayer(scope | account_id, dry_run)`** gives each tile of the map in play back to what it would show had the caller never played, by the rule above, when the tile still shows what the caller made of it: its owner, and the shields the caller struck on it (see [A revert gives back the shields its caller struck](revert-erasure.md#a-revert-gives-back-the-shields-its-caller-struck)). **An account reaches every take since the season's reset, from every scope and on every board** (a take of `earth-1` the switch carried onto `earth-2` too); a scope reaches the ledger's last 72 hours, since older takes keep no address. It reads the season's ledger from postgres, as `GetMapHistory` does: seconds, dry or not. Until 2026-11-23 it read the 72 hours in memory and left older takes on the map. `touched` is the tiles of the map in play its takes changed, `held` those that still show it, `shields` the shields `held` gives back. **Only a tile still wearing the scope's paint changes** — `inmemory_tile_storage.Restore` is a compare-and-set under the lock, so a tile retaken mid-revert stays retaken. **Paced** (`clicks.Pacing`): one batch under the lock, then 50ms; a batch is a quarter of `tilesStorage.subscriberBuffer`, because each tile is one update on every open stream, the clicks still arriving need the rest of the buffer, and a stream that overflows it is closed. **Each tile is an ordinary `TileUpdate`** with `Previous` set and the shields given back, not a new event kind: open clients repaint with no frontend release, `counts` move so the toll prices the next click right, and `dirty` puts it in the next flush. A tile that was nobody's goes back to nobody, as an update with an empty country. It then forgets the caller's takes, so a second run gives back nothing more, and `GetTileHolder` names the take each tile went back to; an interrupted one forgets nothing and can be run again. **Every history and replay then reads as if the caller never played** (see [A revert erases the takes it forgot](revert-erasure.md)), and so does the next revert: reverting a player who painted over a reverted drawing gives back what was under the drawing, never its paint. **It reverts the world's map alone**: a take on an arena's map neither breaks nor makes a run, and a revert while an arena plays is refused (`FailedPrecondition`), since the forget would hide the world's takes it did not undo (see [Arena battles](arenas.md#the-ledgers-readers)).
- **A revert stops at the current season** (the owner, 2026-11-30): an ended season never changes. A change to it
  would break its scoring history (standings, titles), and its replay is a snapshot built once (see [The
  gamemaster](gamemaster.md#an-ended-seasons-replay)).
  - **It forgets only the events of the current season**: those it read, from the first event at or after the last
    map reset (`world_replay.ToNow`) to the last (`ledger.Span`, kept with the mark as `from_position` and
    `before_position`, in memory and in `ledger_forgotten` and `ledger_forgotten_accounts`). Before 2026-11-30 a mark
    forgot every event of its account before it, of every season: the flush set `forgotten` on the takes of seasons 0
    and 1 and told progression `TakesForgotten` for them.
  - **For an account or a scope, dry run included**: what `touched`, `held` and `shields` count is read from the
    reset too, and a scope's mark forgets nothing before the ledger's head either.
  - **So every reader agrees**: the `forgotten` column, which `GetTileHolder`, `GetLedger`, every history and replay
    and the erasure before the head read, and memory's marks, which `FindPlayers`, `TopPlayers` and `GetReplay` read.
    `TakesForgotten` is told from the events a mark newly forgets (`ledger_forgotten_untold`), so it never names a
    take of an ended season, and progression's takes by country never take off a take the season's snapshot shows.
  - **Between a season's end and the next season's reset** (the break, 15 minutes before season 2) the last reset
    is still the ended season's: a revert there still reaches it. Its replay waits for the reset (see [The
    gamemaster](gamemaster.md#an-ended-seasons-replay)).
- **Ban before reverting**: an unbanned player repaints behind the revert.
- **A known alt is banned for good, then reverted.** An account the operator knows is a second account of a player
  (its player said so, or the play shows it) is banned by its `account_id`, never its scope, for 100 years
  (`duration` `3155760000s`), and `RevertPlayer` on the same account then gives back every tile it took this season.
  The scope stays open: it is the main account's network too, and maybe a household's. The main account is warned
  (`WarnPlayer`, below), not banned.
- **`UnbanPlayer(scope | account_id)`** lifts the caller's latest ban, for a false positive: its offence is
  forgotten, so the next ban takes the step the lifted one took, and a ban still running ends now. **A ban that
  already ended is lifted too** (`Record.liftable`): its end is left as it was, and only the offence goes. Until
  2026-10-11 an ended ban kept its offence, so the people a rule banned by mistake for a day were one flag away
  from a week. **One call forgets one offence**, the latest: an offence before it still counts, since the scope
  may be shared and the account may have run a script last week, and a second call forgets that one. The answer is
  the ban that was lifted (`LastSentence`, read before the change). The row is written before the call
  answers, so a restart keeps the caller unbanned: no restart and no SQL. It lifts the key it is given, so **a guest the jury banned needs two
  calls**, its account and its scope. A caller with no offence left is `NotFound` (`ErrNotBanned`), which a typo or the wrong
  half shows loudly. It tells planet to admit the key at once.
  - **It pardons the key it lifts, for `antiBot.evidence.retention` (72h)** (`bans.Pardon`, in the same row
    change). Until then, the jury flags nothing on that key, however guilty it reads. The watchdogs kept what they
    read before the ban, and until 2026-10-20 a rule that still read `certain` banned the caller again five
    minutes after the unban (`reflagInterval`). No evidence outlives retention, so when the pardon ends every
    reading rests on play after the unban.
  - **It does not touch the evidence.** Forgetting it would take a forget in each of the ten watchdogs, keyed by
    scope, by account or by wider prefix. The cost: a rule that still reads the same play the same way bans again
    once the pardon ends, as a first offence. **Fix the rule** if it is the rule. `InspectPlayer` says which one.
  - **A pardoned caller convicts nobody** (`Book.Pardoned`, every key the jury would flag): not even the accounts
    it rotates with. An accomplice that is pardoned is skipped and the rest of the ring still falls.
  - **An operator's `BanPlayer` still bans a pardoned key**: the pardon only holds off the jury.
  - The answer carries `pardonedUntil`. `TestAnUnbanPardonsTheCallerUntilTheEvidenceThatBannedItIsGone` pins it.
- **`WarnPlayer(account_id)`** gives an account the warning a ring of accounts gets from the jury before its ban (see
  [A ring is warned before its ban](antibot.md#a-ring-is-warned-before-its-ban)): for a player the operator knows plays
  several accounts, where the rotator read nothing yet. It is `Guard.Warn`, the jury's own path (`Jury.Warn`): the
  warning is kept (`antibot.warnings`), published to the page, which shows it at once, and the rotator forgets the
  account's turns up to it. Nothing is refused. From then on a ring with the account in it is banned on a `suspect`
  reading of turns, ten shared minutes of them after the warning.
  - **An account, never a scope** (`bans.ParseAccount`): a warning is an account's. A malformed or empty id is
    `InvalidArgument`.
  - **Once, ever**: an account warned before, by the jury or by hand, is not warned again. The answer is the first
    warning (`warned_at`, `acknowledged_at`) with `already_warned`, and nothing changes.
  - **Not enforced, nobody is warned**: with `bans.enforce` off the call is `FailedPrecondition`
    (`ErrNotEnforced`) and keeps nothing, as the jury warns nobody then: kept, the warning would ban a ring that never
    saw it.
  - **Only the account named**: the accounts it plays with are not warned. A known alt is banned for good and reverted
    (above).
  - **A pardon does not stop it**: the pardon only holds off the jury, as for `BanPlayer`.
  - It writes no `antibot warning` line and counts nothing in `antibot_warnings_total`: those are the jury's. Its
    record is `audit_warn`'s line.
- **`InspectPlayer(scope | account_id)`** answers how close the antibot is to a caller, which the `antibot ban` log line cannot: it is only written when a ban fires, so on 2026-09-14 a day of bots and no bans left nothing to read. It is `Guard.Examine`. **An account is read on the scope of its latest click** the jury heard (`jury-accounts`, kept for the evidence's retention), because the watchdogs judge scopes, with the bans on both; an account with no click inside the retention answers its bans alone and an empty `scope`. Until the antibot was a module, planet read the scope off its ledger. It changes nothing — no caller record is created, no watchdog is asked again, no ban is passed. It answers any running ban (`banned`, `bannedUntil`, `offence`, `flags`) and pardon (`pardonedUntil`); for an account its warning (`warnedAt`, `warningAcknowledgedAt`) and its notice for playing in turns with another account on its connection (`noticedAt`, `noticedAlongside`, `noticeAcknowledgedAt`; see [Two accounts on one connection](antibot.md#two-accounts-on-one-connection-a-notice-never-a-ban)); per watchdog its `level` and `evidence`, aged the way the jury ages them (past `suspicionWindow` a verdict reads `clear` but keeps its evidence); `suspects` against `minSuspects` and `guilty`, what the jury would decide on a click now (the ban itself would still wait for `reflagInterval`); and the click summary the ban line carries. `tracked` false is a scope the jury has not seen inside its `trackWindow`. Parsed with `bans.ParseCaller`. **A watchdog that reads `clear` has no evidence**: watchdogs only word the rule that tripped, so it says how close a caller is only once some rule has.
- `audit_ban`, `audit_unban`, `audit_warn` and `audit_revert` log every call at Warn, failures included, and a revert's dry runs too: a revert's line is the only record that its tiles did not change hands through play. Each is a decorator for the reason `prom_click` is — handlers here do not log. `FindPlayers`, `TopPlayers` and `InspectPlayer` are reads and log nothing.
