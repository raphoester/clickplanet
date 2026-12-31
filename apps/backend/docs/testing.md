# Testing

Tests use `testify`, and build with `-tags testing`: run `make test`, never a bare `go test ./...`. Anything else that
loads test files needs the tag too: `go vet -tags testing ./...`, and the editor's `gopls` (`buildFlags:
["-tags=testing"]`), which otherwise reports the shared helpers as undefined.

## What is tested where

**Three levels, and nothing else.**

- **A use case's test, over in-memory fakes, pins each rule.**
- **An adapter's test runs on the real thing.** A store's test is the contract suite it shares with its fake, so the
  fake stays true.
- **An e2e smoke test shows that the modules are wired**: the boot, the listeners, the calls over the internal
  listener and the events over Redis.

So there is no test of a domain rule a use case's test already pins, of a handler or use case that passes an error on
unchanged, of a fake outside its contract suite, or of a migration's conversion of the rows: a migration runs once and
never changes, and every store test runs all the migrations on an empty schema. **One migration keeps a test on
purpose**: planet's `20261117133227_boards_and_eras` moved each past arena's events to its map, and a wrong window
would misfile history for good.

**A test that memory is freed or bounded stays** (a watchdog's sweep, a cap, a registry forgetting a caller). Nothing
else shows a leak before the box runs out of memory.

**`e2e/` holds smoke tests only.** A rule, an edge case, a refusal or an error code is pinned lower down, where a test
runs in milliseconds and names the rule it breaks. An e2e test costs a stack and only says that something went wrong.
In October 2026 the package had grown to 107 tests and six minutes. **A new smoke test is for a new module or a new
path between modules**: a happy path on the shared stack, which reads only what it wrote. A test that needs another
config, clock or stack belongs lower down.

`TestGiantEnclosuresOnTheWholeStack` is a measure, not a smoke test: it is skipped unless `CP_GIANT_SCENARIOS` names
its rings.

**In-memory matches use `testing/synctest`** so a round, a disconnect or a slow reader can exercise the real timers
in virtual time. Keep real network calls and the smoke stack on the wall clock.

## Containers

**A postgres store's tests need Docker**, and so do the tests of `cps3`, `s3_attachment_bucket`, `cpoutbox` and
`cpredis`. Everything above a store runs on a fake of its port, with no Docker.

- **The container helpers are packages of their own** (`cppg/cppgtest`, `cpredis/cpredistest`, `cps3/cps3test`),
  behind the tag. A test binary that links testcontainers runs its `init`, which lists every process on the machine:
  8 seconds for tests that run in 1 ms. When the helpers were in `cppg`, `cpredis` and `cps3`, 393 of 875 test binaries
  linked it, and only 129 start a container. A test package that imports them and starts nothing pays that `init`.
- **A container is ready when it answers, not when its port opens.** The S3 gateway's port opened before it served,
  and the first upload got `EOF` in 2 runs out of 15. Wait on a real answer: an HTTP call, or a line the server logs
  once it serves.
- **One postgres per run of `go test`, one database per package, never a container per test.** Every package's process
  finds the run's container (testcontainers' reuse, named after the session) and works in its own `test_<random>`
  database. When each of 204 packages started its own, a run took 20 minutes, and a start under CI's load failed one
  run in a few. The server runs with `fsync`, `synchronous_commit` and `full_page_writes` off, since no test crashes it,
  and `max_connections=1000`.
- **A new database is a copy of a migrated template**: the first process to ask for a schema migrates
  `template_<schema>_<hash of the migrations>` under an advisory lock, and every later database is a
  `CREATE DATABASE … TEMPLATE` of it (~20 ms against a second or more). The template is built under another name and
  renamed once migrated, so a process that dies half way leaves nothing to copy.
- **For many isolated databases in one package, start a `cppgtest.Server` once with `server.Run(m)` in `TestMain`.**
  Each `server.OpenNewSchema` still gets a fresh database. Calling `StartServer` in each scenario also discovers
  the container and creates an extra database every time.
- **A suite empties its schema with `Purge`; a test that needs the seeded rows opens a new database**
  (`server.OpenNewSchema`), since `Purge` deletes them too. A planet suite seeds `earth-1` and the world's era again
  after `Purge` (`eras.Reseed`): every row names a board.
- **A test that uses the shared server is external** (`package x_test`): an internal test cannot see it, and `cpredis`'s
  cannot even import `cpredistest`. An `export_test.go` hands it what it needs.
- **The test images and the base images of both Dockerfiles come from Amazon's public registry**, the same official
  images as Docker Hub's. Each CI shard pulls PostgreSQL and Redis before the tests start. When the registry
  reaches its download quota, the runner uses the same official tags from Docker Hub.
  Testcontainers' reaper exists on Docker Hub only, so `make test` turns it off on GitHub, which throws the machine
  away after each run.
- **On macOS, testcontainers can hang on the Docker credential helper** in a non-interactive shell. Run
  `docker pull public.ecr.aws/docker/library/postgres:16-alpine` and
  `docker pull public.ecr.aws/docker/library/redis:7.4-alpine` once from a terminal.

## The test board

**`fixture-1` is a coarse earth cut from `earth-1`** (2,998 tiles), embedded under the `testing` tag alone, so a test
binary carries it and production does not. The page's `npm run map:fixture` writes it into every app's test data:
never edit it by hand. A test of anything sized from the board runs on `earth-1` (every value unchanged) and on the
fixture (scaled): see [Sized from the board](boards-and-eras.md#sized-from-the-board).

## The smoke stack

- **It boots every module once, on one postgres and one Redis**, and every test plays with its own accounts, tiles and
  flags. Since every test clicks from one address, the stack writes its own clicks into planet's `default` set and turns
  every antibot watchdog off: a burst of clicks would get its player banned, sooner or later depending on the machine.
- **Its world plays `earth-2`, as production does**: a world era on it is written before planet boots. `earth-1` has
  no provinces, and a clash needs one.
- **`TestClashesAndPractice` sets up each match in turn, then plays the rounds in parallel.** Claim each province
  and player before `t.Parallel()`. Use the subtest's `*testing.T` and filter shared broadcasts to its own game.
  The surrounding testify suite still runs one method at a time.
- **`TestAccountsAndTakes` overlaps the waits for outbox events and ledger flushes.** Its cases have distinct
  accounts and tiles. A test that reads the next global update or changes a rule stays outside this group.
- **`cpbootstrap.RunOn` serves on listeners the test already holds**, bound to `127.0.0.1:0`. A port picked free and
  closed again can be taken by another process before the server binds it.
- **A helper that a test polls opens no pool.** The stack opens the pools it reads once, at boot. A helper that opened
  one per call, polled every 20 ms, used every connection of the test postgres, and the modules' own reads failed.
- **A wait checks on its tick, never on the test.** testify's `Eventually` runs each tick in its own goroutine and
  returns at the deadline without waiting for a tick still running. A tick that checked on the test failed a test that
  had ended: Go panicked and the package's later tests never ran. So a condition that calls a checking helper is an
  `EventuallyWithT` that hands it its tick. A helper that checks nothing and returns its error may run in any
  condition.

## Helpers and dead code

- **A helper that more than one package needs is an ordinary `.go` file with `//go:build testing`**, not a `_test.go`
  file. The tag keeps it out of the production binary, and lets `make deadcode` tell it from production code.
- **`make deadcode` runs two passes.** The first leaves out tests and tagged files, so production code whose only
  caller is a test is reported dead. The second keeps only findings inside tagged files, so an unused helper is
  reported too.

## Reusing test results

- **Use `make test` or `make test PKGS="./internal/planet/..."`** for the same flags in every worktree.
  `-trimpath` removes checkout paths from compiled objects. `GOFLAGS=-count=1 make test` forces fresh results
  while keeping the build cache.
- **Embed static test inputs** in test files or helpers behind the testing tag. The cache then sees the file's
  contents even when a fresh checkout changes every modification time. Go does not track reads outside the module.
  Run `make test-api` after editing `deploy/` or `make test-routes` for `proto/`, as the
  [push hook](../../../docs/git-hooks.md) does.
- **CI distributes packages across six runners** (`make test SHARD=i/6`). [The hash](../tools/shard.awk) keeps a
  package on the same runner when a different package is added. Shard 1 always runs `cmd/api` uncached.
- **Main and manual runs execute the full suite.** The shared cache contains dependencies and compiled objects from
  build and vet. Once that cache is warm, each main test runner saves only its additions. Pull requests restore
  these on top of the shared cache so Go can reuse successful results after checking the binary and recorded inputs.
- **`make test` builds with `-vet=off`.** CI's `go vet -tags testing ./...` and golangci-lint's `govet` run all of vet.
