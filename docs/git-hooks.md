# Git hooks

`./.githooks/install` points git at [`.githooks/`](../.githooks), once per clone.
pre-commit checks the format and lints whichever app has staged changes, and
writes nothing (run `make tidy` yourself when the format check fails), commit-msg enforces conventional commits, and pre-push runs the
backend's tests, dead-code check, linter and format check concurrently, checks
that the backend's copies of the quiz bank and of the moderation policy are the
ones in `quiz/` and `docs/`, and checks the backend's migrations against
`origin/main` ([Migrations](../apps/backend/docs/migrations.md)). All three take
`--no-verify`.

pre-push runs its checks only when a pushed commit changes what they read:
`apps/backend/`, `proto/`, `quiz/`, `docs/moderation.md`, and `deploy/`, whose
config files the backend's tests load. Otherwise it says the checks were skipped.
A new branch is compared with `origin/main`. When the hook cannot tell what
changed (a remote commit it does not have, no `origin/main`), it runs them.
CI's `check backend` workflow runs on the same paths: a change to one list is a
change to the other.

The backend's linter is the one CI's `lint` job runs: the version in
`apps/backend/.golangci-lint-version`, on the Go of `apps/backend/go.mod`, both
read by the `Makefile` and by CI ([Linting](../apps/backend/docs/linting.md)).
So a clean `main` passes the hooks, and a branch the hooks pass passes CI's lint.

It is a script rather than a root `Makefile` target on purpose — see
[Independence of the apps](app-independence.md).
