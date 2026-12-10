# Country Clicker

**Country Clicker is a second game in this repo: short matches between a few nations on a small globe, for guests
only.** It shares nothing with ClickPlanet at run time: its own apps, its own database, its own contract.

- **It reuses what ClickPlanet solved, and never writes it again from scratch** (the owner's rule): the globe, the UI
  parts, the network layer, the click quota, the stream, the wiring and the infrastructure. The frontend shares
  ClickPlanet's code through `packages/globe`, `packages/ui` and `packages/net`; the backend keeps a copy of ClickPlanet's
  layout and code and imports nothing from it (see [Shared packages](packages.md)). The docs say which rules are
  ClickPlanet's, copied.
- **It differs only where the game does.** No sign-in: a guest is a token, so there is no account, no Turnstile and no
  antibot ([guests](../apps/countryclicker-backend/docs/guests.md)). A match lasts minutes and plays in the process's
  memory, kept in postgres every 2 s so a deploy pauses it
  ([matches](../apps/countryclicker-backend/docs/matches.md)). Where ClickPlanet's numbers live on a world of days, its
  knobs were measured again for a match of minutes ([rules](../apps/countryclicker-backend/docs/rules.md)).

## Its sources

Like ClickPlanet's, they live at the root, and each app holds a committed copy.

- **`countryclicker/proto/` is its contract**, one package per bounded context (`guests.v1`, `matches.v1`, `funnel.v1`,
  `chat.v1`), its own buf module. After an edit: `make proto` in `apps/countryclicker-backend`, `npm run proto` in
  `apps/countryclicker-frontend`.
- **`countryclicker/map/boards/` holds five boards, one a map size**, made by a copy of ClickPlanet's generator in
  `apps/countryclicker-frontend` (see the page's [board](../apps/countryclicker-frontend/docs/board.md)). `make map` in
  the backend copies them into `generated/map/boards/`, and `make check-map` fails when the copy differs. The files are
  content-addressed as ClickPlanet's are ([the map's geometry](../map/README.md)).
