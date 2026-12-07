# The composite layer

Each context wires **itself**, in a `module.go` at its root (`internal/planet/module.go`, `internal/chat/module.go`, `internal/auth/module.go`, `internal/player/module.go`). That file is the context's manifest: its `Config`, whether it is on, and its DI sequence. **A module takes its config and nothing else, and builds every object it needs itself** — there is no `Deps` struct and nothing is handed down from `main`. A module is a `cpbootstrap.Module` — a name, an `Enabled` flag and a DI sequence — and the sequence is handed a `cpbootstrap.Props` carrying registrars and nothing else:

- `props.RPC.Mount(build, interceptors...)` — the module hands over what *builds* the handler, plus the interceptors it wants. `cpbootstrap` builds it, so it can put its own interceptor outside every module's — see [The error net](error-net.md)
- `props.HTTP.Handle(pattern, handler)` — a plain `http.Handler` on the public listener, beside the services, for what no page calls: the mail's one-click unsubscribe (promo's `/promo/unsubscribe`, [Promo](promo.md#the-marketing-emails-consent)), which Gmail and Yahoo post from their servers. It gets the access log and the caller's address, and no CORS header and no boot header. A pattern two modules claim, or one that conflicts with a public service, refuses the boot
- `props.AdminRPC.Mount(build, interceptors...)` — the same, for an operator service: served on the loopback console listener, and on the admin listener behind `Options.AdminGate` — see [Operator tools](admin.md)
- `props.AdminHTTP.Handle(pattern, handler)` — a plain `http.Handler` on the admin listener alone, **outside the gate's middlewares**: what is served there says who may call it. The connector's OAuth and MCP endpoints, the mailroom's replies and Stripe's webhook (the shop's, [The shop](shop.md)) are served there (see [Claude as a connector](connector.md)). A pattern two modules claim, or one that conflicts with an admin service, refuses the boot; with no admin listener it is not served, and logged
- `props.Admin.Dial()` — the client and base URL of the admin listener, on loopback when it listens on every address: the connector calls the admin services there, as the app the operator let in
- `props.InternalRPC.Mount(build, interceptors...)` — the same again, for what other modules call: served only on the loopback internal listener
- `props.Internal.Dial()` — the HTTP client and base URL a generated `New<Service>Client` takes, to call another module — see [Calling another module](#calling-another-module)
- `props.Sessions` — the click token's check (`cpconnect.SessionVerifier`), one `cpsessionverifier` for the whole process, which a module hands its session interceptors — see [Sessions](sessions.md)
- `props.Runners.Add(runner)` — a `Runner` (`Name()` and `Run(ctx)`), run as a goroutine with the process-lifetime context
- `props.Closers.Add(name, close)` — a cleanup, run in reverse registration order
- `props.Logger`, `props.Metrics`
- `props.Server` — the bind address and the stream heartbeat, **the only config a module reads that is not its own**. It is the transport every module answers over, so it belongs to the layer that owns the server rather than to any context.

**A constructor builds and a `Load…` method reads.** Nothing that reads a file or parses a blob happens inside `New`: the DI sequence calls `New`, then the load, one line each — `embedded_board.New` then `Load` (each board's manifest; its ground on first need), `inmemory_tile_storage.New` then `Load`, `cpipblock.New` then `Load`, `guard.New` then `Load` (the antibot's evidence), `inmemory_ledger_storage.New` then `Load`.

A module never sees the router, the signal handler or another module's objects. **There is no mutable app object and nothing to leave a half-built dependency on**: `internal/shared/cpbootstrap` builds every module in order, then serves.

**Shutdown goes in this order**: end every open stream, `http.Server.Shutdown` (the public server, then the console, admin and internal ones — a public call in flight may still be waiting on an internal one), the closers in reverse order, then cancel and wait on the runners. A module closes its own Redis client and pool once its runners returned. The first step is the drain interceptor — see [Ending the streams on shutdown](live-streams.md#ending-the-streams-on-shutdown). There are no storage closers left: the tile map, the ledger and the antibot's evidence all flush from their runners, after the closers, once the server has stopped taking writes. The antibot's flushes once its subscribers handled their last facts (`Guard.Hearing`).

**`cmd/api/main.go` is the composition root, and the server's only one** — there is no `internal/app`, because a package whose whole job is to be called once by `main` was a level of indirection and nothing else. It does three things: load the config, build the admin gate (`auth.NewAdminGate`, see [Operator tools](admin.md)), and list the modules. It builds no other object, derives nothing, and reads inside no block.

**The aggregation is the whole of it — a flat slice, no branches, no dependencies threaded through:**

```go
return []cpbootstrap.Module{
	auth.NewModule(config.Auth),
	planet.NewModule(config.Planet),
	boxes.NewModule(config.Boxes),
	bonuses.NewModule(config.Bonuses),
	quizzes.NewModule(config.Quizzes),
	antibot.NewModule(config.AntiBot),
	chat.NewModule(config.Chat),
	player.NewModule(config.Player),
	progression.NewModule(config.Progression),
	scoring.NewModule(config.Scoring),
	gamemaster.NewModule(config.Gamemaster),
	missions.NewModule(config.Missions),
	support.NewModule(config.Support),
	clips.NewModule(config.Clips),
	alerts.NewModule(config.Alerts),
	promo.NewModule(config.Promo),
	publishing.NewModule(config.Publishing),
	mcp.NewModule(config.MCP),
}
```

**Every module is always listed; a module with a switch reads its own.** `NewModule` sets `Enabled` and `cpbootstrap` skips the ones that are off, so turning auth off is a config change and never an edit here. `planet`, `bonuses`, `quizzes`, `chat`, `announcements`, `player`, `progression`, `scoring` and `support` have no switch and are always on; `auth`, `antibot` and `alerts` have one. A disabled module is never built, so its routes are **absent** rather than present and refusing — `/auth.v1.AuthService/` 404s.

## What two contexts need, without either handing it to the other

`main` builds no objects at all, so a thing two contexts need is **a config block they both declare**, and each builds its own instance from it.

- **`shared/cpsession`** is the click token. The `auth:` block is read by two contexts, but they share no key and no type: `cpsession.SignerConfig` carries the Ed25519 seed and only `auth.Config` declares it, while `planet.Config` declares `cpsession.VerifierConfig`, which is two switches and **no key at all**. `auth` builds a `*Signer`, `planet` a `*Verifier`, **which has no `Mint` on it**. Under the old shared `Config` both built a `*Signer` off one HMAC secret, so `planet` held a live minting object and nothing but discipline stopped it using it.

  **The process asks `auth` for the key** over the internal listener, rather than reading one: `cpbootstrap` builds one `cpsessionverifier` and hands it to every module (`props.Sessions`) — see [Calling another module](#calling-another-module) and [Sessions](sessions.md). So there is one key in the whole file, `auth.secret`, nothing derived for a human to paste, and nothing to keep in step with it.

  Neither module imports the other's packages, and **the planet context knows nothing about Turnstile** — the siteverify client lives at `auth/internal/attestation/turnstile`, so it *cannot* reach it.
- **`shared/cpflags`** is the flags the game ships with, embedded from the page's `countries.json`, and the shape of a flag opened since. It is stateless, so each module just calls `cpflags.IsBuiltIn` or takes `cpflags.Codes{}`, as it calls `cptime.SystemClock{}`. Which flags opened since are open is planet's alone, from the flags module's facts — see [The flags module](flags.md).

**This is why `auth.secret` is now required** rather than invented at boot — see [Sessions](sessions.md).

## Calling another module

**Over Connect, on a loopback listener, never in the caller's stack trace.** A module that other modules call mounts an internal service with `props.InternalRPC.Mount`; `cpbootstrap` serves it on `httpServer.internalBindAddress` alone, which must be loopback. The caller dials once, in its `module.go`, builds the generated client over `props.Internal.Dial()`, and hands that one client to every adapter that needs it. An adapter takes a narrow port of the procedures it calls (`rpc_account_reader.Auth`, `rpc_player_authors.Player`), never the dialer, so no call builds a client.

| caller | asks | for | through |
|---|---|---|---|
| `cpbootstrap`, for every module (`props.Sessions`) | `auth.v1.InternalService/GetVerifyingKey` | the public half of the click token key, once per process, on the first token any module checks | `shared/cpsessionverifier` |
| `player` | `auth.v1.InternalService/GetAccount` | whether an account is linked, on each `SetName`; when it was made, on each `GetPlayer`; both, on each operator's `AdminService/GetPlayer` | `players/rpc_account_reader` |
| `player` | `auth.v1.InternalService/GetAccounts` | whether each account of a page is linked and when it was made, on each `player.v1.InternalService/GetAccounts` it answers | `players/rpc_account_reader` |
| `player` | `auth.v1.InternalService/SearchEmails` | the identities holding a verified address that contains a text, on each operator's `AdminService/SearchPlayersByEmail` | `search_players_by_email_handler/email_matches_query` |
| `progression` | `player.v1.InternalService/GetAccounts` | whether an account is linked and when it was made: one account on each title award (`StatsChanged`, a finale's fighter), a page once per page of a title reconciliation | `accounts/rpc_player_accounts` |
| `chat` | `player.v1.InternalService/IntroducePlayer` | who posts, on each `SendMessage`: a guest (its code drawn the first time, no GIF) or not, and again while raid mode runs; the name a mute line keeps, once per `AccountMuted`; whether a reported account is an admin, once per report the judge reads | `messages/rpc_player_authors` |
| `chat` | `player.v1.InternalService/GetPlayers` | who wrote each message of a page, for the operator, once per `ListMessages`. The page reads every name it shows itself (`player.v1.PlayerService/GetNameplates`): until 2026-11-06 the chat asked once per `GetHistory` and per `React` too, only to copy the names | `list_messages_handler/messages_query/rpc_player_authors` |
| `scoring` | `planet.v1.InternalService/GetTerritories` | the tiles each country holds and the size of the map, once when a round is closed to score it, and for each read of an open round's live standings (every 10s while a stream follows it, and each `GetRound`) | `books/rpc_planet_territories`, for both |
| `support` | `player.v1.InternalService/GetPlayers` | the name of both accounts of each report of a page, on each `ListReports` | `list_reports_handler/reports_query/rpc_players` |
| `auth`'s admin gate, which `main` builds | `auth.v1.InternalService/GetOperator` | who calls the admin listener, and whether that account operates, on each admin call | `admingate/admission/rpc_operators` |
| `auth`'s admin gate | `auth.v1.InternalService/GetTokenOperator` | who an app's access token calls as, and whether that account still operates, on each admin call that carries one | `admingate/admission/rpc_operators` |
| `mcp` | `auth.v1.InternalService/GetTokenOperator` | the same, on each MCP request, so a lapsed token is a 401 that sends Claude to refresh | `tools/rpc_token_holders` |
| `progression` | `planet.v1.InternalService/GetAccountTakes` | each account of a page's takes before its bound and the events a revert forgot, from the ledger, once per page of an operator's `AdminService/BackfillTakesByCountry` | `takes_by_country/rpc_planet_account_takes` |
| `progression` | `planet.v1.InternalService/GetPlayDays` | the UTC days each account of a page took a tile on, from the ledger, once per page of an operator's `AdminService/BackfillDaysPlayed` | `stats/rpc_planet_play_days` |
| `progression` | `scoring.v1.InternalService/GetTable` and `GetRoundPlayers` | a season's closed table and its finale's fighters, once per `SeasonEnded` heard (and per try again) | `finales/rpc_scoring_finales` |
| `missions` | `planet.v1.InternalService/GetTerritories` and `GetCountrySizes` | what each flag holds, where and its shields, and how many tiles of land each country has, once per account and day and once per flag and day, to draw the missions | `missions/rpc_planet_world` |
| `missions` | `planet.v1.InternalService/GetAllegianceOf` | the flag an account pledged, once per account and day, to draw its missions, and on each `GetMissions`, for its flag's mission | `missions/rpc_planet_allegiance` |
| `missions` | `player.v1.InternalService/GetAccounts` | whether an account is signed in, when a fact finishes one of its missions or a sign-in is heard | `missions/rpc_player_accounts` |
| `chat` | `planet.v1.InternalService/GetAllegianceOf` | the flag an account plays for, on each call to a flag's room: a post, a reaction, a history, a seen mark, a stream | `messages/rpc_planet_flags` |
| `alerts` | `planet.v1.InternalService/GetAllegianceOf` | the flag an account pledged, once per join of an account not linked yet, for the role it joins the server with, and once per member a `LinkMembers` links | `links/rpc_planet_allegiance` |
| `alerts` | `auth.v1.InternalService/GetDiscordGrant` | the account, the Discord user and the token a Discord sign-in traded, once per `DiscordJoinGranted` heard (and per try again), to join the game's Discord server; `NotFound` once auth keeps it no more. Alerts asks auth, not player, on purpose: the token is a secret auth never puts on Redis, and player would only carry it | `links/rpc_auth_grants` |
| `alerts` | `auth.v1.InternalService/GetDiscordUsers` | every account signed in with Discord and its Discord user, a page of 100 at a time, on each operator's `LinkMembers` | `links/rpc_auth_discord_accounts` |
| `clips` | `planet.v1.InternalService/GetLedger` | who took which tile in a run's window, page after page, on each `MakeCast` | `casts/rpc_planet_ledger` |
| `clips` | `player.v1.InternalService/GetPlayers` | the name each of those accounts may be shown under in the clips, on each `MakeCast` | `casts/rpc_player_names` |
| `boxes` | `planet.v1.InternalService/GetFreeze` | whether the map takes no play (planet's frozen set, an arena's freeze), on each `ClaimBox` the boxes' own frozen set does not refuse | `boxesv1controller/rpc_planet_freeze` |
| `bonuses` | `planet.v1.InternalService/GrantCharges` | what a box caught, a right answer or a guest's first sign-in grants, once per grant id: a box's or an answer's kept 10 minutes in memory, a refill's for good in `charge_grants` (`lasting`) | `bonuses/rpc_planet_wallet` |
| `quizzes` | `planet.v1.InternalService/GetFreeze` | the same, on each `OpenQuiz` and `AnswerQuiz` the quizzes' own frozen set does not refuse | `quizzesv1controller/rpc_planet_freeze` |
| `quizzes` | `planet.v1.InternalService/GetTerritories` | each flag's share of the map, every 10 s, for the quiz's lean | `bank/rpc_planet_shares` |
| `gamemaster` | `planet.v1.InternalService/GetRuleSetNames`, `antibot.v1.InternalService/GetRuleSetNames`, `boxes.v1`, `bonuses.v1` and `quizzes.v1.InternalService/GetRuleSetNames` | the rule sets each module keeps, on each schedule entry an operator adds or edits | `schedule/rpc_planet_rule_sets`, `schedule/rpc_antibot_rule_sets`, `schedule/rpc_boxes_rule_sets`, `schedule/rpc_bonuses_rule_sets`, `schedule/rpc_quizzes_rule_sets` |
| `gamemaster` | `planet.v1.InternalService/GetRuleSet` | whether a battle's set makes an arena battle (`arena.on`), once per battle as it starts | `arenas/rpc_planet_arenas` |
| `gamemaster` | scoring's, planet's, the antibot's, the boxes', the bonuses' and the quizzes' calls that change something (`OpenBook` to `CloseBook`, `OpenArena`, `CloseArena`, `ResetMap`, `PlayRuleSet`) | each as it is due, until answered: see [The gamemaster's calls](#the-gamemasters-calls) | `moments/rpc_scoring_books`, `arenas/rpc_planet_arenas`, `season/rpc_planet_resets`, `schedule/rpc_rule_set_plays` |
| `gamemaster` | `planet.v1.InternalService/GetMapHistory` | the map every step of an ended season, or of its finale, once per part when the map after the season is reset, for its snapshot (see [The gamemaster](gamemaster.md#an-ended-seasons-replay)) | `replays/rpc_planet_histories` |
| `gamemaster` | `planet.v1.InternalService/GetLedgerTotals` | the ledger's totals over an ended season's window, once per season and process, on the first `GetSeasonTotals` | `get_season_totals_handler/season_totals_query` |
| `promo` | `planet.v1.InternalService/GetRuleSetNames` and `GetRuleSet`, `bonuses.v1`, `boxes.v1` and `quizzes.v1.InternalService/GetRuleSet` | the sets planet keeps, on each `SaveCards` and `GetCards`; the values a set plays, planet's, the bonuses', the boxes' and the quizzes' sets of the same name (`{bonuses.…}`, `{boxes.…}`, `{quizzes.…}`), on each teaser read and once per set with cards on each `GetCards` | `cards/rpc_rule_sets` |
| `promo` | `gamemaster.v1.InternalService/GetBattle` | the set and the points' times a battle plays, by its entry's id or its finale's round, on each teaser read | `get_teaser_handler/teaser_query/rpc_gamemaster_battles` |
| `promo` | `scoring.v1.InternalService/GetRankPoints` | what each rank of a round of a battle's times scores, on each teaser read with cards, and for a ×3 battle on each `GetCards` | `placeholders/rpc_scoring_points` |
| `promo` | `flags.v1.InternalService/ListUnpaidSubmissions` | the submissions approved in the last 30 days and not paid for whose name no other flag holds, its `flag-waiting` audience, once per round of the marketing mails (every 10 minutes) and per `PreviewMail` of a player | `audiences/rpc_flags_waiting` |
| `promo` | `shop.v1.InternalService/GetSale` | the plans and the sale running, once per round, `PreviewMail`, `SendTestMail` and `ListDueMails` | `sales/rpc_shop_sale` |
| `promo` | `shop.v1.InternalService/GetSourceFunnel` | the Stripe pages opened and paid per source (`mail:<mail id>`), once per `ListMailings` for the mails it lists | `list_mailings_handler/mailings_query/rpc_shop_funnel` |
| `promo` | `player.v1.InternalService/GetLeaving`, `GetLanguages` and `GetEmail` | which accounts of a round are leaving, once per round for every account it may touch; the language of the round's mails, once; each mail's address, and the operator's for `SendTestMail` | `departures/rpc_player_leaving`, `mails/rpc_player` |
| `vandalsquad` | `planet.v1.InternalService/GetLedger` | the takes of the last hour, page after page, once a minute: what each player painted | `graffiti/rpc_planet` |
| `vandalsquad` | `planet.v1.InternalService/GetTiles` | each tile's flag, holder, place and neighbours: every tile its players painted in the last hour, once a minute, then the tiles around each drawing that reads as a swastika | `graffiti/rpc_planet` |
| `announcements` | `scoring.v1.InternalService/GetRound` and `GetTable` | a round's results or a book's table, by the id a gamemaster event names, to announce a podium or a champion | `lines/rpc_scoring_results` |
| `announcements` | `player.v1.InternalService/IntroducePlayer` | the name a line keeps of who dropped a bomb, called a rally or moved its tiles, once per `BombLanded`, `RallyCalled` and `TilesMoved` | `lines/rpc_player_names` |
| `announcements` | `chat.v1.InternalService/PostAnnouncement` | a line to show in the chat, under the id of the fact it tells, once per fact it announces: see [The announcements](announcements.md) | `lines/rpc_chat_poster` |

**The session key is the platform's, not a module's call.** Checking a click token is the same in every module (the `cpsession` format is the shared kernel), so `cpbootstrap` builds one `shared/cpsessionverifier` and hands it to every module as `props.Sessions`: no module dials auth for the key, and the process asks for it once, not once per module. Until 2026-11-04 nine modules each built their own, and each asked auth once.

- **Each module's data stays in one place.** The caller holds an address, never the other module's config block, pool, objects or root package. The seed is read by `auth` and nothing else.
- **`Dial` is the one place that knows the transport is loopback HTTP.** Moving to unix sockets changes the listener and `internalDialer`, and no module.
- **`Dial` fails with no internal listener**, and a module that calls another refuses the boot. `props.Sessions` is the exception: it dials when it first fetches the key, once per process. An internal service with no listener is not served, and logged, like an admin one.
- **The error net and the drain wrap internal services too.**
- **What travels is a public key**, which is the point: a holder can check a token and cannot mint one, so the hop carries nothing worth stealing. Under the HMAC this replaced there was no such thing to send.
- `TestAModuleCallsAnotherOverTheInternalListener` pins the path, `TestAnInternalServiceIsNotOnThePublicRouter` pins that Caddy cannot reach it.

The proto sits beside the public one in the module's package (`proto/auth/v1/internal.proto`), as `admin.proto` does, and the frontend generates it too without using it.

**The loopback rule is for synchronous calls, and it exists to stop one module loading another's config.** A caller that needs an answer has to reach the module that holds the data. Done in process, that is how `planet` once built a signer off `auth`'s secret and how a key ends up duplicated across blocks in the file. The listener makes the caller hold an address and nothing else.

## Telling other modules what happened

**Over Redis Streams.** An emitter publishes an event and never knows who listens, so it has no reason to load a listener's config, and the problem the loopback rule solves does not arise. Redis keeps what was published until every subscriber has handled it: a restart, a crash or a slow subscriber loses nothing that reached it.

- **The payload is a proto-generated message**, declared in the emitter's proto package (`proto/<name>/v1/events.proto`), and travels as its protobuf bytes. A subscriber imports `generated/proto`, never the emitter's root package, which would also hand it the emitter's `Config`.
- **One stream per type of event** (`events:planet.v1.TilesTaken`), not per emitter: a subscriber hears one type, so it reads only that one, and each stream is trimmed at the pace of its own subscribers. In one stream per emitter, the 40k takes a day would push planet's rare bombs out of the trim window.
- **One consumer group per subscriber**, so each gets every event, in its own copy, in its own runner. No subscriber code runs in the emitter's stack trace: a click waits on one `XADD`, never on a listener.
- **Delivery is at least once, in any order, sometimes late, and every listener is written for it**: see [Every listener takes a fact twice, late or out of order](#every-listener-takes-a-fact-twice-late-or-out-of-order). Today's bus does hand one subscriber one stream's events in order, but that is how it retries now, not a promise. A handler's error is tried again in place after `redis.retryAfter` (2s), doubling up to 64 times that, and the events behind it wait. After `redis.maxDeliveries` (8, about four minutes) the event is buried in `events:dead` with its subscriber and the next one is read. That is to change: see [How long a fact is tried](#how-long-a-fact-is-tried). A crash leaves what was read pending; the next boot takes it back first (`XAUTOCLAIM` from `0-0`, whatever consumer held it), before anything new.
- **So a handler sometimes runs twice, and must be safe to.** The bus does not dedupe: no event id, no inbox table. **The domain models the uncertainty**: a fact that may come twice carries the identity of what happened, and the receiver's own state remembers what it applied. See [Idempotent receivers](#idempotent-receivers).
- **A publish Redis does not take is lost, and counted** (`events_unpublished_total{event}`). A fact whose loss would leave two modules disagreeing for good goes through an outbox instead — see [What may not be lost](#what-may-not-be-lost-the-outbox).
- **No two modules are linked both ways.** A module depends on another when its code speaks the other's proto package: it calls it, hears its events or sends it commands; `cmd/api/modules_test.go` refuses a cycle (see [Bounded contexts](bounded-contexts.md)). `chat` asks `player` who posts, so `player` is upstream of `chat`; `chat` publishes `MessageSent`, which `progression` hears, so `chat` is upstream of `progression`. Until 2026-11-04 `player` heard `MessageSent` itself, and the two were linked both ways: that and two cycles like it are why progression left player (see [Progression](progression.md#why-a-module-of-its-own)). The context where a thing happens publishes it in its own language, and the listener translates it at its edge (`message_sent_subscriber`), as it does `TilesTaken`. A downstream module never calls its upstream to report a fact instead.
- **A downstream module that must make its upstream act calls it, in the upstream's language**, from its own subscriber to its own fact. See [Asking another module to change something: a call](#asking-another-module-to-change-something-a-call). The upstream never names it. The antibot, downstream of planet, still sends planet `RefuseCaller` and `AdmitCaller` as commands through its outbox (`bans/outbox_planet_enforcer`), from before that rule.

**Each module builds its own connection, as it builds its own pool.** `cpbootstrap` knows nothing of Redis. The reusable parts live in `shared/cpredis`, and a module's `Config` declares a `redis` block (`cpredis.Config`). Every module's block names the same Redis — `TestEveryModuleOfProductionTalksToTheSameRedis` pins it for the production file. Right after its migrations, a module calls `cpredis.New(config.Redis, props.Metrics)` then `ConnectCtx`, which pings: a module that cannot reach Redis refuses the boot.

- **`Publish(events...)`** is one pipelined `XADD` per call, bounded by `redis.publishTimeout` (500ms), and never fails to its caller: what Redis did not take is counted. **`Send(ctx, events...)`** is the same with an error, for a relay that keeps the events until they are sent.
- **`cpredis.Subscribe[T](ctx, streams, name, handler)`** creates group `name` on the stream of type `T` and answers the `Runner` that reads it and calls `handler.Handle(ctx, event)`. The module adds that runner. A second subscriber of one type with the same name on one connection refuses the boot.
- **`cpredis.SubscribeBatch[T](ctx, streams, name, handler)`** is the same for a `BatchHandler`, whose `HandleBatch(ctx, events)` takes what one read gave (100 events at most, in the stream's order) and is acked with one `XACK`: a subscriber that writes per account or per round groups the batch and writes each group once. **A batch that fails is handled again one event at a time**, each tried again in place and buried alone as below, so the order holds and one poison event never holds the rest; a handler must be safe to run again on any slice of a batch, which the marks of [Idempotent receivers](#idempotent-receivers) give. Planet's takes and shields struck are heard this way (2026-11-07).
- **A group is made from the start of the stream**, and an existing one is kept: what another module published before this one subscribed is read too, so the order of modules in `cmd/api` does not matter. A publish always adds to the stream, since no module knows every subscriber. **So a group keeps its name when its module is renamed**: a new name is a new group, which reads the stream again from its start. The scoring module's groups on `TilesTaken` are still `seasons-standings` and `seasons-rounds`, and the groups progression took from player are still `player-stats…`, `player-titles` and `player-finale-fights`.
- **The start of a stream is what the trim left of it**, not every event ever told: an event every group of the stream handled is gone within a minute (below). So a subscriber that moves from one event to another loses what its old group had not handled and its new stream no longer holds, unless the emitter tells it again. When the modules moved from `auth.v1.AccountDeleted` to `player.v1.PlayerForgotten` on 2026-11-04, player read auth's stream again under a new group to tell each deletion again: see [Player](player.md#the-deploy-that-moved-the-others-to-players-events).
- **An event that moves to another package keeps its groups, and they read what the old stream held first**:
  `cpredis.SubscribeMoved[T](ctx, streams, from, name, handler)`, for an event that moved with its fields and numbers,
  so the old payload decodes as `T`. If group `name` exists on `events:<from>`, the runner first handles what that group
  left there (pending, then unread), as `T`, and only then reads `events:<T>` under the same name; a group that never
  read the old stream, or an old stream deleted, starts on the new one. Nothing told before the move is lost, and a
  receiver's marks see the old facts before the new. The offers' facts moved so on 2026-11-11, from `planet.v1` to
  `bonuses.v1` (`BonusClaimed`, `QuizAnswered`, `BoxCaught`, `BoxLapsed`, `ForeignBoxClaimed`): missions'
  `missions-boxes` and `missions-answers`, progression's `player-stats-bonuses` and `player-stats-quizzes`, and the
  antibot's `antibot-boxes-caught`, `-lapsed` and `-foreign` subscribe so. `FlagMissionDone` moved on 2026-12-02, from `missions.v1`
  to `flagmissions.v1`: the announcements' `chat-announcements-flag-missions` reads `events:missions.v1.FlagMissionDone`
  first. `QuizAnswered` moved again on 2026-11-13, from
  `bonuses.v1` to `quizzes.v1`: `missions-answers` and `player-stats-quizzes` read `events:bonuses.v1.QuizAnswered`
  first. The offers' new `bonuses-right-answers`, which pays a right answer, reads only the new stream: an answer told
  before was paid as it was answered. `BonusClaimed` and the box facts moved again on 2026-11-15, from `bonuses.v1` to
  `boxes.v1` (`BonusClaimed` as `BoxClaimed`, with its two fields): `missions-boxes`, `player-stats-bonuses` and the three
  antibot groups read the bonuses module's streams first; the bonuses module's new `bonuses-boxes`, which pays a box,
  reads only the new stream. Each facts log stamps its first fact past the one before's last (one wall clock), so the
  antibot's marks skip none. `moved_test.go` pins it.
- **A group nobody subscribes with any more stays**, and holds its stream's trim back to `redis.maxLen`. A renamed or removed subscriber needs `XGROUP DESTROY events:<type> <old name>` by hand once the release is out, and a stream nobody publishes to any more a `DEL`. The split of progression from player left three groups and a stream: see [The deploy that split it](progression.md#the-deploy-that-split-it). The move to player's events left thirteen groups on auth's streams: see [Player](player.md#the-deploy-that-moved-the-others-to-players-events). The move to one fact per act (2026-11-07) left `events:planet.v1.TileTaken` and `events:planet.v1.ShieldStruck` with their groups: a `DEL` of each once the release is out. The move of the offers' facts (2026-11-11) leaves seven groups on five of planet's streams, once each has read what it left there: `XGROUP DESTROY` of `missions-boxes` and `player-stats-bonuses` on `events:planet.v1.BonusClaimed`, of `missions-answers` and `player-stats-quizzes` on `events:planet.v1.QuizAnswered`, and of `antibot-boxes-caught`, `-lapsed` and `-foreign` on `events:planet.v1.BoxCaught`, `BoxLapsed` and `ForeignBoxClaimed`, then a `DEL` of the five streams; a later release drops the `SubscribeMoved` calls. The move of `QuizAnswered` to the quizzes (2026-11-13) leaves `missions-answers` and `player-stats-quizzes` on `events:bonuses.v1.QuizAnswered`: an `XGROUP DESTROY` of each, then a `DEL` of the stream. The move of the boxes (2026-11-15) leaves `missions-boxes` and `player-stats-bonuses` on `events:bonuses.v1.BonusClaimed`, and `antibot-boxes-caught`, `-lapsed` and `-foreign` on `events:bonuses.v1.BoxCaught`, `BoxLapsed` and `ForeignBoxClaimed`: an `XGROUP DESTROY` of each, then a `DEL` of the four streams. `bonuses-clicks` kept its name in the boxes module, so it leaves nothing. The move of the flag missions (2026-12-02) leaves `chat-announcements-flag-missions` on `events:missions.v1.FlagMissionDone`: an `XGROUP DESTROY`, then a `DEL` of the stream. `missions-flag-takes` and `missions-flag-strikes` kept their names in the flag missions' module, so they leave nothing. The players' missions left the days the same day: `XGROUP DESTROY events:gamemaster.v1.DayStarted missions-days`.
- **Memory is bounded twice.** Every minute each subscription cuts its stream (`XTRIM MINID ~`) to the oldest entry one of the stream's groups has not handled, so a stream holds only what is still in hand while every subscriber keeps up. And each `XADD` caps its stream at `redis.maxLen` (100k entries), for a stream whose subscriber stopped. **That cap drops entries no group read**, whatever the groups (Redis 7.4 has no `ACKED` trim), which is why a fact is one entry per act and not one per tile: when planet told one `TileTaken` per tile, an enclose of a continent alone was more than 100k entries (see [Enclose](enclose.md#giant-pockets-measured-2026-11-07)). Redis runs with 64 MB and `noeviction`: a full Redis refuses events, counted as unpublished, rather than drop unread ones.
- **Metrics**: `events_failed_total{event, subscriber}` what a handler refused, `events_dead_total{event, subscriber}` what was buried, `events_lag{event, subscriber}` what is in the stream unread, `events_pending{event, subscriber}` what was read and not acked (read from `XINFO GROUPS` at each scrape), and `events_unpublished_total{event}`, one counter every module's connection shares. The bus logs nothing: a subscriber that wants a log line wraps its handler in a decorator (`player`'s `log_subscriber`).
- **At shutdown** a runner finishes and acks what it read, reads what is left without waiting (ten batches at most), and stops; what it does not reach waits in Redis for the next boot. A handler runs on a context the shutdown does not cancel. A store a handler writes to must outlive it: `cpredis.CloseAfter(streams, logger, runners...)` closes the client once the module's subscribers returned, inside `cppg.CloseAfter`, which closes the pool after that.
- **Tests:** `redis_test.go` runs against a real Redis (`cpredistest`, behind the tag, one `redis:7.4-alpine` container for the package, emptied before each test), each module on its own connection: every module reads every event in order though it subscribed after the publish, a copy each, no subscriber code in the publisher's stack trace, a duplicate name refused, no Redis refuses the connection, a failure tried again before the events behind it, a poison event buried where `XRANGE events:dead` shows it, what a crash left pending handled first at the next boot, the shutdown, a batch subscriber handed what one read gave at once, and a failed batch handled again one event at a time with its poison event buried alone. `subscription_test.go` pins the trim, through the group `export_test.go` hands it. `cpredis.RecordedEvents` (behind the tag) stands in for the bus where a use case only publishes.

### Every listener takes a fact twice, late or out of order

**This is the first rule of every subscriber, of every handler of a call made from one, and of every endpoint another
system posts to, such as Stripe's webhooks** (the owner, 2026-11-29, after Vaughn Vernon's talk *Modeling Uncertainty*).
The domain welcomes the disorder instead of the infrastructure fixing it. In a game where many players act at once,
things do not happen in the order a story would tell them, and the model says so. Modules talk asynchronously, and a
listener accepts all that comes with it:

- **At least once.** Any fact may come again after it was applied, and the second time changes nothing. The table
  below says how each listener does it.
- **In any order, even on one stream.** Two types of fact are two streams with no order between them. A fact tried
  again later comes after the ones read since. A crash, a redelivery or a change to the retries reorders one stream
  too. A listener never reads "later on the stream" as "happened later".
- **Late.** A fact may come long after it happened, once the state it speaks of has moved on.
- **No barrier puts the facts back in order.** No sequence number to wait on, no fact held back until the one before
  it lands, and no error answered only so that a retry waits for the missing fact. A retry spent waiting is a barrier,
  and its window runs out.
- **The domain records what it hears and reacts to what it can.** A listener decides by what each fact names and by
  what it already knows, never by when the fact arrives: the identity of what happened (a payment, a grant, a report),
  the time it was decided at (the latest decision wins), and its own record of what it applied. A fact that comes
  before the one it follows is kept for what it is, so the later one finds it:
  - a take-back heard before its grant is kept (`flags.time_takebacks`), and the grant then grants nothing. Built.
  - a revert's forgotten takes heard before the takes come off a player's takes by country at once, below zero, and
    the takes bring them back (`progression-takes-by-country-reverts`). Built.
  - an account heard deleted before it was heard created is kept as deleted, and its creation is dropped when it
    comes. An example, not built.
- **The states the disorder makes are states of the model**, named like any other (refunded before paid, deleted
  before created), not errors.
- **Each listener's tests deliver its facts twice and in the other order.**

**The shop breaks this rule for Stripe's refunds, from before it.** A refund told before the payment it refunds is
taken for another sale's (`take_back_usecase`, an unknown intent) and its event is marked handled. The payment, told
after, then grants its time anyway.

**The listeners that need their stream in order break this rule, from before it.** Each keeps a mark past the last fact
it counted and skips anything below it, so a fact that came late would be lost: progression's `player-stats`,
`player-stats-bombs`, `-fortifies`, `-messages`, `-bonuses` and `-quizzes`; scoring's `seasons-standings` and
`seasons-rounds`; missions' `missions-progress`, `-bombs`, `-shields`, `-fortifies`, `-boxes`, `-answers`,
`-flag-takes` and `-flag-strikes`; and the antibot's `antibot-clicks`, `-map-reads`, `-streams` and `-boxes-*` (see
[Idempotent receivers](#idempotent-receivers)). Until each one is changed, its subscription keeps today's in-place
retry, the only thing that keeps its stream in order.

### How long a fact is tried

**A fact is tried for as long as it is worth, up to 24 hours, set per subscription, and a fact that fails holds up no
other** (the owner, 2026-11-29). Eight deliveries over about four minutes buries a payment's grant during a five-minute
outage.

- **Each subscription names its window**: how long its facts are tried before they are buried in `events:dead`. That
  can be minutes for a fact the next one repairs, and up to 24 hours for one that moves money or opens a flag.
- **A fact that fails stays pending, and the subscriber reads on.** Redis keeps it in the group's pending list with its
  delivery count. The subscriber takes it back once its wait has passed (`XAUTOCLAIM` by idle time), the wait doubling
  each time, and buries it when its window runs out. Meanwhile the facts behind it are handled, which [the listeners'
  first rule](#every-listener-takes-a-fact-twice-late-or-out-of-order) allows.
- **A refusal for good is not a failure**: the handler records what it means and the fact is acked (see [Asking
  another module to change something: a call](#asking-another-module-to-change-something-a-call)).
- **A buried fact is an incident.** `events_dead_total` counts it, but no alert watches it yet: production's dead
  letters are read by hand ([deploy/vps/README.md](../../../deploy/vps/README.md)).
- **Not built yet.** Today every subscription on a connection retries in place, holding up the facts behind it,
  `redis.maxDeliveries` times (8, from the connection's config), about four minutes in all. The listeners that need
  their stream in order (above) keep that until they are changed.

### Idempotent receivers

| subscriber | why a second delivery changes nothing |
|---|---|
| `player-stats`, `player-stats-bombs`, `player-stats-fortifies` (progression's) | `planet` tells its map facts in ledger order with their `position`, and each take with its `index` in its event. The stats row keeps a mark past the last take, bomb and fortify it counted (`stats.Counted`); one below it was counted already. A take's mark is its position and index (`stats.TakeMark`): a spread or an enclose is one ledger event, at one position, that holds several takes, and a batch's takes of one account are folded in order in one write |
| `progression-takes-by-country`, `progression-takes-by-country-reverts` | each change is a sum applied once by its fact's identity, in any order: a take by its position and first index (`takes_by_country_takes`, kept 48 hours of the account's play; an older take is not counted), a forgotten event by its position (`takes_by_country_forgotten`, for good); a revert told before its takes leaves the count below zero until they come (see [Progression](progression.md#takes-by-country)) |
| `player-stats-messages`, `player-stats-bonuses`, `player-stats-quizzes` | the same with the time of the last message, box and right answer counted, compared to the microsecond postgres keeps |
| `player-stats-missions` | `missions.v1.MissionsPaid` says how many missions the account was paid in all; the stats keep the highest number heard |
| `progression-stats-missions-done` | `missions.v1.MissionsDone` says each kind's missions done in all and their goals; the stats keep each kind's highest |
| `coins-missions-done` | the same event; the wallet keeps each kind's goals paid and pays only past them, and the ledger refuses the entry of totals told twice (see [Coins](coins.md)) |
| `coins-offers-bought` | the purchase keeps whether it was delivered: told again, it calls the item's keeper (planet or progression) with the same grant id, which answers the same `kept`, and the delivered purchase pays nothing back twice (`purchases.ErrDelivered`) |
| `progression-levels` | the level only goes up (`levels.Store.Raise`): a fact told again reaches the level kept, and nothing is written |
| `seasons-standings` | the tally keeps the position and index past the last take it counted (`standings.Tally.TakesBelow`: two columns of each contributions row, the highest pair is the tally's), written with each account's takes of a batch in one transaction per book; a batch told again, or one event at a time after it failed, finds its takes under the mark |
| `seasons-rounds` | each round keeps the position and index past the last take it counted (`rounds.counted_takes_below`, `counted_takes_below_index`), locked and moved in the one transaction that counts a batch's takes past it (`books.TakeMark.Uncounted`) |
| `missions-progress` | an account's day keeps the position and index past the last take it counted (`missions.Counted.TakesBelow`, `mission_sheets.counted_takes_below`, `counted_takes_below_index`), moved in the one transaction that counts the account's takes of a batch for that day; the index goes on across an event's parts, so a batch told again, whole or one event at a time after a failure, counts nothing twice |
| `missions-bombs`, `missions-shields`, `missions-fortifies` | an account's day keeps the position after the last bomb, shield and fortify it counted (`missions.Counted`, `mission_sheets.counted_*_below`) |
| `missions-boxes`, `missions-answers` | the same with the time of the last box and right answer counted, to the microsecond |
| `flagmissions-days` | keeps each day by its round's id (`days`): told twice, the same row (`missions-days` did for the players' missions until 2026-12-02) |
| `missions-flag-takes`, `missions-flag-strikes` | a flag's day keeps the position and index past the last take it counted (`flag_days.counted_takes_below`, `counted_takes_below_index`) and past the last shield broken (`counted_strikes_below`, `counted_strikes_below_index`), moved in the one transaction that counts the flag's takes or strikes of a batch for that day; the flag's mission is done once (`flag_missions.done`), so its points and its word are recorded once however the batch is split |
| `missions-signed-in` | pays only the missions not paid yet (`mission_payments`) |
| `player-sign-ins` | tells the sign-in again, which `missions-signed-in` pays once |
| `missions-streams` | wakes the account's open streams, which read the day again: a second read sends the same day |
| `planet`'s `planet.v1.GrantCharges` handler | keeps each `grant_id` it applied, in the transaction of the grant (`charge_grants`) |
| `planet-charges-players` (the offers', planet's name kept) | pays through planet's `GrantCharges` with `lasting`, which keeps the account's sign-in grant id (`bonuses.SignInGrantOf`) in `charge_grants`, in the transaction of the grant |
| `bonuses-clicks` (the boxes', the name kept), `quizzes-clicks` | a click moves its caller's last click to its `tried_at` only forward, and a newcomer is welcomed once (`Registry.newcomers`): a click heard again changes nothing |
| `bonuses-right-answers`, `bonuses-boxes` | pays through planet's `GrantCharges` under the quiz's or the box's token (`bonuses.OfferGrantOf`), which planet keeps ten minutes in memory: an answer or a catch told again within them is paid once |
| `chat-announcements-*` (the announcements module's, the chat's names kept; `chat-announcements-mutes`, the chat's own) | an announcement is named after the fact it tells (the bomb's, the fortify's or the knock-out's ledger position, the mute's id, the round's season and number, the champion's season, the flag mission's id), and the chat keeps it with `AppendOnce` (`chat.v1.InternalService/PostAnnouncement`, under that id): a second one is neither kept nor shown |
| `player-titles`, `player-finale-fights` (progression's) | grants only what the account does not hold; a fight recorded again takes the same answer |
| `progression-nameplates` | keeps a nameplate with an insert that ignores a second |
| `progression-departures-leaving`, `progression-departures-returns` | each event names when it was decided; the departure keeps the latest, as player's does |
| `progression-*-forgotten` | deletes what is left, which is nothing the second time (`progression-levels-forgotten` too) |
| `scoring-players` | keeps a player with an insert that ignores a second |
| `scoring-departures-leaving`, `scoring-departures-returns` | each event names when it was decided; the departure keeps the latest, as player's does |
| `scoring-players-forgotten`, `scoring-departures-forgotten` | deletes what is left, which is nothing the second time |
| `promo-departures-leaving`, `promo-departures-returns` | each event names when it was decided; the departure keeps the latest, as player's does, so one told again, or a leaving heard after a later return from the other stream, changes nothing |
| `promo-optouts-forgotten`, `promo-keys-forgotten`, `promo-departures-forgotten`, `promo-sequences-forgotten`, `promo-mailings-forgotten`, `promo-bounces-forgotten` | deletes what is left, which is nothing the second time |
| `player-names-sign-ins` | names only an account that has no name |
| `player-past-names` | keeps one row per account and time left (`past_names_account_idx`, an insert that ignores a second), and nothing for an account forgotten since |
| each `AccountDeleted` and `PlayerForgotten` subscriber | deletes or blanks what is left, which is nothing the second time; `player-profiles-accounts` tells `PlayerForgotten` again, which each of those handles the same way |
| `player-presence-*` | moves or forgets a visit in memory; a second time finds nothing to move |
| `player-departures-requests`, `player-departures-restores` | each event names when it was decided; the departure keeps the latest (`departures.Departure.Decided`), so one told again, or a request heard after a later restore from the other stream, changes nothing |
| `antibot-clicks`, `antibot-map-reads`, `antibot-streams`, `antibot-boxes-*` | planet tells each kind of fact at a later time than the one before (`facts.Log`), from one sender, and the boxes the box facts, from their own log. The listener keeps the latest time it heard of each kind (`listener.Marks`), saved with the evidence as of the same moment, and skips a fact at or before it |
| `commands:planet.v1.RefuseCaller`, `commands:planet.v1.AdmitCaller` (planet's `handler`) | each command names when it was decided; planet keeps the latest decision on each caller (`refusals.Refusal.Decided`), so a command sent again, or an older one from the other stream, changes nothing |
| `chat-rooms` | ends the open streams of the room an account left; a second delivery finds none open |
| `alerts-allegiances` | moves a link's role only when the pledged flag is not the role's already; a second delivery finds it moved |
| `alerts-attacks` | the watch forgets the attacker's takes once it found an attack, and a flag is pinged once in 3 hours (`attack_pings`), so a take told again finds no second attack |
| `alerts-battles`, `alerts-seasons` | keeps each start pinged by its round's or book's id (`start_pings`), in the transaction of the post |
| `alerts-reviews` | keeps each warning to the staff by its submission and cause (`review_posts`), in the transaction of the post |
| `flags-appeals-approved`, `flags-appeals-rejected` (the flags module's own) | an appeal is answered once, by a verdict at or after its ask (`Appeal.Answered`): told again, or the judge's rejection heard late, changes nothing |
| `alerts-forgotten` | takes the nickname off and deletes the link, which is nothing the second time |
| `alerts-names`, `alerts-names-leaving`, `alerts-names-returns` | each event names the account alone, and `links.Namer` asks player the name it shows now and renames only a user that does not wear it (`links.name`), so a second delivery, or one heard after a later one of another stream, changes nothing |
| `alerts-joins` | joins only an account not linked to that Discord user yet (`links.Link.Joins`); a second delivery finds the link the first kept, and names the user only if it does not wear its name yet. Auth keeps the grant for ten minutes and deletes nothing on a read, so a try again reads it again |
| `chat-judge-reports` | the judge keeps a judgement per report (`chat.judgements`, in the transaction that acts on it): a report told again finds it and does nothing; many reports of one message are judged once, by the first that judged it |
| `commands:bonuses.v1.PayLevelUp` (the bonuses module's `handler`) | fills every stack through planet's `FillCharges` under progression's `grant_id`, one per account and level, which planet keeps for good in `charge_grants` |
| `commands:bonuses.v1.KeepUnlocks` (the bonuses module's `handler`) | each command names the whole list and when it was decided; the bonuses module keeps the latest per account (`unlocks.Unlocks.Decided`), under an advisory lock, so one sent again, late or out of order changes nothing |
| `planet-flags-opened`, `planet-flags-closed` | each fact names when the flag was opened or closed; the catalog keeps the latest per flag (`catalog.Heard`), under an advisory lock, so a fact told again (at each boot) or older than the one kept changes nothing |
| `flags-streams-opened`, `flags-streams-closed` (the flags module's own) | each tells the open streams the flag as its table holds it now: told twice, a page merges the same flag twice; a fact decided before the boot is not told |
| `commands:support.v1.DecideReport` (support's `handler`) | the report's id is the command's: `SaveOnce` keeps a decision only for a report not decided yet, so one told again, or one the operator decided first, changes nothing |
| `commands:flags.v1.GrantTime`, `commands:flags.v1.TakeBackTime` (the flags module's `handler`) | each command names its payment (`grant_id`); the flags module keeps each grant and each taking back under an advisory lock on it (`flags.time_grants`, `flags.time_takebacks`), so a payment told again grants once, a refund told twice takes back once, and a refund heard before its payment leaves the payment granting nothing |

The marks need each source in order per account, which is why the map facts come from the ledger relay and not from each click: two clicks of one account could reach Redis in the other order. So they break [the listeners' first rule](#every-listener-takes-a-fact-twice-late-or-out-of-order), from before it. **What stays uncertain, on purpose**: two messages, boxes or answers of one account in the same microsecond, or a clock that jumps back, count once.

### What may not be lost: the outbox

A fact goes through an outbox when its loss would leave the modules disagreeing for good, with nothing to tell it again:

- `auth.v1.AccountDeleted`: a lost one keeps a deleted player's personal data in player, and in every module player tells `PlayerForgotten`. `purge_deletions_usecase`, `delete_account_usecase` (a guest's) and `prune_guests_usecase` record it in the transaction that deletes the account.
- `auth.v1.AccountDeletionRequested` and `AccountRestored`: a lost one leaves an account the player asked to delete shown to everybody, or one that came back hidden, for good. `delete_account_usecase` records the first in the transaction that marks the account, and `signin.Admitter` the second in the transaction that clears the mark.
- `auth.v1.SignedIn`: a lost one leaves a linked account with no username, shown as a guest, until its next sign-in, and the missions it finished as a guest that day unpaid. `signin.Admitter` records it in the transaction that saves the sign-in.
- `auth.v1.DiscordJoinGranted`: a lost one is a Discord sign-in that never joins the game's server, though the player
  gave leave to. `signin.Admitter` records it in the transaction that saves the sign-in and keeps the grant it names.
  It holds no token: the alerts module asks auth for it by the grant's id (`GetDiscordGrant`).
- `planet.v1.RefuseCaller` and `AdmitCaller`, from the antibot: a lost one leaves a ban the antibot keeps and planet never refuses, or a lifted one planet keeps refusing. `bans.Banner` records the command in the transaction that changes the ban row, under the ban's lock. At each rule set it takes, the first at boot, the antibot records one again for every running ban (`bans.Book.Restate`), so the bans running at a deploy reach planet's new table too, and a set that stops enforcing admits them.
- `gamemaster.v1.DayEnded`, `BattleEnded` and `SeasonEnded`: the gamemaster records each in the transaction that keeps what it heard from scoring, only when it is new, so the chat announces each podium and champion once.
- `gamemaster.v1.DayStarted`: the gamemaster records it in the transaction that keeps the day told (`told_days`), only when the day is new or its end moved, so missions keeps each day once.
- `gamemaster.v1.SeasonStarted` and `BattleStarted`: the gamemaster records each in the same transaction, keeping the season and the battle told (`told_seasons`, `told_battles`), only when new, so the alerts ping each start once.
- `player.v1.PlayerCreated`: a lost one is a new player that never gets its refill, nor a nameplate in progression, nor a rank on scoring's boards, since the profile is made once. `name_account_usecase` and `set_name_usecase` record it in the transaction that makes the profile.
- `player.v1.PlayerNamed`: a lost one leaves a Discord member under its old nickname until its next rename or the
  operator's `LinkMembers`, and a name clips never judged, hidden from the videos until its next cast or rename. `name_account_usecase`, `set_name_usecase` and `rename_player_usecase` record it in the
  transaction that saves the name.
- `player.v1.NameLeft`: a lost one is a name missing from its player's card for good, since it is told once. `set_name_usecase` records it with `PlayerNamed`, in the transaction that saves the name; player alone hears it.
- `player.v1.PlayerSignedIn`: a lost one is the missions a guest finished that day never paid, since that sign-in is told once. `tell_sign_in_usecase` records it on every `auth.v1.SignedIn`, in a transaction of its own.
- `player.v1.PlayerLeaving` and `PlayerReturned`: a lost one leaves progression showing the badges of an account player hides, or hiding one player shows again, and scoring ranking it or not, for good. `decide_departure_usecase` records one for every decision, in the transaction of the departure.
- `player.v1.PlayerForgotten`: a lost one keeps a deleted player's data for good in every module that hears it: its stats and titles in progression, its name on its takes in planet, its tallies in scoring, and the rest. `forget_account_usecase` records it in the transaction that deletes the profile and the guest code, for every account auth deleted.
- `quizzes.v1.QuizAnswered`: a lost right answer is a charge never paid, since the bonuses module pays it from the event.
  `answer_quiz_usecase` records it in a transaction of its own, right after the answer is settled.
- `boxes.v1.BoxClaimed`: a lost one is a box caught never paid, for the same reason. `claim_box_usecase` records it in a
  transaction of its own, right after the box is spent.
- `flagmissions.v1.FlagMissionDone` (`missions.v1.FlagMissionDone` until 2026-12-02): a flag's mission is done once, so
  a lost one is a line the chat never shows. The flag mission's use cases record it beside the `scoring.v1.GrantPoints` of its points, in the transaction that finishes it.
- `support.v1.PlayerReported`: a lost one is a report the chat's judge never reads, left to the operator's eyes alone.
  `report_player_usecase` records it in the transaction that keeps the report.
- `flags.v1.GrantTime` and `TakeBackTime`, commands from the shop: a lost one is a payment that never opened or kept
  its flag, or a refund that left its time on the flag. `pay_usecase` and `take_back_usecase` record each in the
  transaction that keeps the payment, and the relay sends them to the flags' command streams.
- `flags.v1.ReviewAsked`: a lost one is a flag that waits on the operator unseen, an appeal or a paid flag the judge
  left unsure, told once. `appeal_submission_usecase`, `keep_judgement_usecase` and `grant_time_usecase` record it in
  the transaction that reopens the submission, keeps the judgement or holds the payment.
- `flags.v1.FlagOpened` and `FlagClosed`: a lost one leaves planet refusing an open flag, or playing a closed one,
  for good. `open_flag_usecase` and `close_flag_usecase` record it in the transaction that keeps the flag, and
  `restate_flags_usecase` records every flag again at each boot (see [The flags module](flags.md)).
- `support.v1.DecideReport`, a command, and the `chat.v1.AccountMuted` of a mute the judge gave: a lost decision leaves a
  report open that the chat acted on, and a lost announcement a mute nobody saw. `judge_report_usecase` records both in
  the transaction that removes, mutes and keeps the judgement; the relay sends the command to support's stream and the
  event to the listeners (`redis_outbox_sender`), from one outbox.
- `missions.v1.MissionsPaid`: it is told with the payment it counts, so it shares the payment's transaction. The relay sends the flag missions' points as commands and it as an event (`redis_outbox_sender`), from one outbox.
- `coins.v1.OfferBought`: a lost one is coins debited for an item never granted nor paid back. `buy_usecase` records
  it in the transaction of the debit; the coins' own subscriber is its only listener and calls the item's keeper (see
  [Coins](coins.md#a-purchase)).
- `missions.v1.MissionsDone`: it is told in the transaction of the fact that finishes the mission, before the payroll; the operator's `RetellMissionsDone` records it again for every account with a mission done, a page of 500 per transaction.
- `bonuses.v1.KeepUnlocks`, a command from progression: a lost one is a kind a level unlocked that the bonuses never
  draw for the account, while their gates are on, until its next raise. `levels.Book` records it in the transaction that
  raises the level, and `ReconcileLevels` once per account of each page, in the page's transaction.
- `bonuses.v1.PayLevelUp`, a command from progression: a lost one is a level-up never paid, since a level is reached
  once. `levels.Book` records it beside `KeepUnlocks`, in the transaction that raises the level.
- **Not the gamemaster's calls** to scoring, planet, the antibot, the boxes, the bonuses module and the quizzes: each is an RPC answered at once, and the gamemaster
  keeps the answer in its own postgres right after the call (see [The gamemaster's calls](#the-gamemasters-calls)).
- **Not the bonuses module's payments** to planet (`planet.v1.InternalService/GrantCharges`): an RPC answered at once,
  once per grant id. The sign-in refill's `planet-charges-players`, the boxes' `bonuses-boxes` and the right answers'
  `bonuses-right-answers` subscribers try again, and planet grants each once (see [The bonuses](bonuses.md)).
- `planet.v1.ArenaFinished`: a lost one leaves a battle running on a frozen map until its end time, since an arena
  finishes once. `finish_arena_usecase` records it in the transaction that keeps the arena finished
  (`planet.finished_arenas`); planet's outbox (`planet.outbox`, relayed by `planet-outbox`) holds it alone. See [An
  arena that finishes before its end](arenas.md#an-arena-that-finishes-before-its-end-arenaendswhen).
- `planet.v1.TakesForgotten`: a lost one leaves a reverted take on a player's takes by country for good, since an event is forgotten
  once. The flush that forgets an event records its position in `planet.ledger_forgotten_untold`, in its transaction;
  `relay_forgotten_usecase` tells it, then deletes it (see [A revert erases the takes it
  forgot](revert-erasure.md#told-to-the-other-modules)).
- `planet.v1.TilesTaken`, `BombLanded`, `Fortified`, `FlagKnockedOut`, `ShieldPlaced` and `ShieldsStruck`: **the ledger is their outbox.** `ledger/usecases/relay_ledger_usecase` reads what the ledger flushed past `planet.ledger_relayed`, sends it, then moves the row. A take a hard kill loses before its flush is never told, so the stats and the standings never count what the ledger does not hold; a crash between the send and the move tells the batch again, which the marks make harmless. The migration put the row after the last take the old server had published. When the takes and the shields struck moved to one fact per ledger event (2026-11-07, `20261107200000_relay_takes_per_event`), a migration moved the row back to the first event of the last hour, so the new streams tell again what the old ones held unread, and the marks skip what was counted.

Not in an outbox, because a loss is harmless or the next event repairs it: `SignedOut` (the roster drops the visit when it expires), `MessageSent` (a stat short by one), an operator's `AccountMuted` (an announcement missed), `progression.v1.StatsChanged` (the next one grants the title), `planet.v1.AllegiancePledged` (a role or a room stream that follows the flag at the next pledge), `planet.v1.RallyCalled` (a line in the flag's room missed, never the rally), planet's facts about callers (`ClickTried` and the rest: a try or a read short, in a watchdog's window; and a click the boxes or the quizzes never hear, at worst a newcomer's dry click, whose early quiz waits for the next), and the boxes' box facts. Those go through each module's `facts.Relay`, which sends what its `facts.Log` holds every 100ms with `Publish`, in order: a crash loses the last 100ms of them.

**`shared/cpoutbox`** is the mechanism. **Recording an event is the use case's decision**: it opens a transaction and calls `Outbox.Record(ctx, events...)` beside its stores — see [Transactions](transactions.md). `cpoutbox.New(db).Record` inserts each event in the module's `outbox` table (`position bigserial`, `event outbox_event`, `payload bytea`) in the transaction `ctx` carries, and refuses outside one. `outbox_event` is an enum of the events that module keeps there, so a new one is a migration. `cpoutbox.NewRelay(name, db, streams, logger)` is a runner that, every second and once more at shutdown, locks the oldest rows (`FOR UPDATE SKIP LOCKED`, 100 at a time), `Send`s them in order and deletes them in the same transaction: Redis down keeps the rows for the next tick. A row that does not decode is dropped and logged rather than left to hold every row behind it. `cpoutbox/outbox_test.go` pins it; each use case's test pins what it records, with `cpatomic.FakeOutbox`.

### Asking another module to change something: a call

**A module that needs another to change its own state calls it: an RPC on the receiver's `InternalService`, in the
receiver's words, made by the caller's own subscriber to the caller's own fact** (the owner, 2026-11-29). The use case
records what it decided as a fact in its own words, through its outbox, in the transaction that decided it: the shop
records `shop.v1.PaymentReceived`, not `flags.v1.GrantTime`. The caller's own subscriber hears that fact, calls the
receiver with the fact's idempotency key, and acks the fact only once the call answers. No module records another
module's message in its outbox for a relay to send. That was a call dressed as a fact: a payload of another module's
kept in the sender's tables, and a stream that is really a request. The gamemaster moved to calls on 2026-11-11 for the
same reason (see [The gamemaster's calls](#the-gamemasters-calls)), and the bonuses module pays through planet's
`InternalService/GrantCharges` (see [The bonuses](bonuses.md)).

- **The outbox and the pending fact are the caller's to-do list.** On an answer of OK, the subscriber keeps nothing of
  its own. A fact whose call failed is not acked: it stays pending and is handled again for its subscription's window,
  up to 24 hours for a call that moves money or opens a flag (see [How long a fact is tried](#how-long-a-fact-is-tried)).
  A crash between the decision and the call, or between the call and the ack, loses nothing.
- **Each call carries an idempotency key, one per change asked**, named in the fact. One per payment, not per order:
  each renewal of one order is its own change. The receiver keeps the outcome under that key, in the transaction of the
  change, and a call made again answers the same outcome, a refusal included, never a bare "done already". A call
  answered, then lost before the ack, is safe to make again.
- **A refusal for good is `FailedPrecondition` or `InvalidArgument`: the subscriber turns it into the caller's own
  state and the caller's own fact, then acks.** It maps the receiver's refusal to what that means in the caller's
  words. A use case changes the caller's state, and records the fact that tells it in the caller's outbox, in one
  transaction: the shop keeps the payment refused, and its own fact of that is heard by its own refund subscriber. Only
  then does the subscriber ack. If the process crashes between the commit and the ack, the fact comes again, the call
  answers the same refusal, and the use case finds the payment refused already and records nothing more. Any other
  error is no answer: no ack, tried again.
- **The answer says what happened in the receiver, never what the caller should do.** The caller decides what it means
  for it: a grant refused is the shop's to refund. The receiver still tells its own facts, through its own outbox, for
  whoever listens, and shapes none of them for one caller.
- **The receiver takes the calls in any order**, as [every listener](#every-listener-takes-a-fact-twice-late-or-out-of-order)
  takes its facts: two facts of the caller are two streams, and a fact tried again comes after those read since. A
  take-back before its grant leaves the grant granting nothing.
- **The dependency runs one way, as for a read**: the caller speaks the receiver's language, and the receiver never names
  the caller (see [No two modules are linked both ways](#telling-other-modules-what-happened)).
- **A module that keeps nothing calls from its subscriber of the other module's fact.** It decides nothing a
  transaction holds, so it has no fact of its own to record: the fact it heard is its to-do list, acked once the call
  answers. The announcements module hears planet's, missions' and the gamemaster's facts and calls
  `chat.v1.InternalService/PostAnnouncement` with the line's id, the fact's own (see [The announcements](announcements.md)).
- **An exception needs its reason written in this section.** There is none yet.

**The commands on Redis came before this rule.** Each stays until its sender or its receiver is next changed, and moves
to a call then. They go through the sender's outbox, on one stream per type (`commands:<receiver>.v1.<Command>`) with
one group (`handler`, `cpredis.Handle[T]`), relayed with `cpoutbox.NewRelay(name, db, streams.Commands(), logger)`.
Delivery is the events' own: at least once, a failure tried again, a poison command buried in `events:dead`. Each names
itself, and its receiver keeps what it applied. None answers its sender, so a sender that needs the outcome waits for a
fact the receiver tells (the flags module's `TimeRefused`, which the shop refunds). `redis_test.go` pins a command sent
before its handler listened, a command that is no event, and one handler.

The commands left from before the rule:

| command | sent by | when | handled by |
|---|---|---|---|
| `planet.v1.GrantCharges{grant_id, account_id, kind, amount}` | nobody since missions pays XP (see [Missions pay XP](missions.md#missions-pay-xp)); `missions` sent it, through its outbox, for a mission's reward | — | `planet` (`apply_grant_handler`), which grants what fits the account's stack, once per `grant_id` |
| `scoring.v1.GrantPoints{grant_id, country, points, granted_at}` | `missions`, through its outbox | a flag finished its flag mission: its points | `scoring` (`grant_points_handler`), which counts them in every book open at `granted_at`, once per `grant_id` |
| `planet.v1.RefuseCaller{scope \| account_id, until, decided_at}`, `AdmitCaller{scope \| account_id, decided_at}` | `antibot`, through its outbox, from `bans.Banner` (a flag, a ban, an unban) and `bans.Book.Restate` (each rule set taken, the first at boot) | a ban changed: refuse the caller until a time, or admit it from now | `planet` (`refuse_caller_handler`, `admit_caller_handler`), which keeps the latest decision on each caller by `decided_at` in `planet.refused_callers` and refuses clicks, bombs and shields from it |
| `support.v1.DecideReport{report_id, outcome, comment}` | `chat`, through its outbox, from `judge_report_usecase` | the judge acted on a report or dismissed it; a report it leaves open sends none | `support` (`decide_report_handler`), which keeps the decision once per report with `decide_report_usecase`, and leaves one decided already |
| `bonuses.v1.PayLevelUp{grant_id, account_id, level, unlocked}` | `progression`, through its outbox, from `levels.Book` | a raise by play that wrote a level of 2 or more: one per raise, however many levels it jumps; never for a reconciliation | the bonuses module (`pay_level_up_handler`), which fills the stack of every kind the account may be drawn (`unlocked` with the open ones) through planet's `FillCharges`, once per `grant_id` kept for good |
| `bonuses.v1.KeepUnlocks{account_id, kinds, decided_at}` | `progression`, through its outbox, from `levels.Book` | a raise that wrote a level, with every kind it unlocks; each account of a `ReconcileLevels` page, at the level its stats reach (none for a guest) | the bonuses module (`keep_unlocks_handler`), which keeps the latest list per account by `decided_at` in `bonuses.unlocks`, and draws from it while its set's gates are on |
| `flags.v1.GrantTime{grant_id, target, period, paid_at, account_id, ordered_at}`, `TakeBackTime{grant_id, decided_at}` | `shop`, through its outbox, from `pay_usecase` and `take_back_usecase` | Stripe told a payment (a week, or a month's or a year's invoice), or a refund in full or a dispute lost | the flags module (`grant_time_handler`, `take_back_time_handler`): an approved submission's flag opens for the period, its holder's flag ends a period later, a flag whose time ended opens again held by its payer (a claim), once per `grant_id`; a taking back ends it that much sooner (see [The flags module](flags.md#paid-time)) |

### The gamemaster's calls

**The gamemaster asks scoring, planet, the antibot, the boxes, the bonuses module and the quizzes to change something over their `InternalService`, and
each call answers at once** (the user, 2026-11-11). Until then they were commands on Redis Streams, answered by events through the
receiver's outbox (`scoring.v1.RoundScored`, `BookClosed`, `RoundMissed`, `BookMissed`, `planet.v1.ArenaOpened`,
`ArenaClosed`). The gamemaster's reconciler already sent each close again until answered, so the broker added no
durability: it only added places where an answer was lost (the relay, the stream, the subscriber that buries an event
after 8 tries), and a buried answer stalled the game. See [The gamemaster as a reconciler](gamemaster-reconciler.md).

| call | when | answers |
|---|---|---|
| `scoring.v1.InternalService/OpenBook`, `OpenRound`, `CloseRound`, `CloseBook` | a season's start and end (a book), each day's and each battle's start and end (a round), in that order at one instant, from `play_scoring_usecase` | open; a round `scored_at` or `missed_at`, a book `closed_at` or `missed_at`; `FailedPrecondition` for an open of a book not open, or of a round or book answered missed |
| `planet.v1.InternalService/OpenArena`, `CloseArena` | an arena battle runs and scoring answered the round before it, or it ended and scoring answered its round, from `play_arenas_usecase` | open or closed; `FailedPrecondition` for an open past the battle's end, of an arena closed, or beside another |
| `planet.v1.InternalService/MoveArenaEnd` | an arena open whose end planet keeps is not its battle's end, the sooner of its entry's and its season's, from `play_arenas_usecase` | moved, or the same end already; `FailedPrecondition` for a later end, or an arena never opened or closed |
| `planet.v1.InternalService/ResetMap` | a season after season 0 runs and scoring answered the book before it, from `play_resets_usecase` | wiped, now or before |
| `planet.v1.InternalService/PlayRuleSet`, `antibot.v1.InternalService/PlayRuleSet`, `boxes.v1.InternalService/PlayRuleSet`, `bonuses.v1.InternalService/PlayRuleSet`, `quizzes.v1.InternalService/PlayRuleSet` | the schedule's turn changed, or the boot, from `play_schedule_usecase`: the antibot, then planet, then the boxes, the bonuses module and the quizzes, which wait with planet for a battle's map | played, or a newer decision kept; `FailedPrecondition` for a set the module keeps none of, or cannot play |

- **Each call is idempotent on its receiver**: a book, a round and an arena by its id, a reset by its id, a rule set by
  its `decided_at` (the latest decision wins). A call made again answers what was done.
- **A refusal for good is `FailedPrecondition` or `InvalidArgument`**; any other error is no answer, and the gamemaster
  calls again a minute later. No call goes before the ones ahead of it are answered.
- **A call cut by its timeout may still run on its receiver**: scoring keeps a round or book it answered missed, under a
  lock per id, so a late open never lands after it; planet runs a swap of the map (`OpenArena`, `CloseArena`,
  `ResetMap`) on a context detached from the request, so it never stops halfway.
- The other changes one module asks of another are still commands over Redis, from before the rule that every such
  change is a call (see [Asking another module to change something: a call](#asking-another-module-to-change-something-a-call)):
  `scoring.v1.GrantPoints` from missions, `RefuseCaller` and `AdmitCaller` from the antibot, `support.v1.DecideReport`
  from the chat, `bonuses.v1.KeepUnlocks` and `PayLevelUp` from progression, `flags.v1.GrantTime` and `TakeBackTime`
  from the shop.

**In process still, on purpose**: the live fanouts to open browser streams (the tile map, the chat feed, the roster and the titles, the season boards and the race) are not module-to-module; they are lossy by design, and a client reads again when its stream reopens.

The events today:

| event | published by | when | heard by |
|---|---|---|---|
| `planet.v1.TilesTaken{account_id, country, taken_at, position, tiles[]{tile_id, index, previous, ground, point}}` | `planet`, `ledger/usecases/relay_ledger_usecase` | the takes of each ledger event flushed with an account, in ledger order: a click's one, a spread's few, an enclose's every tile inside, one event for them all, in parts of 4,096 tiles at most (`PartTiles`) at the event's `position`; each tile's `index` is its place in the event, from 0, across the parts; `previous` is the flag that held it, `ground` the country it is on (`clicks.Borders`), `point` where it is on the globe (`clicks.Geography`). Until 2026-11-07 it was `TileTaken`, one event per tile | `progression`, for the stats; `scoring`, for the books' boards and each round's takes and players; `missions`, for each account's day and each flag's; `alerts`, for the attacks, where their pings' links open the globe, and the role of a linked account's flag |
| `planet.v1.BombLanded{country, tile_id, ground, cleared, landed_at, account_id, position, landmass_id, grounds, fish}` | `planet`, `ledger/usecases/relay_ledger_usecase` | each bomb the ledger flushed, on land or in the sea; a refused drop is not in the ledger | `announcements`, which has the chat announce it; `progression`, for the stats; `missions`, for each account's day |
| `planet.v1.Fortified{country, province_id, landmass_id, tiles, ground, fortified_at, account_id, position, board}` | `planet`, `ledger/usecases/relay_ledger_usecase` | each province a take fortified, with the landmass it is inside (see [Fortify](fortify.md)); a fortify made before 2026-11-18 names its `landmass_id` and no province; `account_id` is the account that took the last tile, empty for a click with no account | `announcements`, which has the chat announce the ones of 50 tiles or more; `progression`, for the stats; `missions`, for each account's day |
| `planet.v1.FlagKnockedOut{country, by, tile_id, account_id, cleared, knocked_out_at, position}` | `planet`, `ledger/usecases/relay_ledger_usecase` | each flag an arena knocked out: `by`'s take of its capital (`tile_id`) cleared its `cleared` other tiles (see [Arena battles](capitals.md#the-knock-out-capitalsknockout)) | `announcements` (`chat-announcements-knock-outs`), which has the chat announce every one |
| `planet.v1.ArenaFinished{arena_id, finished_at}` | `planet`, `finish_arena_usecase`, through its outbox | the arena that plays finished under its rules before its end (`arena.endsWhen`), once per arena; no winner, no reason | nobody yet: the gamemaster from PR 3 of [An arena that finishes before its end](arenas.md#the-prs-in-order), which ends the battle |
| `planet.v1.ShieldPlaced{account_id, tile_id, country, shields, placed_at, position}` | `planet`, `ledger/usecases/relay_ledger_usecase` | each shield a player placed that the ledger flushed, with the tile's shields after it | `missions` (`missions-shields`), for each account's day |
| `planet.v1.ShieldsStruck{account_id, country, struck_at, position, tiles[]{tile_id, index, owner}}` | `planet`, `ledger/usecases/relay_ledger_usecase` | the shields each ledger event broke, a click's, a spread's, an enclose's or a bomb's, that the ledger flushed: each tile kept its flag and lost one shield; in parts as `TilesTaken`, `index` each one's place in its event. Until 2026-11-07 it was `ShieldStruck`, one event per tile | `missions` (`missions-flag-strikes`), which counts the shields the flag broke, for the flags' missions |
| `boxes.v1.BoxClaimed{account_id, claimed_at, token, welcome}` | `boxes`, `claim_box_usecase`, through its outbox | each box caught by a caller with an account, as it is caught; a refused claim, or a caller with no account, publishes nothing. Until 2026-11-11 `planet.v1.BonusClaimed`, then until 2026-11-15 `bonuses.v1.BonusClaimed`, with the first two fields, told once planet kept the charge | the bonuses module (`bonuses-boxes`), which draws what the box holds and pays it; `progression`, for the stats; `missions`, for each account's day |
| `quizzes.v1.QuizAnswered{account_id, correct, answered_at, token, welcome}` | `quizzes`, `answer_quiz_usecase`, through its outbox | each quiz answered, right or wrong, by a caller with an account. Until 2026-11-11 `planet.v1.QuizAnswered`, then until 2026-11-13 `bonuses.v1.QuizAnswered`, with the first three fields | the bonuses module (`bonuses-right-answers`), which pays a right one; `progression`, which counts the right ones; `missions`, for each account's day |
| `planet.v1.ClickTried{scope, account_id, linked, tile_id, country, tried_at, outcome, owner, position, tempo, dry}` | `planet`, `try_click`, through `facts.Relay` | every click tried, refused and throttled ones included, with what came of it and the flag the tile wore before; `dry`, the bank it left empty | `antibot`, which times every try and judges the ones the throttle let through; the boxes (`bonuses-clicks`, the name kept) and the quizzes (`quizzes-clicks`), for whom a take, a strike or an unchanged tile is a sign of play, and a dry one a newcomer's early quiz |
| `planet.v1.AllegiancePledged{account_id, country, previous, pledged_at}` | `planet`, `allegiances.Book` through `allegiance_facts` and `facts.Relay` | a pledge that set or changed the account's flag, once written; `previous` is empty for a first flag. The same flag again, a refusal and a release tell nothing | `chat` (`chat-rooms`), which ends the account's streams of the room it left; `alerts` (`alerts-allegiances`), which moves a linked account's Discord role to the new flag's |
| `planet.v1.RallyCalled{rally_id, account_id, country, tile_id, ground, landmass_id, called_at}` | `planet`, `call_rally_usecase` through `rally_facts` and `facts.Relay` | each rally called, once kept; `ground` and `landmass_id` its tile's | `announcements` (`chat-announcements-rallies`), which has the chat tell the flag's room (see [The rally](rally.md#the-line-in-the-flags-room)) |
| `planet.v1.MapRead{scope, maps, off_map, read_at}` | `planet`, `get_map_usecase`, through `facts.Relay` | each map batch read, as a share of the map, and whether a bound lies off it | `antibot`, for the `scraper` |
| `planet.v1.StreamOpened{scope, opened_at}` | `planet`, `listen_for_events_usecase`, through `facts.Relay` | each live stream opened, even one that fails | `antibot`, for the `scraper` |
| `boxes.v1.BoxCaught{scope, after, caught_at}`, `BoxLapsed{scope, lapsed_at}`, `ForeignBoxClaimed{scope, claimed_at}` | `boxes`, the registry's report, through `box_facts` and its own `facts.Relay`; `planet.v1`'s until 2026-11-11, `bonuses.v1`'s until 2026-11-15 | a box claimed by the scope it was offered to, a box nobody claimed, and a claim of a box offered to another scope | `antibot`, for the `catcher` |
| `auth.v1.AccountDeleted{account_id}` | `auth`, through its outbox, from `purge_deletions_usecase`, `delete_account_usecase` and `prune_guests_usecase` | with the account row's deletion: an account its player asked to delete, once the grace period is over; a guest its player deleted; a pruned guest | `player`, which forgets the profile and the guest code and tells `PlayerForgotten` (`player-profiles-accounts`), the departure (`player-departures-accounts`) and the visit (`player-presence-accounts`); `auth` itself (`auth-arrivals-accounts`), which anonymizes the account's arrival. Every other module hears `PlayerForgotten` instead since 2026-11-04 |
| `auth.v1.AccountDeletionRequested{account_id, requested_at}` | `auth`, through its outbox, from `delete_account_usecase` | with the mark on a signed-in account its player asked to delete; nothing is deleted yet | `player`, which hides the account from the other players (its departure), tells `PlayerLeaving` and takes it off the roster |
| `auth.v1.AccountRestored{account_id, restored_at}` | `auth`, through its outbox, from `signin.Admitter` | with a sign-in that lands on an account asked deleted, within the grace period, before its `SignedIn` | `player`, which shows the account again and tells `PlayerReturned` |
| `auth.v1.SignedIn{previous_account_id, account_id}` | `auth`, through its outbox, from `signin.Admitter`, for `complete_sign_in_usecase` and `complete_email_sign_in_usecase` | with a sign-in or a link; `previous_account_id` is empty for a browser that had no live session | `player`, which moves the browser's visit to the account, gives the account a username when it has none, and tells `PlayerSignedIn` |
| `auth.v1.DiscordJoinGranted{grant_id, account_id, discord_user_id, granted_at}` | `auth`, through its outbox, from `signin.Admitter`, for `complete_sign_in_usecase` | with a Discord sign-in or link that may join the game's Discord server (`auth.discord.joinServer` on), whatever its outcome; auth keeps the grant ten minutes, and the token is never in the event | `alerts` (`alerts-joins`), which asks auth for the grant (`GetDiscordGrant`) and joins the user to the server |
| `auth.v1.SignedOut{account_id}` | `auth`, `sign_out_usecase` and `sign_out_everywhere_usecase` | after the session, or every session, is deleted; a cookie with no session publishes nothing | `player`, which takes the account off the roster |
| `chat.v1.MessageSent{message_id, account_id, sent_at}` | `chat`, `send_message_usecase/publishing_send_message` | after each message is kept; a refused or failed post publishes nothing | `progression`, for the stats |
| `chat.v1.AccountMuted{account_id, muted_at, duration, mute_id, kind}` | `chat`, `mute_usecase/publishing_mute` for an operator's, and through its outbox from `judge_report_usecase` for the judge's | after each mute is kept; a refused or failed mute publishes nothing. Never the network it holds | `chat`, which announces it |
| `support.v1.PlayerReported{report_id, reporter_account_id, reported_account_id, reason, text, message_id, reported_at}` | `support`, through its outbox, from `report_player_usecase` | with each report kept; a refused one tells nothing | `chat` (`chat-judge-reports`), whose judge reads it with its conversation and acts by the moderation policy |
| `missions.v1.MissionsPaid{account_id, paid_in_all}` | `missions`, through its outbox, from `payroll` | with each payment of one or more missions: how many the account was paid in all | `progression`, for the stats; `missions`, which sends the account's open streams its day |
| `missions.v1.MissionsDone{account_id, done_in_all, by_kind[]{kind, done, goals}}` | `missions`, through its outbox, from `record_fact_usecase`, and once per account from `retell_missions_done_usecase` | with each fact that finishes one or more missions, a guest's too, paid or not: how many missions the account has done in all and, by `MissionKind`, how many and their goals summed, all totals. It names no reward: what a mission done is worth is the listener's call | `progression` (`progression-stats-missions-done`), which keeps each kind's highest totals for the level's XP; the Missions title track still counts `MissionsPaid` |
| `coins.v1.OfferBought{purchase_id, account_id, offer, bought_at}` | `coins`, through its outbox, from `buy_usecase` | with each purchase's debit | the coins themselves (`coins-offers-bought`), which hand the item to its keeper under the purchase's id (planet's `GrantCharges` for charges, progression's `InternalService/GrantFreezes` for streak freezes) and pay back what it did not keep |
| `flagmissions.v1.FlagMissionDone{flag, mission, done_at}` | `flagmissions`, through its outbox, from `record_flag_take_usecase` and `record_strike_usecase` (`missions.v1.FlagMissionDone`, the missions module's, until 2026-12-02) | with the points of a flag's mission, once it is done: `mission` is the `FlagMission` `GetFlagMission` shows, done; `done_at` the time of the take or the shield broken that finished it | `announcements` (`chat-announcements-flag-missions`, which read the old stream first), which has the chat announce it in the world and in the flag's room |
| `player.v1.PlayerCreated{account_id}` | `player`, through its outbox, from `name_account_usecase` and `set_name_usecase` | with the profile it makes: once per account | the bonuses module (`planet-charges-players`, planet's group until 2026-11-11), which grant the new player a refill through planet's `GrantCharges`; `progression`, which keeps a nameplate; `scoring` (`scoring-players`), which may rank it from then |
| `player.v1.PlayerSignedIn{account_id}` | `player`, through its outbox, from `tell_sign_in_usecase` | every `auth.v1.SignedIn` heard: each sign-in and link, the first or not, whatever account the browser was on | `missions` (`missions-signed-in`), which pays the day's missions the account finished as a guest |
| `player.v1.NameLeft{account_id, name, left_at}` | `player`, through its outbox, from `set_name_usecase` | when a player's own choice replaces a name (not the first, not the same name in another case, never an operator's rename) | `player` alone (`player-past-names`), which keeps it among the past names its card shows ([The names a player left](player.md#the-names-a-player-left)) |
| `player.v1.PlayerNamed{account_id}` | `player`, through its outbox, from `name_account_usecase`, `set_name_usecase` and `rename_player_usecase` | with each username kept: drawn at the first sign-in, chosen by the player, given by the operator | `alerts` (`alerts-names`), which asks player the name now and gives it to the linked Discord member as its nickname; `clips` (`clips-verdicts-named`, only with a judge's key), which asks player the name now and has it judged unless it was already |
| `player.v1.PlayerLeaving{account_id, decided_at}`, `PlayerReturned{account_id, decided_at}` | `player`, through its outbox, from `decide_departure_usecase` | with each decision on a departure, applied or not: `AccountDeletionRequested` and `AccountRestored` heard | `progression`, which keeps the latest and hides or shows the account's badges and progress; `scoring` (`scoring-departures-leaving`, `scoring-departures-returns`), which keeps the latest and ranks the account or not; `alerts` (`alerts-names-leaving`, `alerts-names-returns`), which asks player the name now and takes the Discord nickname off or gives it back |
| `player.v1.PlayerForgotten{account_id}` | `player`, through its outbox, from `forget_account_usecase` | with the deletion of the profile and the guest code, for every `AccountDeleted` heard, an account player kept nothing about too | `progression`, which forgets the stats, the titles, the title worn, the fights, the nameplate and the departure; `planet` (`planet-ledger-forgotten`), which takes the account off every take postgres keeps; `chat`, which forgets the seen mark (`chat-seen-forgotten`) and the account's moderation history (`chat-moderation-forgotten`); `scoring`, which forgets the account's tallies (`seasons-standings-forgotten`), its takes in the rounds (`seasons-rounds-forgotten`), the player (`scoring-players-forgotten`) and the departure (`scoring-departures-forgotten`); `support`, which takes the account off the notes it sent (`support-notes-forgotten`) and deletes the reports that name it (`support-reports-forgotten`); `missions` (`missions-forgotten`), which forgets the account's briefs, sheets, progress and payments; `alerts` (`alerts-forgotten`), which takes the Discord nickname off and forgets the link; `clips`, which forgets the account's appearances (`clips-appearances-forgotten`), opt-out (`clips-optouts-forgotten`) and name verdict (`clips-verdicts-forgotten`) and its name in the casts (`clips-casts-forgotten`); `vandalsquad` (`vandalsquad-graffiti-forgotten`), which takes the account off the graffiti it painted; `quizzes` (`bonuses-answers-forgotten`, the offers' name kept), which blanks the account on the quiz answers it gave; the bonuses module (`bonuses-unlocks-forgotten`), which forgets the kinds the account unlocked; `promo`, which forgets the account's opt-out, key and departure, its sequences, the mails it was sent and its bounced address (`promo-optouts-forgotten`, `promo-keys-forgotten`, `promo-departures-forgotten`, `promo-sequences-forgotten`, `promo-mailings-forgotten`, `promo-bounces-forgotten`); `player` itself (`player-past-names-forgotten`), which forgets the names the account's player left |
| `progression.v1.StatsChanged{account_id}` | `progression`, `record_stats_usecase` | after each take, message, bomb, fortify, box, right answer, missions paid or missions done is counted on the account's stats; a failed write publishes nothing | `progression`, which grants the titles the stats now earn (`player-titles`) and raises the level they reach (`progression-levels`). Until 2026-11-04 it was `player.v1.StatsChanged` |
| `gamemaster.v1.DayStarted{season, day, round_id, book_id, starts_at, ends_at}` | `gamemaster`, through its outbox, from `tell_starts_usecase` | the day that runs, once as it starts (a boot tells it if it was never told), and again when a moved season end moves its end | `missions`, which keeps it: a fact counts in the day that runs at its time |
| `gamemaster.v1.SeasonStarted{season, book_id, starts_at, ends_at}`, `BattleStarted{season, number, entry_id, times, ends_season, round_id, starts_at, ends_at}` | `gamemaster`, through its outbox, from `tell_starts_usecase` | the season and the battle (the finale too) that run, once as each starts; a boot tells one that runs if it was never told, never one that ended | `alerts`, which pings the server |
| `gamemaster.v1.DayEnded{season, day, round_id, ended_at}`, `BattleEnded{season, number, entry_id, times, ends_season, round_id, ended_at}`, `SeasonEnded{season, book_id, ended_at, finale_round_id}` | `gamemaster`, through its outbox, once scoring scored it | a day, a battle or a season ended, in the game's words, with the ids to read its numbers by | `announcements`, which reads the numbers from scoring and has the chat announce the podium or the champion; `progression`, which records a season's finale fighters from scoring (`SeasonEnded`) |
| `flags.v1.FlagOpened{flag, name, opened_at}`, `FlagClosed{flag, closed_at}` | `flags`, through its outbox, from `open_flag_usecase` and `close_flag_usecase`, and every flag again at each boot from `restate_flags_usecase` | a flag opened since the game shipped, or closed at its end or removed (a flag removed after its end is told closed again): of one flag, the latest time holds | `planet` (`planet-flags-opened`, `planet-flags-closed`), which keeps it in its catalog; `flags` itself (`flags-streams-opened`, `flags-streams-closed`), which tells its open streams a fact decided since its boot |

Adding a context that callers talk to means a `proto/<name>/v1`, an `internal/<name>/` with a `module.go`, one line in the slice, and a `handle` for its public service in `deploy/vps/caddy/Caddyfile`. Connect derives the route from the proto package, so there is no prefix to allocate and no router to edit; but Caddy answers 404 for a path it does not list, and the client reads that 404 as a service the server does not offer. `TestCaddyRoutesEveryPublicService` fails for a public service Caddy does not route.

**`cmd/api`** is the server, and the only binary the image holds: `main.go` is the composition root, about 85 lines of config and a module list, and `cpbootstrap` is the rest. **`cmd/clips`** is the other binary, a job a workflow runs with `go run` — see [The clips job](clips-job.md).

It runs as **one container beside a postgres and a Redis**: the tile map lives in process, and postgres is where it is kept between boots — see [Durability](durability.md); Redis carries the events between modules and nothing else — see [Telling other modules what happened](#telling-other-modules-what-happened). There is no cache and no second API process.
