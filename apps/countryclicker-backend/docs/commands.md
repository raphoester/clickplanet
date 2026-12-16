# Commands

Run from `apps/countryclicker-backend`.

- **`make test` needs Docker**: the postgres tests share one container, with a database cloned from a migrated
  template for each test. Its image and the Dockerfile's come from Amazon's public registry, for the reason in
  [ClickPlanet's testing](../../backend/docs/testing.md).
- **`make test PKGS="./internal/chat/..."`** runs a subset with the full suite's flags. `make check-compile`
  compiles the commands, their tests and their imports. After a change to `deploy/` or `countryclicker/proto/`,
  run `make test-api` to bypass Go's cached result for these inputs outside the module.
- **`make lint` runs the version in `.golangci-lint-version`**, on the Go of `go.mod`, as CI and the git hooks do
  ([ClickPlanet's linting](../../backend/docs/linting.md)).
- **Three sources are copies, never edited by hand**: `make proto` (from `countryclicker/proto`), `make map` (from
  `countryclicker/map/boards`, embedded in the binary) and `make phrases` (ClickPlanet's banned chat phrases).
  `make check-map` and `make check-phrases` fail when a copy differs; CI runs them.
- **The API alone**: `go run ./cmd/api -config ../../deploy/countryclicker.yaml`, against the local stack's postgres.
