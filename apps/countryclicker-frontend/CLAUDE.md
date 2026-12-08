# CLAUDE.md

Country Clicker's page: one React page over a Three.js globe, made from copies of `apps/frontend`. It talks to the
Country Clicker backend only. ClickPlanet does not change for it.

- [Commands](docs/commands.md) — dev, build, test, lint, the bindings, the deploy; `./node_modules/.bin/tsc -b`.
- [The board](docs/board.md) — the `small` board in `static/boards/small/`, made by `npm run map:generate`, and how to
  regenerate it with the backend's copy.
- [The globe](docs/globe.md) — what was copied from ClickPlanet's viewer, what was cut, and how a nation's land wears
  its flag.
- [The flow](docs/flow.md) — the flag, Play, the list of rooms, the room link, the room and its flag change, the match,
  the result, the stream and its reconnect, the match picked up again after a server restart.
- [The guest and the funnel](docs/guest-and-funnel.md) — the guest token in `localStorage`, the arrival, the beats,
  the reload on a server restart.
