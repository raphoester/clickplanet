# Commands

Run from `apps/countryclicker-backend`. The targets are copies of ClickPlanet's (`apps/backend/Makefile`).

| Command | What it does |
|---|---|
| `make test` | every test, with `-tags testing`. The postgres tests start a container (testcontainers): Docker must run. |
| `make lint` | golangci-lint v2.13.1 with the ruleguard rules in `tools/ruleguard` (pin `GOTOOLCHAIN=go1.27.0`). |
| `make check-format` | `golangci-lint fmt --diff`, as CI runs it. `make tidy` fixes it. |
| `make deadcode` | fails on a function nothing calls. |
| `make check-migrations` | each module's migrations are in order (`cmd/migrationcheck`). |
| `make proto` | regenerates `generated/proto` from `../../countryclicker/proto`. |
| `make map` | copies `../../countryclicker/map/boards` into `generated/map/boards`, embedded in the binary. |
| `make check-map` | fails when that copy differs from the source. |
| `make phrases` | copies ClickPlanet's banned chat phrases (`apps/backend`, `messages.DefaultBannedPhrases`) into `generated/phrases/banned.txt`. |
| `make check-phrases` | fails when that copy differs from ClickPlanet's list. CI runs it. |
| `make dBuild` | builds the image `countryclicker-back:local` for the local stack. |
| `go run ./cmd/api -config ../../deploy/countryclicker.yaml` | the API on its own, against the local stack's postgres. |
