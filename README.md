# ClickPlanet

Monorepo for [clickplanet.lol](https://clickplanet.lol), a real-time multiplayer game where countries compete to own
tiles on a 3D globe, and for Country Clicker, a second game of short matches.

```
apps/
├── frontend/                 # ClickPlanet's page: React + Three.js, a Cloudflare Worker
├── backend/                  # ClickPlanet's Go API: one process, postgres and Redis
├── backoffice/               # the operator's page at backoffice.clickplanet.lol
├── mailroom/                 # the Worker that posts the players' email replies to the backend
├── countryclicker-frontend/  # Country Clicker's page
└── countryclicker-backend/   # Country Clicker's Go API
packages/        # the frontend code the two games share: globe, ui, net
proto/           # ClickPlanet's API contract, one package per bounded context
map/             # the boards: each map's geometry, copied into each app
quiz/            # the quiz bank, embedded in the backend
countryclicker/  # Country Clicker's contract and boards
docs/            # what the apps share
deploy/          # the local full stack, and the production box (deploy/vps)
```

Each app builds from its own directory, and its `CLAUDE.md` indexes its docs. The root [`CLAUDE.md`](CLAUDE.md)
indexes the shared docs.
