# Configuration

`cpconfigs` (a copy of ClickPlanet's) reads one YAML file, named by `-config`, then the environment. A value
`env://NAME` reads the variable `NAME`: the secrets are anchors, never values in the file.

- `deploy/vps/countryclicker.yaml` is production's. `render-env.sh` renders each of its anchors into
  `.env.countryclicker` from the Actions secrets, beside ClickPlanet's `.env`.
- `deploy/countryclicker.yaml` is the local stack's (`deploy/docker-compose.yaml`).

| Key | Meaning |
|---|---|
| `httpServer.bindAddress` | where the API listens: `0.0.0.0:8080` in its container. |
| `httpServer.allowedOrigins` | the page's origins: `countryclicker.com`, `countryclicker.lol` and their `www`. CORS names the caller's origin when it is one of them. Caddy does the same in front. |
| `httpServer.streamHeartbeat` | how often a silent stream sends a heartbeat (30 s), under Cloudflare's idle cut. |
| `httpServer.startupTimeout` | how long the modules may take to build (connect, migrate). |
| `guests.database` | the `guests` schema of the database `countryclicker`. |
| `matches.database` | the `matches` schema of the same database. |
| `funnel.database` | the `funnel` schema of the same database. |
| `chat.database` | the `chat` schema of the same database. |
| `chat.storage.historySize` | the newest messages a room shows (200). |
| `chat.storage.retention` | how long a message is kept with its sender's address (720h), then pruned. |
| `chat.storage.pruneInterval` | how often the prune runs (1h). |
| `chat.rateLimiter` | `SendMessage`'s bucket per caller's scope: `perSecond` 0.33, `burst` 5, ClickPlanet's. |
| `matches.board` | the board every match plays. Default `small`, the only one. |
| `matches.maxRooms` | the most matches held at once (default 200). Past it, Play answers `ResourceExhausted`. |

Each module's pool is `maxOpenConns: 2`. Both games share one postgres: `deploy/vps/docker-compose.yaml` sets
`max_connections=100`, and `cmd/api/deploy_test.go` fails when both games' pools plus 10 for psql pass it.
