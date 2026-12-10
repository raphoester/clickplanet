# CLAUDE.md

Country Clicker's API, in Go: guests, and short matches played in memory and kept in postgres. A copy of ClickPlanet's
backend layout (`apps/backend`), trimmed to what this game needs; it imports nothing from it. This file is only an index
(see the root [Docs rule](../../CLAUDE.md#docs-rule)).

- [Commands](docs/commands.md) — tests need Docker; proto, map and phrases are checked copies, never edited by hand.
- [Configuration](docs/configuration.md) — `env://` secrets, the preflight cache, the heartbeat, the shared connection budget.
- [Guests](docs/guests.md) — a header token, no sign-in; ClickPlanet's name rules plus extra bans; no Redis.
- [Matches](docs/matches.md) — room routing, capitals apart, a fair draw, the quota, loot, bots, keep and restore.
- [Rules](docs/rules.md) — one rules row edited by hand; why the quota, refill and shield values.
- [Funnel](docs/funnel.md) — steps once per guest and match; a non-blocking queue; the daily read (its SQL is tested).
- [Chat](docs/chat.md) — ClickPlanet's chat trimmed; seated guests only; reports in psql (its SQL is tested).
- [Logs and metrics](docs/observability.md) — decorators and the observer log; private `/metrics`; the poller trap.
- [Deploy](docs/deploy.md) — a second container on ClickPlanet's box; what it shares with it.
