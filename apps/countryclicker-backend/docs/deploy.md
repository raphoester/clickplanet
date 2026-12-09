# Deploy

Country Clicker runs on ClickPlanet's box, as a second process beside it. Each piece is a copy of ClickPlanet's.

- **Image**: `ghcr.io/raphoester/countryclicker-backend`, built from `Dockerfile` by
  `.github/workflows/deploy-countryclicker-backend.yml` on a push to `main` that touches this app, `countryclicker/`, its
  YAML, the compose file, the Caddyfile or the workflow. CI is `check-countryclicker-backend.yml`.
- **Container**: the service `countryclicker` (`cc-backend`) in `deploy/vps/docker-compose.yaml`, in the profile
  `countryclicker`, so ClickPlanet's deploy neither pulls nor starts it. Logs: journald, tag `cc-backend`
  ([what each line says](observability.md)).
- **Metrics**: `/metrics` on the container's port, which Caddy does not route. ClickPlanet's `cp-metrics-poller` scrapes
  it into `/history/metrics-countryclicker-<day>.prom`. The poller is ClickPlanet's service: a change to its script
  takes effect at ClickPlanet's next deploy, or with `docker compose up -d metrics-poller` on the box.
- **Database**: `countryclicker`, on ClickPlanet's postgres, as the same user. The workflow creates it when it is
  missing; each module migrates its own schema (`guests`, `matches`, `funnel`) at boot.
- **Caddy**: the site `api.countryclicker.com` in `deploy/vps/caddy/Caddyfile`, routing `/guests.v1.GuestService/*`,
  `/matches.v1.MatchService/*` and `/funnel.v1.FunnelService/*` to `countryclicker:8080`. Its access log is
  `/var/log/caddy/countryclicker-access.log`.
- **Order**: the workflow shares ClickPlanet's concurrency group `deploy-backend`, so the two deploys never run at once.

The operator's steps (zones, DNS, token scope, registry, Worker) are in `deploy/vps/README.md`, section 18.
