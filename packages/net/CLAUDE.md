# CLAUDE.md

The games' network layer over Connect, ClickPlanet's: the stream that reopens, the retries, the connection's health,
the reload on a server restart, the renewal of a lost session and the `?diag` report. No React, no game. This file is
only an index (see the root [Docs rule](../../CLAUDE.md#docs-rule)).

- [Shared packages](../../docs/packages.md) — what is in this package, how an app links it, and the checks to run after
  a change: every app that uses it.
- [Backends](../../apps/frontend/docs/backends.md) — the retries, the streams and the connection's health, as
  ClickPlanet's page uses them.
- [A server restart reloads the page](../../docs/reload-on-restart.md) — `restarts.ts`.
- [`?diag`](../../apps/frontend/docs/diag.md) — `diag.ts`.
