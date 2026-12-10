# Configuration

`cpconfigs`, ClickPlanet's, reads one YAML file named by `-config`, then the environment.
`deploy/vps/countryclicker.yaml` is production's, `deploy/countryclicker.yaml` the local stack's.

- **A secret is an anchor, never a value**: `env://NAME` reads the variable `NAME`. `render-env.sh` renders production's
  anchors into `.env.countryclicker` from the Actions secrets.
- **CORS lets a browser keep a preflight's answer two hours** (`Access-Control-Max-Age: 7200`, Chrome's most), here and
  in Caddy. With none a browser keeps it five seconds: the first click after a pause waits for a preflight, the next goes
  at once and lands first, and the first is then out of reach.
- **A silent stream sends a heartbeat every 5 s** (`httpServer.streamHeartbeat`). ClickPlanet's 30 s only stays under
  Cloudflare's idle cut; a match lasts minutes, so a dead stream must show within seconds.
- **The rate limits are ClickPlanet's** (`cpratelimit`, by `cpconnect.NewRateLimitInterceptor`): a token bucket per
  caller's scope (its address over IPv4, its /64 over IPv6), read before the message is decoded. **They are wide
  enough that a player never meets them**: a classroom on one address arrives at once (`guests`), 60 pages read
  `ListRooms` every 3 s (`matches`), and `Click`'s bucket stops floods only, far above the click quota.
- **A refused call is `ResourceExhausted` with no detail.** The same code with a `ClickBudget` is a seat with no click
  left, and with a `FullRefusal` a room with no seat: the page tells the three apart by the detail.
- **Both games share one postgres.** Each module's pool is `maxOpenConns: 2`, `max_connections` is 100, and
  `cmd/api/deploy_test.go` fails when both games' pools plus 10 for psql pass it.
