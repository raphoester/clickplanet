# Commands

The targets are in the [`Makefile`](../Makefile). What it does not say:

- **`make test` needs Docker running**: the store tests start postgres, Redis and an S3 gateway in containers (see
  [Testing](testing.md)). A bare `go test` needs `-tags testing`:
  `go test -tags testing ./internal/planet/... -run TestName`, or `go test -tags testing ./... -race`.
- **`make test PKGS="./internal/planet/... ./internal/shared/cpipscope"`** runs just those packages with the
  same flags as the full suite. `make check-compile` compiles the commands, smoke tests and their dependencies
  without booting the stack. Run `make test-api` after changing `deploy/`. For a `proto/` change,
  `make test-routes` runs the Caddy routing test on its own.
- **`make proto` needs the `buf` CLI.**
- **A target that copies or vendors data writes files to commit**: `quiz`, `flags`, `moderation`, `map`, `vpn-lists`,
  `disposable-domains`, `historic-scripts`, `fish`, `zernio-spec` then `zernio`, `letters` and `context-map`. Each
  `check-*` copy fails in pre-push and CI while the copy differs from its source.
- **`make letters` takes about ten minutes** on 12 cores, and fetches its fonts into `$TMPDIR` once.
- **Run the API locally**: `go run ./cmd/api -config cmd/api/example.yaml`, with postgres and Redis (see
  [Local full stack](../../../docs/local-stack.md)).

The tools outside the `Makefile`:

- `cmd/clips`: as `.github/workflows/clips.yml` runs it. `go run ./cmd/clips edit -findings <file> -prompt` prints what
  the editor would send and asks nothing. See [The clips job](clips-job.md).
- `cmd/teasers`: see [Battle teasers on TikTok and YouTube](teasers-job.md).
- `cmd/translations`: the translate skill's bookkeeping, with no network and no key. See the frontend's
  [Translation](../../frontend/docs/i18n.md#translating).
- `cmd/letterhead`: a mail of each shape, as HTML and text in `-out`. With `-to <address> -account <id>` and
  `CLOUDFLARE_EMAIL_TOKEN`, each is mailed, to look at in real mail clients. See [Shared](shared.md).
