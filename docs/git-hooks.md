# Git hooks

`./.githooks/install` points git at [`.githooks/`](../.githooks), once per clone. Every hook takes `--no-verify`.

- **The install is a script, not a root `Makefile` target.** Build tooling lives in each app (see
  [Independence of the apps](app-independence.md)), and the hooks are the one thing that is the whole repo's.
- **pre-commit checks and never writes.** It checks formatting on staged Go paths and runs ESLint on changed
  web sources. The two games check shared packages with their own ESLint configurations. Changes to tool or
  module configuration trigger the app's full format or ESLint check. When Go formatting fails, run `make tidy`,
  read the diff and stage what you mean to commit.
- **commit-msg** enforces conventional commits and a subject of 72 characters at most. Merge, revert, fixup and squash
  subjects are git's, and left alone.
- **Hooks read the working tree.** Staged names and pushed commits select the checks. Unstaged edits to those
  files affect the result. Do not switch branches during a check.
- **Each hook sets `core.hooksPath` back to a relative `.githooks`, and runs the copy of the worktree it is in.** So a
  worktree runs its own branch's hooks, not the main checkout's.

## What blocks a push

The hook compares each pushed ref with its previous remote tip, using the merge base with `origin/main` for a new
branch. It considers both paths of a rename and ignores deleted refs. Keep `BACKEND_INPUTS` and
`COUNTRYCLICKER_INPUTS` in [pre-push](../.githooks/pre-push) in sync with the two backend workflows.

- **Branch pushes** test packages touched by the push and compile the commands and ClickPlanet smoke tests with
  their imports. The smoke stack runs in CI. Each affected backend also checks migrations against `origin/main`
  and verifies its copies of shared data. Changes to `deploy/` rerun the API tests even after a cached success.
  For `proto/` the hook can run ClickPlanet's Caddy routing test on its own.
- **Pushes to `main`** run the full suite, dead-code analysis, [lint](../apps/backend/docs/linting.md) and format
  checks for affected backends. Direct pushes can start a deployment before CI finishes. Changes to Go modules or
  backend tooling also get full checks. If Git cannot establish the range, both backends get full checks.
- **`CLICKPLANET_FULL_CHECKS=1 git push`** requests the same full checks on a branch. CI checks the complete
  affected backend on pull requests, including callers whose own source files did not change.

Run `./.githooks/test` from the root to exercise the selection and failure paths in a temporary repository.
