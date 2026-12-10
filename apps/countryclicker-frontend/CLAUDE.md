# CLAUDE.md

Country Clicker's page: one React page over a Three.js globe. The globe, the look and the network layer are
ClickPlanet's, from `packages/globe`, `packages/ui` and `packages/net`; the rest is made from copies of `apps/frontend`.
It talks to the Country Clicker backend only. This file is only an index (see the root
[Docs rule](../../CLAUDE.md#docs-rule)).

- [Commands](docs/commands.md) — `tsc -b`, not `npx tsc`; an unset API address hits production.
- [The board](docs/board.md) — five boards, one per map size; how to regenerate them; a renumbering ends kept rooms.
- [The globe](docs/globe.md) — ClickPlanet's globe, never rewritten; the capital ring; bombs and boxes; no sea bombs.
- [The flow](docs/flow.md) — the shared net layer; wake and resync rules; the settings save race; click pre-checks.
- [The chat](docs/chat.md) — a thin shell over the shared chat; a page-side seen mark; no links.
- [The guest and the funnel](docs/guest-and-funnel.md) — one guest per page; visible-only beats; reload on restart.
- [The page's shell](docs/shell.md) — copied from ClickPlanet; the inline stale-build guard kept in step by diff.
