# CLAUDE.md

Country Clicker's API, in Go: guests, and short matches played in memory and kept in postgres. A copy of ClickPlanet's
backend layout (`apps/backend`), trimmed to what this game needs; it imports nothing from it. This file is only an index
(see the root [Docs rule](../../CLAUDE.md#docs-rule)): each line names a doc in [`docs/`](docs).

- [Commands](docs/commands.md) — `make test` (Docker for postgres), `make lint`, `make deadcode`, `make check-format`,
  `make proto`, `make map`, `make check-map`, `make phrases`, `make check-phrases`, `make dBuild`, `go run ./cmd/api`.
- [Configuration](docs/configuration.md) — the YAML (`deploy/vps/countryclicker.yaml`, `deploy/countryclicker.yaml`),
  `env://` secrets, the four allowed origins, the pools and the connection budget shared with ClickPlanet.
- [Guests](docs/guests.md) — no sign-in: a token in the page's localStorage, sent as `X-Session-Token`, a generated
  name, `SetName` with ClickPlanet's username rules; how the other modules read the caller and hear a new name.
- [Matches](docs/matches.md) — the public rooms guests share on the board `d100`, the five map sizes and their boards
  (capital shields from the tile count), Play's routing, the list and the links, the 60 s countdown, the bots, a room's
  nations near each other, their capitals 6 steps apart, and drawn so no guest starts between its enemies, the click rules, the click quota (ClickPlanet's limiter copied: a stock a seat, a refill a nation, a dearer click on
  enemy land, the values measured), the war (capital shields, the knock-out that blanks the land or
  hands it to the taker, the cut-off that blanks land cut from its capital and its cost, wiped out, last standing), the
  loot (boxes near the fronts, spread, enclose, virus, the bomb's range and circle, shields placed on the nation's tiles, the refill that fills a seat's stock and its
  weight measured),
  the bots' plans (each move scored by rules, by difficulty, and how each saves its clicks), the end and its personal ranks, the rematch in the same
  room, the owner, the leave and the kick, the owner's controls (stop the countdown, start now with bots, the settings
  offered, the knock-out among them), the result's lifetime, the stream; played in memory, kept in postgres every 2 s
  and at a stop, so a deploy pauses a match and the next boot resumes it, result and rematch lobby included; a new
  board's migration drops the kept rooms.
- [Funnel](docs/funnel.md) — the arrivals, the heartbeats and the steps of a match with its count of guests, each
  match's board, in the schema `funnel`; the saved daily read per host and source (newcomers, 10 clicks, first match
  finished, first match shared, pressed Rematch, played a rematch, median session, next-day return).
- [Chat](docs/chat.md) — one chat per room, kept across rematches, for the guests seated in it; ClickPlanet's rate
  limit, length and banned phrases (copied by `make phrases`), reports in `chat.reports` with the owner's SQL query,
  30 days' retention with the senders' addresses and its prune; the room owner's kick.
- [Rules](docs/rules.md) — the knobs a new room reads (not the capitals' shields, which the board counts), one row in
  `matches.rules`, edited by hand in SQL; the loot's knobs in tiles and steps, the same on every board.
- [Logs and metrics](docs/observability.md) — ClickPlanet's `log_*` and `prom_*` decorators around the rooms' calls and
  their store, its observer for what the tick does; each log line of a room and what it carries; `/metrics`, its
  series, never public, kept by ClickPlanet's poller.
- [Deploy](docs/deploy.md) — a second container on ClickPlanet's box, its workflow, its database, its Caddy site.
