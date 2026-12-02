# Testing

**Three levels, and nothing else.** An e2e smoke test (below) shows that the modules are wired. A use case's test,
over in-memory fakes, pins each rule. An adapter's test runs on the real thing, and a store's is the contract suite it
shares with its fake, so the fake stays true. So there is no test of a domain rule that a use case's test already
pins, of a handler or use case that passes an error on unchanged, of a fake outside its contract suite, or of a
migration's conversion of the rows: a migration runs once in production and never changes after, and every store
test runs all the migrations on an empty schema. November 2026 deleted about 350 tests that broke this rule. **One
migration keeps a test, on purpose**: `boards_and_eras_test.go` (planet's `20261117133227_boards_and_eras`) moved each
past arena's events to its map, the last read of the arenas' windows, so a wrong window would misfile history for good.
It runs the migrations to the version before it (`cppg.Postgres.MigrateTo`, behind the tag), seeds the rows, runs it,
and runs its way back (see [Boards and eras](boards-and-eras.md)).

**A test that memory is freed or bounded stays**: a watchdog's sweep, a ring's or a tally's cap, the boxes registry
forgetting a caller, `cpratelimit`'s sweep. Nothing else shows a leak before the box runs out of memory. Such a test
reads `Save()` where that shows the memory, and private state only where nothing exported does.

Tests use `testify`. **A postgres store's own tests need Docker**, and so do `s3_attachment_bucket`'s and `cps3`'s, which start an S3 server, the Versity gateway (see [Support](support.md)), `cpoutbox`'s, and `cpredis`'s; nothing else does. Everything above a store is tested against a fake of its port (`inmemory_tile_storage.MemoryPersistence`), so it runs without Docker.

**The container helpers are packages of their own**, both behind the `testing` tag: `cppg/cppgtest` starts a `postgres:16-alpine`, `cpredis/cpredistest` a `redis:7.4-alpine` (its `Config()` is the `redis` block to boot with, retrying every 50ms), and `cps3/cps3test` the gateway with one bucket (`StartServer(t, bucket)`). They are not in `cppg`, `cpredis` and `cps3` because many packages import those, and a test binary that links testcontainers runs its `init`, which lists every process on the machine: 8 seconds of `init` in `antibot/internal/sequencer`, whose tests run in 1 ms. Until November 2026 the helpers were in `cppg`, `cpredis` and `cps3`, and 393 of the 875 test binaries linked testcontainers, though only 129 start a container. `Purge`, `Stats` and `cpredis.RecordedEvents` need no container, so they stay in `cppg` and `cpredis`. A test package that imports testcontainers or the two helper packages without starting a container pays that `init` again. To count the binaries that link it: `go list -tags testing -test -f '{{.ImportPath}} {{join .Deps " "}}' ./... | grep '\.test ' | grep -c testcontainers-go/internal/core`.

**A test container is ready when it answers, not when its port opens.** The port can open before the server behind it
answers: in November 2026 the gateway was called ready when port 7070 listened, and 2 backend runs in about 15 failed
because the first upload through it got `EOF`. So `cps3test.StartServer` waits until the gateway's `GET /health`
answers 200 through the mapped port, as the tests reach it. A new container waits on a real answer too (an HTTP call, a
log line the server writes once it serves), never on the port alone.

**One postgres per run of `go test`, one database per package, never a container per test.** A container costs
seconds to start; a new database or a `Purge` costs far less. Every package's process of one run finds the same
container (testcontainers' reuse, named after the run's session, `testcontainers.SessionID()`) and works in a database
of its own (`test_<random>`), so no package reads another's rows, as with a container each. Testcontainers' reaper
removes it once no process of the run holds it for `TESTCONTAINERS_RYUK_RECONNECTION_TIMEOUT` (`make test` sets 1m,
the default is 10s); a process that finds it as it goes tries three times. Until December 2026 each of the 204
packages started its own: 20 minutes locally, 13 in CI, where a start under load failed one run in a few (`port "5432"
not found`). The server runs with `fsync`, `synchronous_commit` and `full_page_writes` off, since no test crashes it,
and `max_connections=1000`, since the pools have no cap and twelve packages run at once.

- A package with one suite starts its server in `SetupSuite` with `cppgtest.StartServer(s.T())`, which makes the suite's database on the run's server. The suite's or the package's database is left to the container, which the reaper removes. The suite opens and migrates its schema with `OpenSchema(t, schema, migrations.FS)` and empties it in `SetupTest` with `Purge`. **A planet suite then seeds `earth-1` and the world's era again** (`eras.Reseed`): `Purge` empties `boards` too, and every tile, lock, mine, virus and event names a board.

**A second board for the tests: the fixture** (`cpboards.Fixture`, `fixture-1`): a coarse earth cut from `earth-1` at
`cols` 31, 2,998 tiles about 9.7 times as far apart, its own positions hash (`cb8330a8`). It is embedded under the
`testing` tag alone, from `internal/shared/cpboards/testdata/fixture-1` (`cpboards.Files()` adds it to `generated/map`'s
boards), so a test binary carries it and production does not. The page's `npm run map:fixture` writes it, and the
page's and the backoffice's test data, from `earth-1`; never edit it by hand. Since a test binary carries it, its planet
needs its row: `planet.Migrate` keeps it for the e2e stack, and a suite that needs it calls `eras.KeepFixture`
(`eras.Fixture`, `eras.CarryingFixture`). `embedded_board.Shipped` is a board's ground, loaded once per binary, for a
test of the real map. A test of anything sized from the board runs on `earth-1` (every value unchanged) and on the
fixture (scaled): see [Sized from the board](board-scale.md).
- A package of plain test functions, or with more than one test that needs the server, starts it in `TestMain`: `var server cppgtest.Server` and `func TestMain(m *testing.M) { server.Run(m) }`.
- A test that needs the rows the migrations seed (the rule sets' `default`, season 0), or that used to start a container of its own, opens its schema in a new database: `server.OpenNewSchema(t, "planet", migrations.FS)`. Nothing that another test wrote is in that database. A `Purge` would delete the seeded rows too. **The database is a copy of a template**: the first process of a run that asks for a schema migrates it into `template_<schema>_<hash of the migrations>`, under an advisory lock the others wait on, and every new database of that schema is a `CREATE DATABASE … TEMPLATE` of it, about 20 ms against a second or more for planet's 85 migrations. The template is built under another name and renamed once migrated, so a process that dies half way leaves none that a later one would copy. `server.CreateDatabase(t)` is an empty database, for a test that migrates by hand (`MigrateTo`) or boots a module on it.
- `cpredis`'s tests share one Redis the same way and empty it with `server.Flush(t)` at the start of each test, since every stream is named after its event's type.
- An internal test (`package x`, not `x_test`) cannot see the external tests' `server`, and `cpredis`'s cannot even import `cpredistest`, which imports `cpredis`. So every test of a package that needs the server is external, and an `export_test.go` hands it the unexported thing it reads: the SQL that planet's plan tests `EXPLAIN` (`changes_query.Changes`, …), and the group that `cpredis`'s trim test reads, acks and trims.

`go test` runs each package as its own process, up to `-p` (GOMAXPROCS) at once. Redis and the S3 gateway still start
a container per package: five packages and four.

**`make test` builds with `-vet=off`.** `go test` runs a part of vet on each package before its tests; CI's
`go vet -tags testing ./...` and golangci-lint's `govet` (pre-push and CI) run all of it.

**CI runs the tests on six runners** (`check backend`'s `test` jobs), each `make test SHARD=i/6`: every sixth package of
`go list -tags testing ./...`, so the six cover every package once. `make test` alone runs them all. On one runner,
linking the 1,260 test binaries took more time than their tests: about 0.5 s of CPU each, on 4 cores. Each job keeps
its Go build cache (the compiled packages, never a test's result: `GOFLAGS=-count=1`), saved from main and restored by
every pull request, since setup-go's own cache is keyed on `go.sum` alone and was never saved again. In December 2026
CI's `make test` went from about 780 s to 50–90 s a runner; the one with `e2e` (about 65 s alone) is the slowest. The
`lint` job is then the longest of the workflow.

**`e2e/` holds smoke tests, and nothing else.** They check that the main happy paths work and that the modules are wired together: the boot, the four listeners, the calls over the internal listener and the events over Redis. A rule, an edge case, a refusal or an error code is pinned lower down: a use case with fakes, a store's contract suite, a query's postgres suite or a handler test. Each lower test runs in milliseconds and names the rule it breaks; an e2e test costs a stack and says only that something, somewhere, went wrong. In October 2026 the package had grown to 107 tests that took six minutes of every `make test`; each was mapped to the lower tests that pin what it checked, the missing ones were written, and seven were kept. Each module or path between modules added since has one more.

`smoke_test.go` is one suite: `SetupSuite` boots every module but clips, alerts and publishing once with `cpbootstrap.RunOn`, on one test postgres (`cppgtest.StartServer`, then `ConfigFor(schema)`) and one test Redis (`cpredistest.StartServer`, whose `Config()` goes in every module's `redis` block), with auth's fake providers and a fake bucket (`stack_test.go`). Every test plays on that stack with its own accounts, tiles and flags, so none reads what another wrote. Before planet boots, the stack migrates its schema (`planet.Migrate`) and writes its own `clicks` into the rule set `default` (see [Rules](rules.md)), since every test clicks from one address. For the same reason, before the antibot boots, the stack migrates its schema (`antibot.Migrate`) and turns every watchdog off in its `default` set: a test's burst of clicks would get its player banned, sooner or later depending on the machine. Bans by hand still apply. `RunOn` serves on listeners the test already holds, bound to `127.0.0.1:0`: a port picked free and closed again can be taken by another process before the server binds it. Under `RunOn`, `cpbootstrap` binds nothing, and an address with no held listener fails the boot. **A helper that a test polls opens no pool**: the stack opens the pools it reads once, at boot (`gameStack.missions` for `today`, `gameStack.auth` for `becomeOperator`). Until November 2026, `today` opened a pool on each call, and `myTally` calls it in polls every 20 ms. Each pool kept its connection until the test ended, so a fast run used every connection of the test postgres (`too many clients already`), and the modules' own reads then failed: chat's `GetHistory` answered `internal` first. The package runs in about 15 seconds.

**A wait checks on its tick, never on the test.** testify's `Eventually` and `EventuallyWithT` run each tick in a
goroutine of its own, and return at the deadline without waiting for a tick still running. Until November 2026 the
conditions called the gamer's helpers, which checked on the test (`require.NoError(p.t, err)`). A tick still running at
the deadline then failed a test that had ended, Go panicked, and the panic ended the package's run with the tests after
it unrun (CI run 1456, 2026-11-16). A check that failed in a tick also called `FailNow` off the test's goroutine, which
stops that goroutine and not the test. So a helper checks on a `check`, the test or one tick, and a condition that
calls one is an `EventuallyWithT` that hands it its tick: `ada.on(c).stats()`, `s.game.noteOf(tickOf(t, c), …)`. A
tick calls with the test's context and keeps its failures; at the deadline, testify copies the last finished tick's
failures to the test. A helper that checks nothing and returns its error (`playerCard`, `tryClick`) may run in any
condition.

- a guest clicks a tile, and the planet stream and `GetTileHolder` see it (planet asks auth for the key over the internal listener);
- the take reaches progression's stats and scoring's `GetMyTally` over Redis, and a round's live standings, which scoring builds from planet's `GetTerritories`;
- a guest links Google over the fake provider, keeps its account, is given a name (`SignedIn` over Redis) and picks one (player asks auth whether the account is linked);
- a player posts, another reads the message under its name, and progression counts it (`MessageSent`);
- a guest uploads a screenshot to the bucket and reports a bug, and the operator opens it from the console listener; three calls with no session before it spend none of the address's allowance, since the session check is the outer interceptor;
- a guest does its flag's first mission and is paid once it signs in: missions draws the day from planet's map, hears the takes over Redis, asks player whether the account is signed in (`GetAccounts`), is told the sign-in (`PlayerSignedIn`, through player's outbox), and the mission pays XP: progression counts its goal times its kind's rate (`MissionsDone`, `GetLevel.mission_rates`). The test expects the XP of every mission done, not of the first alone. No flag holds 1,000 tiles on the test's map, so the second mission is a take-for for the flag too (see [Missions](missions.md)), and the bank's clicks also do it when its goal is at most the bank's: one draw in five, since each run's guest is a new account. Until 2026-11-17 the test expected the first mission's XP alone, and failed one run in five;
- an account asked deleted is hidden from the other players at once and kept whole, then forgotten by player, progression, scoring, chat, support, missions, planet and the quizzes (a quiz answer it gave, written in their table since no quiz comes within a test) once the purge deletes it (`auth.deletion.grace` is 3s there; auth's outbox, then player's `AccountDeleted` subscriber, then player's outbox and one `PlayerForgotten` subscriber in each other module), and a sign-in within the grace period brings it back;
- an operator signs in on the admin listener and grants itself a bomb, which the game session alone cannot;
- an operator bans a guest's account on `antibot.v1`, and planet refuses its click with a `BanRefusal` once the command
  came through the antibot's outbox and Redis; an unban on `antibot.v1` admits it again (`refusal_test.go`);
- an operator adds a battle entry of the rule schedule on the console listener (the gamemaster module asks planet,
  the antibot, the boxes, the bonuses and the quizzes which sets they keep), they all play its set once the gamemaster module called each
  (`PlayRuleSet`), scoring opens the battle's round, and the game client reads the battle's kind and its end on the public listener, as a GET and as the first
  event of the stream (`schedule_test.go`);
- a player reports a chat message, support tells `PlayerReported`, the chat's judge removes the message, and its
  outbox sends `DecideReport` back to support, which closes the report (`judge_test.go`);
- Claude connects with the operator's yes, lists the tools and calls one as the operator; a refusal is the tool's
  result (`connector_test.go`);
- an operator uploads a background and writes a set's cards, and a page reads the battle's teaser with the values the
  set plays and the points the battle gives (`promo_test.go`);
- a player says no to the marketing mails, its key turns them back on with no token and the mailbox's one-click POST
  stops them, and promo hears it leaving then forgotten (`emails_test.go`);
- a player's flag approved three hours ago and never paid for is mailed by the seeded scenario at the next round of
  the marketing mails, which asks flags, the shop and player over the internal listener; the operator reads the mail
  and the page tells its link's click with no token (`mails_test.go`). The stack runs a round every 100 ms, with the
  shop (off, no Stripe key) and the page's and the media's origins, so a mail's links are whole.

**One test there is not a smoke test and does not run by default**: `TestGiantEnclosuresOnTheWholeStack`
(`giant_enclosure_test.go`) is a measure, skipped unless `CP_GIANT_SCENARIOS` names the rings it plays; see
[Giant pockets, measured](enclose.md#giant-pockets-measured-2026-11-07).

**A new smoke test is for a new module or a new path between modules**, never for a rule. It is a happy path, on the shared stack, and it reads only what it wrote. A test that needs another config, another clock or a second stack belongs lower down.

On macOS, testcontainers asks the Docker credential helper before it pulls an image, and that can hang with no prompt in a non-interactive shell. `docker pull postgres:16-alpine` and `docker pull redis:7.4-alpine` once from a terminal avoid it.

**Tests build with `-tags testing`, so use `make test` rather than a bare `go test ./...`.** Anything else that loads test files needs the tag too: `go vet -tags testing ./...`, and an editor's language server (`gopls` `buildFlags: ["-tags=testing"]`, or `go.buildTags` in VS Code), which otherwise reports the helpers as undefined. A helper that more than one package needs cannot live in a `_test.go` file, so it lives in an ordinary `.go` file carrying `//go:build testing`. The tag, not a filename convention, is what keeps such a helper out of the production binary — and what lets `make deadcode` tell a helper apart from production code. `cpconfigs.FromFile`, `cpsession.TestKeyPair` (one fixed Ed25519 pair, so a test names both halves without carrying two magic strings), `cpredis.RecordedEvents` (the bus, for a use case that only publishes), `cpatomic.FakeTransactioner` and `cpatomic.FakeOutbox` (a transaction and an outbox for a use case; see [Transactions](transactions.md)), `refusals.MemoryStore` and `refusals.StoreContractSuite` (planet's refused callers), `cprules.MemoryStore` and `cprules.StoreContractSuite` (the rule sets of planet, the antibot and the offers; the suite runs on each module's migrations with that module's values), `rules.Seeded` (in each of the three: the set its migration keeps as `default`), `cprules.MemoryChoices` and `cprules.ChoiceStoreContractSuite` (the set the schedule chose), `schedule.FakeKeeper` and `schedule.FakeIDs` (the gamemaster module: a module that keeps some sets, and entry ids), `cpbootstrap.RunOn` (the boot, on listeners the test holds), `cppgtest`, `cpredistest` and `cps3test` (the containers, above) and `cptime.FixedClock` — the stand-still clock a dozen test packages drive time with — are the shared ones.

**`make deadcode` fails on any unreachable function**, in two passes, because "is this reachable?" has two different right answers depending on whether test code counts as a caller. The first pass excludes tests and tagged files, so **production code whose only caller is a test is reported as dead** — the case a plain `deadcode -test` forgives. The second pass includes both but keeps only findings inside tagged files, so an unused shared helper is reported too. `deadcode` is fetched at a pinned version by the target, so there is nothing to install.
