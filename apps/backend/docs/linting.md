# Linting

`make lint` runs [the backend's conventions](../tools/conventions) and golangci-lint, configured in
[`.golangci.yaml`](../.golangci.yaml). The CI lint job runs both checks.

## One linter, one Go, everywhere

**An unpinned linter turns a green branch red on somebody else's release schedule.** So the hooks and CI's `lint` job
run the same linter on the same Go:

- **The linter's version is in [`.golangci-lint-version`](../.golangci-lint-version).** CI reads it with `version-file`
  and passes the action's installed binary to the format check. Locally the `Makefile` uses the pinned executable in
  `bin/`. New worktrees link to a shared download under `$XDG_CACHE_HOME/clickplanet` (default
  `~/.cache/clickplanet`), keyed by OS, architecture and version. Local checks ignore any linter on your `PATH`.
- **The Go is the `go` line of `go.mod`.** CI's setup-go installs it, and the `Makefile` runs the linter with
  `GOTOOLCHAIN=go<that version>`. The linter reads the export data this Go writes, so another Go gives another verdict:
  v2.13.1 under go1.27.3 stops at `export data version 5 is greater than maximum supported version 4`.
- **gofumpt and gosec are the ones inside that golangci-lint.** A standalone `gofumpt` in an editor can format
  differently, and a newer golangci-lint brings a newer gosec. **When the pin moves past v2.13.1**, gosec reports G407
  on the four auth sealers: a false positive, since `cipher.NewGCMWithRandomNonce` draws the nonce. Put a
  `//nolint:gosec` with that reason on those lines.

## Format

- **gofumpt runs through golangci-lint** (`make tidy`), not as a binary of its own: one pinned version, not two that
  can disagree, and it knows which files are generated.
- **`make check-format` tests the output of `golangci-lint fmt --diff`, not its status**, which is 0 either way. A
  `check-format` written the obvious way passes on an unformatted tree. It also runs `go mod tidy -diff`.
- **`make check-go-format FILES="./path/to/file.go"`** checks just those files. The commit hook uses this for
  ordinary Go edits, leaving whole-module analysis to CI and [full pushes](../../../docs/git-hooks.md).

## Rules

- **`make check-conventions`** checks [sets](shared.md) and the [transaction context](transactions.md) with one
  Go analysis pass. Loading these rules through gocritic used to start a separate `go env` for each package.
- **`run.build-tags` is `testing`.** Without it the linters load a tree where the shared test helpers are undefined.
- **Test files are linted like production code.** Only `generated/` is excluded.
- **A wrong finding gets a `//nolint` on its line, naming the linter and the reason.** The rule stays live everywhere
  else. The known ones: `nilnil` on three constructors that return `(nil, nil)` for "this feature is off" (a sentinel
  would make every caller unwrap one); gosec G404 on `math/rand` in the antibot tests, whose fixed seed replays one
  click stream; `bodyclose` where a helper closes the body in `t.Cleanup`.
- **`exhaustruct` is off.** Most structs here are stateful objects whose zero values are right: a `sync.Mutex`,
  counters that start at zero, `Evidence{}` as "nothing to report". It made 161 findings of that kind.
- **`forbidigo` is off** until a retired pattern needs to stay retired.
- **`wrapcheck` is on, with `extra-ignore-sigs` for errors returned bare on purpose**: a use case called by a handler
  (the handler maps the domain's sentinels in one place, and a wrap would put a second sentence before the message it
  chose), and a pure delegation, whose callee already named what failed.
