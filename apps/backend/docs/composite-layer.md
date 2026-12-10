# The composite layer

How the modules are put into one process, and how they talk to each other.

## Wiring

- **Each module wires itself, in its own `module.go`, from its own config alone.** There is no `Deps` struct and
  nothing comes down from `main`. A module gets `cpbootstrap.Props`, which holds registrars and nothing else (RPC
  mounts, HTTP handlers, runners, closers, the internal dialer, the session verifier). So a module never sees the
  router or another module's objects, and no object can be left half built.
- **`cmd/api/main.go` is the only composition root.** It loads the config, builds the admin gate and lists the
  modules. There is no `internal/app`: a package that only `main` calls, once, added a level and nothing else. One value
  crosses blocks there: the flags' `PaidReview` follows whether the shop sells.
- **Every module is always in the list, and a module with a switch reads its own.** Turning a module off is a config
  change, never an edit of the list. A module that is off is never built, so its routes are absent (404), not present
  and refusing.
- **`props.Server` is the only config a module reads that is not its own.** It is the transport every module answers
  over, so it belongs to the layer that owns the server.
- **A constructor builds, a `Load` method reads.** Nothing in `New` reads a file or parses a blob: the DI sequence
  calls `New`, then `Load`, one line each.
- **`props.AdminHTTP` handlers are outside the admin gate's middlewares**: what is served there checks its own callers
  (the connector's OAuth and MCP, Stripe's webhook, the mailroom). A pattern that two modules claim refuses the boot.
- **Shutdown goes in this order**: end every open stream (the drain interceptor), shut down the public server, then the
  console, admin and internal ones (a public call in flight may wait on an internal one), run the closers in reverse
  order, then cancel the runners and wait for them. The tile map, the ledger and the antibot's evidence flush from their
  runners, so the last flush comes after the server stopped taking writes. A module closes its Redis client and its
  pool only after its subscribers returned (`cpredis.CloseAfter` inside `cppg.CloseAfter`): a handler's store must
  outlive the handler.
- **A new public service needs a `handle` in `deploy/vps/caddy/Caddyfile`.** Connect derives the route from the proto
  package, but Caddy answers 404 for a path it does not list, and the client reads that 404 as a service the server does
  not offer. `TestCaddyRoutesEveryPublicService` catches it.
- **One container, beside one postgres and one Redis.** The tile map lives in the process ([Durability](durability.md)),
  so there is no second API process and no cache. Redis carries the facts between modules and nothing else.

## What two contexts need, without either handing it to the other

- **A thing two modules need is a config block that both declare, and each builds its own instance.** `main` builds no
  shared object.
- **Auth signs the click token, every other module only verifies it, and a verifier cannot mint.** Only `auth.Config`
  declares the Ed25519 seed (`auth.secret`, the one key in the config file). `cpbootstrap` builds one
  `cpsessionverifier` for the process (`props.Sessions`), which asks auth's internal listener for the public key once.
  Under the old shared HMAC secret, planet held an object that could mint tokens, and only discipline stopped it. A
  public key on the wire carries nothing worth stealing. See [Sessions](sessions.md).
- **Planet knows nothing about Turnstile.** The siteverify client is inside `auth`, so planet cannot reach it.

## Calling another module

- **A synchronous call goes over Connect, on a loopback internal listener, never in process.** The rule exists to stop
  one module loading another's config: in process, planet once built a signer off auth's secret. The caller holds an
  address and nothing else.
- **The caller dials once, in its `module.go`**, and hands the generated client to each adapter as a narrow port of the
  procedures it calls, never the dialer.
- **`Dial` is the one place that knows the transport is loopback HTTP.** A move to unix sockets changes the listener
  and the dialer, and no module.
- **A module that calls another refuses the boot when there is no internal listener.** The listener must be loopback,
  and Caddy cannot reach it (`TestAnInternalServiceIsNotOnThePublicRouter`). The error net and the drain wrap internal
  services too.
- **Alerts asks auth, not player, for a Discord grant, on purpose**: the grant holds a token, which auth never puts on
  Redis, and player would only carry it.
- Who calls whom is read from the code: see [The context map](context-map.md).

## Telling other modules what happened

**Over Redis Streams.** An emitter publishes a fact and never knows who listens, so it has no reason to load a
listener's config. Redis keeps what was published until every subscriber handled it, so a restart, a crash or a slow
subscriber loses nothing that reached Redis.

- **The payload is a proto message of the emitter's `events.proto`.** A subscriber imports `generated/proto`, never the
  emitter's root package, which would also hand it the emitter's `Config`.
- **One stream per type of fact, not per emitter.** A subscriber reads only the type it hears, and each stream is
  trimmed at the pace of its own subscribers. With one stream per emitter, planet's 40,000 takes a day would push its
  rare bombs out of the trim window.
- **One consumer group per subscriber.** Each gets its own copy, in its own runner. No subscriber code runs in the
  emitter's stack: a click waits on one `XADD`, never on a listener.
- **Delivery is at least once, in any order, sometimes late**, and every listener is written for it (next section).
  Today a handler's error is tried again in place after `redis.retryAfter`, doubling, while the facts behind it wait.
  After `redis.maxDeliveries` (8, about four minutes) the fact is buried in `events:dead`. A crash leaves what was read
  pending, and the next boot takes it back first (`XAUTOCLAIM` from `0-0`).
- **A publish that Redis does not take is lost, and counted** (`events_unpublished_total`). `Publish` never fails to
  its caller. A fact whose loss would leave two modules disagreeing for good goes through an outbox (below).
- **No two modules are linked both ways.** A module depends on another when it speaks the other's proto package: it
  calls it, hears its facts or sends it commands. `cmd/api/modules_test.go` refuses a cycle. The context where a thing
  happens publishes it in its own words, and the listener translates it at its own edge. A downstream module never calls
  its upstream to report a fact. A cycle of this kind (player heard chat's `MessageSent` while chat asked player who
  posts) is why progression left player.
- **Each module builds its own Redis connection**, all to the same Redis (`TestEveryModuleOfProductionTalksToTheSameRedis`).
  A module that cannot reach Redis refuses the boot.
- **A batch subscriber's failed batch is handled again one fact at a time.** So the order holds, and one poison fact
  never holds up the rest. A batch handler must be safe to run again on any slice of a batch.
- **A group starts from the start of the stream, and an existing group is kept.** So a module also reads what was
  published before it subscribed, and the order of the modules in `cmd/api` does not matter.
- **A group keeps its name when its module is renamed.** A new name is a new group, which reads the stream again from
  its start. That is why scoring's groups are still `seasons-*` and progression's are still `player-stats…`.
- **The start of a stream is what the trim left of it.** A subscriber that moves to another fact loses what its old
  group had not handled, unless the emitter tells it again.
- **A fact moved to another proto package keeps its groups through `cpredis.SubscribeMoved`.** The runner first handles
  what its group left on the old stream, then reads the new stream under the same name. Nothing told before the move is
  lost. `moved_test.go` pins it.
- **A group that nobody subscribes with any more stays, and holds its stream's trim back to `redis.maxLen`.** After a
  release that renames or removes a subscriber, run `XGROUP DESTROY events:<type> <old name>` by hand; for a stream
  nobody publishes to any more, `DEL` it. Past moves may still have left groups on `events:planet.v1.BonusClaimed`,
  `QuizAnswered`, `BoxCaught`, `BoxLapsed`, `ForeignBoxClaimed`, `TileTaken` and `ShieldStruck`, and `missions-days` on
  `events:gamemaster.v1.DayStarted` (check with `XINFO GROUPS`). The ones on `events:bonuses.v1.*` and
  `events:missions.v1.FlagMissionDone` go only once the `SubscribeMoved` calls that read them are removed.
- **Memory is bounded twice.** Every minute each subscription trims its stream (`XTRIM MINID ~`) to the oldest entry
  one of its groups has not handled. Each `XADD` also caps its stream at `redis.maxLen` (100k entries), for a stream
  whose subscriber stopped. **That cap drops entries that no group read** (Redis 7.4 has no `ACKED` trim). That is why a
  fact is one entry per act and not one per tile: with one `TileTaken` per tile, one enclose of a continent was more
  than 100k entries. Redis runs with 64 MB and `noeviction`: a full Redis refuses new facts, counted as unpublished,
  rather than drop unread ones.
- **The bus logs nothing.** A subscriber that wants a log line wraps its handler in a decorator.
- **At shutdown** a runner acks what it read, reads at most ten more batches without waiting, and stops. A handler runs
  on a context that the shutdown does not cancel.

### Every listener takes a fact twice, late or out of order

**This is the first rule of every subscriber, of every handler of a call made from a subscriber, and of every endpoint
another system posts to, such as Stripe's webhooks.** The domain accepts the disorder; the infrastructure does not fix
it. Many players act at once, so things do not happen in the order a story would tell them.

- **At least once.** Any fact may come again after it was applied, and the second time changes nothing.
- **In any order, even on one stream.** Two types of fact are two streams with no order between them. A fact tried
  again comes after the facts read since. A listener never reads "later on the stream" as "happened later".
- **Late.** A fact may come long after it happened, when the state it speaks of has moved on.
- **No barrier puts the facts back in order.** No sequence number to wait on, no fact held back until the one before it
  lands, no error answered only to make a retry wait. A retry spent waiting is a barrier, and its window runs out.
- **The listener decides by what the fact names and by what it already knows**, never by when the fact arrives: the
  identity of what happened, the time it was decided (the latest decision wins), and its own record of what it applied.
  A fact that comes before the one it follows is kept for what it is, so the later one finds it. A refund heard before
  its payment is kept (`flags.time_takebacks`), and the payment then grants nothing. A revert's forgotten takes heard
  before the takes leave a count below zero until the takes come.
- **The states the disorder makes are states of the model**, with names (refunded before paid), not errors.
- **Each listener's tests deliver its facts twice and in the other order.**

**Listeners that break this rule, from before it:**

- **The shop's Stripe refunds.** A refund told before its payment is taken for another sale's and marked handled; the
  payment, told after, grants its time anyway.
- **The listeners that need their stream in order.** Each keeps a mark past the last fact it counted and skips any fact
  below it, so a late fact is lost: progression's `player-stats`, `-bombs`, `-fortifies`, `-messages`, `-bonuses` and
  `-quizzes`; scoring's `seasons-standings` and `seasons-rounds`; missions' `missions-progress`, `-bombs`, `-shields`,
  `-fortifies`, `-boxes` and `-answers`; flag missions' `missions-flag-takes` and `-flag-strikes`; the antibot's
  `antibot-clicks`, `-map-reads`, `-streams` and `-boxes-*`. Until each one changes, its subscription keeps the retry in
  place, which is the only thing that keeps its stream in order.

### How long a fact is tried

**A fact is tried for as long as it is worth, up to 24 hours, set per subscription, and a fact that fails holds up no
other.** Eight deliveries over about four minutes bury a payment's grant during a five-minute outage.

- Each subscription names its window: minutes for a fact the next one repairs, up to 24 hours for one that moves money
  or opens a flag.
- A fact that fails stays pending, and the subscriber reads on. It takes the fact back once its wait passed
  (`XAUTOCLAIM` by idle time), the wait doubling, and buries it when the window runs out.
- A refusal for good is not a failure: the handler records what it means and acks.
- A buried fact is an incident. `events_dead_total` counts it, but no alert watches it yet: production's dead letters
  are read by hand ([deploy/vps/README.md](../../../deploy/vps/README.md)).

**Not built yet.** Every subscription still retries in place, `redis.maxDeliveries` times, and holds up the facts
behind it. The listeners that need their stream in order keep that until they are changed.

### Idempotent receivers

The bus does not dedupe: no event id, no inbox table. A fact that may come twice carries the identity of what
happened, and the receiver's own state remembers what it applied. The patterns in use:

- **A mark by ledger position and index.** Planet tells its map facts from the ledger relay, in ledger order, with each
  event's `position` and each tile's `index` in it. A receiver keeps a mark past the last take it counted and moves it in
  the transaction that counts (progression's stats, scoring's standings and rounds, missions, flag missions). The facts
  come from the relay and not from each click because two clicks of one account could reach Redis in the other order.
- **A sum kept by the fact's identity**, applied once in any order: progression's takes by country, by position and
  first index (kept 48 hours) and by forgotten position (for good).
- **The latest decision wins**: the fact names when it was decided, and the receiver keeps the latest (departures,
  planet's refusals, the bonuses' unlocks, planet's flag catalog).
- **An idempotency key kept with the change**: a `grant_id` in `charge_grants`, an announcement's id with `AppendOnce`,
  a report's id, a judgement per report, a start ping per round.
- **Only up**: a level, the missions paid in all, each kind's missions done.
- **Delete what is left**: every `PlayerForgotten` and `AccountDeleted` subscriber.
- **A time mark**: the last message, box or right answer counted, to the microsecond; the antibot's latest time per
  kind, since each facts log stamps each fact later than the one before.
- **A box's or an answer's grant is kept ten minutes, in planet's memory** (`bonuses.OfferGrantOf`). A catch or an
  answer told again inside those minutes is paid once; the window is the trade-off for keeping no row.

**What stays uncertain, on purpose**: two messages, boxes or answers of one account in the same microsecond, or a clock
that jumps back, count once.

### What may not be lost: the outbox

**A fact goes through an outbox when its loss would leave modules disagreeing for good, with nothing to tell it
again.** Examples: a deleted account whose personal data stays in other modules, a payment that never opens its flag, a
right answer never paid, a ban planet never applies, a level-up never paid. Each use case records such a fact in the
transaction that makes the change.

- **`cpoutbox`**: `Record` inserts into the module's `outbox` table in the transaction `ctx` carries, and refuses
  outside one. `outbox_event` is an enum, so a new fact in an outbox is a migration. The relay runs every second and
  once at shutdown: it locks the oldest rows (`FOR UPDATE SKIP LOCKED`, 100 at a time), sends them in order and deletes
  them in the same transaction, so Redis down keeps the rows. A row that does not decode is dropped and logged, so it
  never holds up the rows behind it.
- **The ledger is the outbox of planet's map facts** (`TilesTaken`, `BombLanded`, `Fortified`, `FlagKnockedOut`,
  `ShieldPlaced`, `ShieldsStruck`, `BoardSwitched`). `relay_ledger_usecase` reads what the ledger flushed past
  `planet.ledger_relayed`, sends it, then moves the row. A take that a hard kill loses before its flush is never told, so
  no stat counts what the ledger does not hold. A crash between the send and the move tells the batch again, which the
  marks make harmless. Moving the row back tells the events again, which a change of a fact's shape can use.
- **`planet.v1.TakesForgotten`** goes through `planet.ledger_forgotten_untold`, written by the flush that forgets an
  event.
- **Not in an outbox, because a loss is harmless or the next fact repairs it**: `SignedOut`, `MessageSent`, an
  operator's `AccountMuted`, `StatsChanged`, `AllegiancePledged`, `RallyCalled`, planet's facts about callers
  (`ClickTried` and the rest) and the boxes' box facts. Planet's and the boxes' facts go through their `facts.Relay`,
  which publishes what the `facts.Log` holds every 100 ms, in order: a crash loses the last 100 ms of them.
- **Not the gamemaster's calls, nor the bonuses' payments to planet**: each is an RPC answered at once, and the caller
  keeps the answer or tries again.

### Asking another module to change something: a call

**A module that needs another to change its own state calls it: an RPC on the receiver's `InternalService`, in the
receiver's words, made by the caller's own subscriber to the caller's own fact.** The use case records what it decided
as a fact in its own words, in its outbox, in the transaction that decided it. The caller's subscriber hears that fact,
calls the receiver with the fact's idempotency key, and acks only once the call answers. No module records another
module's message in its outbox: that is a call dressed as a fact, with another module's payload kept in the sender's
tables.

- **The outbox and the pending fact are the caller's to-do list.** A fact whose call failed is not acked: it stays
  pending and is tried again for its subscription's window. A crash between the decision and the call, or between the
  call and the ack, loses nothing.
- **Each call carries one idempotency key per change asked**, named in the fact: one per payment, not per order, since
  each renewal is its own change. The receiver keeps the outcome under that key, in the transaction of the change, and
  answers a repeated call with the same outcome, a refusal included, never a bare "done already".
- **A refusal for good is `FailedPrecondition` or `InvalidArgument`.** The subscriber maps it to the caller's own state
  and records the caller's own fact of it in one transaction, then acks: the shop keeps the payment refused, and its own
  refund subscriber hears that. Any other error is no answer: no ack, tried again.
- **The answer says what happened in the receiver, never what the caller should do.** The caller decides what it means.
  The receiver still tells its own facts, shaped for no one caller.
- **The receiver takes the calls in any order**, as every listener takes its facts.
- **The dependency runs one way**: the caller speaks the receiver's language, and the receiver never names the caller.
- **A module that keeps nothing calls from its subscriber to the other module's fact**, which is then its to-do list.
  The announcements module does this with `chat.v1.InternalService/PostAnnouncement`, under the fact's own id.
- **An exception needs its reason written here.** There is none yet.

**The commands on Redis came before this rule.** Each stays until its sender or receiver is next changed, and becomes a
call then. They go through the sender's outbox, on one stream per type (`commands:<receiver>.v1.<Command>`) with one
group (`handler`), with the facts' delivery. None answers its sender, so a sender that needs the outcome waits for a fact
of the receiver (the flags' `TimeRefused`, which the shop refunds). Left today:

- `scoring.v1.GrantPoints`, from the flag missions;
- `planet.v1.RefuseCaller` and `AdmitCaller`, from the antibot (restated for every running ban at each rule set it
  takes, so a deploy's new table gets them too);
- `support.v1.DecideReport`, from the chat's judge;
- `bonuses.v1.PayLevelUp` and `KeepUnlocks`, from progression;
- `flags.v1.GrantTime` and `TakeBackTime`, from the shop;
- `planet.v1.GrantCharges`: planet still handles it, but nothing sends it since missions pay in XP.

### The gamemaster's calls

**The gamemaster asks scoring, planet, the antibot, the boxes, the bonuses and the quizzes to change something with
calls on their `InternalService`, answered at once** (`OpenBook` to `CloseBook`, `OpenArena`, `CloseArena`,
`MoveArenaEnd`, `ResetMap`, `PlayRuleSet`). They were commands on Redis, answered by events. The gamemaster's reconciler
already sent each one again until answered, so the broker added no durability: it only added places where an answer was
lost, and a buried answer stalled the game. See [The gamemaster as a reconciler](gamemaster-reconciler.md).

- **Each call is idempotent on its receiver**: a book, a round, an arena or a reset by its id, a rule set by its
  `decided_at` (the latest decision wins). A call made again answers what was done.
- **A refusal for good is `FailedPrecondition` or `InvalidArgument`.** Any other error is no answer, and the gamemaster
  calls again a minute later. No call goes before the ones ahead of it are answered.
- **A call cut by its timeout may still run on its receiver.** Scoring keeps a round or book it answered missed, under a
  lock per id, so a late open never lands after it. Planet runs a swap of the map (`OpenArena`, `CloseArena`,
  `ResetMap`) on a context detached from the request, so a swap never stops halfway.

**In process still, on purpose**: the live fanouts to open browser streams (the tile map, the chat feed, the roster,
the titles, the season boards). They are not module to module, they are lossy by design, and a client reads again when
its stream opens again.
