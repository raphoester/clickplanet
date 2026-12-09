# Git hooks

`./.githooks/install` points git at [`.githooks/`](../.githooks), once per clone.
pre-commit checks the format and lints whichever app has staged changes, and
writes nothing (run `make tidy` yourself when the format check fails), commit-msg enforces conventional commits, and pre-push
checks the two Go backends, each only when a pushed commit changes what its checks read. All three take `--no-verify`.

| Backend | Its checks, run concurrently | What they read |
|---|---|---|
| ClickPlanet's (`apps/backend`) | the tests, the dead-code check, the linter, the format check, the copies of the quiz bank, of the flags and of the moderation policy against `quiz/`, the page's `countries.json` and `docs/`, the migrations against `origin/main` ([Migrations](../apps/backend/docs/migrations.md)) | `apps/backend/`, `proto/`, `quiz/`, `docs/moderation.md`, `apps/frontend/static/countries/countries.json`, `deploy/` |
| Country Clicker's (`apps/countryclicker-backend`) | the tests, the dead-code check, the linter, the format check, the copies of the boards and of ClickPlanet's banned chat phrases (`make check-map`, `make check-phrases`), the migrations against `origin/main` | `apps/countryclicker-backend/`, `countryclicker/`, `apps/backend/internal/chat/internal/messages/banned.go`, `deploy/` |

`deploy/` is in both lists, because each backend's tests load its config files there. For a backend with no
changed input, the hook says its checks were skipped. A new branch is compared with `origin/main`. When the hook
cannot tell what changed (a remote commit it does not have, no `origin/main`), it runs both.
CI's `check backend` and `check countryclicker backend` workflows run on the same paths: a change to one list is a
change to the other.

Each backend's linter is the one its CI `lint` job runs: the version in its
`.golangci-lint-version`, on the Go of its `go.mod`, both
read by its `Makefile` and by CI ([Linting](../apps/backend/docs/linting.md)).
So a clean `main` passes the hooks, and a branch the hooks pass passes CI's lint.

It is a script rather than a root `Makefile` target on purpose — see
[Independence of the apps](app-independence.md).
