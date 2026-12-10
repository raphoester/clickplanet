# Git hooks

`./.githooks/install` points git at [`.githooks/`](../.githooks), once per clone. Every hook takes `--no-verify`.

- **The install is a script, not a root `Makefile` target.** Build tooling lives in each app (see
  [Independence of the apps](app-independence.md)), and the hooks are the one thing that is the whole repo's.
- **pre-commit checks and never writes.** When the format check fails, run `make tidy`, read the diff and stage what
  you mean to commit. A hook that formats rewrites files the commit does not touch, stages the unstaged hunks of a
  partly staged file, and leaves those rewrites behind when it fails.
- **commit-msg** enforces conventional commits and a subject of 72 characters at most. Merge, revert, fixup and squash
  subjects are git's, and left alone.
- **pre-push runs a Go backend's checks only when a pushed commit changes what they read** (`BACKEND_INPUTS` and
  `COUNTRYCLICKER_INPUTS` in `.githooks/pre-push`). `deploy/` is in both lists, because each backend's tests load its
  config files there. When the hook cannot tell what changed, it runs both. **CI's `check backend` and
  `check countryclicker backend` workflows run on the same paths: a change to one list is a change to the other.**
- **The Go checks run on the working tree**, not on what is staged or pushed. Do not switch branches while pre-push
  runs.
- **Each backend's linter is the one its CI `lint` job runs** ([Linting](../apps/backend/docs/linting.md)). So a clean
  `main` passes the hooks, and a branch the hooks pass passes CI's lint.
- **Each hook sets `core.hooksPath` back to a relative `.githooks`, and runs the copy of the worktree it is in.** So a
  worktree runs its own branch's hooks, not the main checkout's.
