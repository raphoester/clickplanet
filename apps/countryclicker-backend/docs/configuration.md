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
| `httpServer.streamHeartbeat` | how often a silent stream sends a heartbeat (5 s). ClickPlanet's 30 s only stays under Cloudflare's idle cut; a match lasts minutes, so a dead stream must show within seconds. |
| `httpServer.startupTimeout` | how long the modules may take to build (connect, migrate). |
| `guests.database` | the `guests` schema of the database `countryclicker`. |
| `matches.database` | the `matches` schema of the same database. |
| `funnel.database` | the `funnel` schema of the same database. |
| `chat.database` | the `chat` schema of the same database. |
| `chat.storage.historySize` | the newest messages a room shows (200). |
| `chat.storage.retention` | how long a message is kept with its sender's address (720h), then pruned. |
| `chat.storage.pruneInterval` | how often the prune runs (1h). |
| `chat.rateLimiter` | `SendMessage`'s bucket per caller's scope: `perSecond` 0.33, `burst` 5, ClickPlanet's. |
| `guests.rateLimiter` | `CreateGuest`'s and `SetName`'s one bucket per caller's scope: `perSecond` 0.2, `burst` 30 (the defaults). A classroom on one address arrives at once; then one more every 5 s. `GetGuest` has no limit: every page load makes one. |
| `matches.rateLimiter` | one bucket per caller's scope for `Play`, `JoinRoom`, `ListRooms` and `ChangeSettings`: `perSecond` 20, `burst` 100 (the defaults). The page reads `ListRooms` every 3 s, so 60 open pages on one address stay under it. |
| `matches.clickLimiter` | `Click`'s bucket per caller's scope: `perSecond` 100, `burst` 1000 (the defaults). A stop for floods only, far above [the click quota](matches.md#the-click-quota) (a nation refills 2 clicks a second, a seat holds 45): 30 seats on one address never meet it. |
| `matches.maxRooms` | the most matches held at once (default 200). Past it, Play answers `ResourceExhausted`. |

The rate limits are ClickPlanet's (`cpratelimit`, mounted by `cpconnect.NewRateLimitInterceptor` as its `auth` module
does): a token bucket per caller's scope (its address over IPv4, its /64 over IPv6), read before the message is decoded.
A refused call answers `ResourceExhausted`. The page reads that code as "no clicks left" on `Click` and "full" on `Play`,
so the buckets are wide enough that a player never meets them.

A refused call is counted in `rate_limit_refusals_total{limiter}` (see [Logs and metrics](observability.md)). The
metrics have no key: `/metrics` is always on `httpServer.bindAddress`, as in ClickPlanet.

Each module's pool is `maxOpenConns: 2`. Both games share one postgres: `deploy/vps/docker-compose.yaml` sets
`max_connections=100`, and `cmd/api/deploy_test.go` fails when both games' pools plus 10 for psql pass it.
