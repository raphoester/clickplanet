# Git hooks

`./.githooks/install` points git at [`.githooks/`](../../../.githooks). It is a
script rather than a root `Makefile` target because this repo keeps build tooling
inside each app, and hooks are the one genuinely repo-wide thing.

- **pre-commit** — `make check-format` and `make lint-ci`, plus the frontend's
  and the backoffice's eslint, each only when that app has staged changes. It
  checks and never writes: when it fails, run `make tidy` yourself, look at the
  diff and stage what you mean to commit. A hook that formats rewrites files the
  commit does not touch and stages unstaged hunks of a partly staged file, and
  when it then fails those rewrites stay behind for the next `git commit -a`.
- **commit-msg** — conventional commits, which the history already uses, and a
  72-character subject so `git log --oneline` stays readable. Merge, revert,
  fixup and squash subjects are git's to format and are left alone.
- **pre-push** — `make test`, `make deadcode`, `make lint-ci`,
  `make check-format`, `make check-quiz`, `make check-moderation` and
  `make check-migrations BASE=origin/main` ([Migrations](migrations.md)), run
  concurrently; output is only printed for a step that fails.

The Go checks run on the working tree, not on the staged content. The linter
is the one CI runs ([Linting](linting.md)), so a clean `main` passes both.

All three take `--no-verify`. The hooks re-point `core.hooksPath` at a *relative*
`.githooks` on every run, so a worktree runs its own branch's hooks rather than
the main checkout's.
