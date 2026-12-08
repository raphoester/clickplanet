# Linting

`make lint` runs **golangci-lint**, configured in [`.golangci.yaml`](../.golangci.yaml).
An unpinned linter turns a green branch red on somebody else's release schedule,
so the hooks and CI's `lint` job run the same linter on the same Go:

- **The version is in [`.golangci-lint-version`](../.golangci-lint-version)**, and
  only there. CI's golangci-lint-action reads it with `version-file`. The
  `Makefile` downloads that release's binary to `bin/golangci-lint-<version>`
  (ignored by git) the first time a lint target needs it, so a version bump is a
  one-line change and every clone follows it. `make setup-tools` only installs it.
  A `golangci-lint` on your `PATH` is never used.
- **The Go is the `go` line of `go.mod`.** CI's setup-go installs exactly that
  version, and the `Makefile` runs the linter with `GOTOOLCHAIN=go<that version>`,
  which Go downloads if needed. The linter reads the export data that this Go
  writes, so another Go gives another verdict: golangci-lint v2.13.1 under
  go1.27.3 stops at `export data version 5 is greater than maximum supported
  version 4` (typecheck), where go1.27.0 is clean.
- **gofumpt and gosec are the ones built into that golangci-lint.** A standalone
  `gofumpt` in your editor can format differently. On 2026-12-02 the local
  golangci-lint was v2.14.0 (gofumpt v0.12.0, gosec v2.29.0). It realigned
  map-literal keys in `cmd/clips/internal/posts/findings_test.go` and reported
  G407 on the four auth sealers, while CI's v2.13.1 (gofumpt v0.11.0, gosec
  v2.28.0) passed both. G407 there is a false positive: the sealers use
  `cipher.NewGCMWithRandomNonce`, whose `Seal` takes a nil nonce and draws a
  random one. When the pin moves past v2.13.1, put a `//nolint:gosec` with that
  reason on those lines.

**Formatting is gofumpt**, enabled in the `formatters` block of the same file
and run by `make tidy`. It goes through golangci-lint rather than a `gofumpt`
binary of its own: one pinned version to install instead of two that can
disagree, and it already knows which files are generated. gofumpt is a strict
superset of gofmt, so anything it accepts `gofmt` accepts.

`make check-format` is the non-rewriting half, and it is what CI runs. Note that
`golangci-lint fmt --diff` **prints a diff but exits 0 either way**, so the
target tests its output rather than its status — a `check-format` written the
obvious way passes on an unformatted tree. It also runs `go mod tidy -diff`, which
writes nothing and fails on an untidy `go.mod`, so that is caught in the same place.

**`run.build-tags` is `testing`**, for the same reason `go vet` needs it: without
the tag the linters load a tree where the shared helpers are undefined and report
that instead of anything real.

**Test files are linted like production code.** The only per-path exclusion is
`generated/`, which `make proto` owns. Where a linter is wrong about a specific
line, the line carries a `//nolint` naming the linter and the reason — which
keeps the rule live everywhere else:

- `nilnil` — three constructors return `(nil, nil)` for **"this feature is off"**,
  and the caller checks for nil and mounts nothing. A sentinel would make every
  caller unwrap one. Annotated per site so an *accidental* `nil, nil` is still caught.
- `gosec` G404 — `math/rand` in the antibot tests is deterministic on purpose:
  a fixed seed replays the exact click stream a watchdog is asserted against.
- `bodyclose` — it cannot see a body closed by a helper's `t.Cleanup`.

**Two linters are deliberately off**, and both were switched off on evidence
rather than left out:

- **`exhaustruct`** wants every field named at every struct literal. That suits
  DTOs; it does not suit this codebase, where most structs are stateful objects
  whose zero values are correct and meaningful. It produced 161 findings, of
  which the representative ones are `Jury is missing field mu` (a `sync.Mutex`
  you cannot meaningfully write in a literal), `caller is missing fields clicks,
  tiles` (counters that start at zero), and nine `Evidence is missing fields
  Rule, Fields` — where `Evidence{}` *is* the "nothing to report" value.
- **`forbidigo`** has nothing to forbid here yet. It is worth turning on the day
  a retired pattern needs to stay retired.

`wrapcheck` is on, with `extra-ignore-sigs` for the signatures this codebase
returns bare **on purpose**: use cases called by a handler, because the handler maps the
domain sentinels centrally and a wrap would put a second sentence in front of a
message it already chose; and pure delegations, where the callee already named
what failed.
