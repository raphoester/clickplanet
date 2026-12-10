# Deploy

**Country Clicker runs on ClickPlanet's box, as a second container beside it**, and each piece is a copy of
ClickPlanet's. The operator's steps (zones, DNS, token scope, registry, Worker) are in [`deploy/vps/README.md`](../../../deploy/vps/README.md#country-clicker).

- **Its service sits in the compose profile `countryclicker`**, so ClickPlanet's deploy neither pulls nor starts it:
  `deploy-countryclicker-backend.yml` does, on a push to `main` that touches this app or what it reads.
- **The two deploys never run at once**: the workflow shares ClickPlanet's concurrency group `deploy-backend`.
- **Its database is `countryclicker`, on ClickPlanet's postgres**, as the same user. The workflow creates it when it is
  missing; each module migrates its own schema at the boot.
- **Caddy's site `api.countryclicker.com` routes each service's path to the container, and nothing else**; its access
  log is `/var/log/caddy/countryclicker-access.log`. Logs are in journald, tag `cc-backend`
  ([logs and metrics](observability.md)).
- **The metrics poller is ClickPlanet's service**: a change to its script takes effect at ClickPlanet's next deploy, or
  with `docker compose up -d metrics-poller` on the box.
