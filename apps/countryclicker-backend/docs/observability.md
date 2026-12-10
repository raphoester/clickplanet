# Logs and metrics

**No use case and no room logs or counts by itself.** ClickPlanet's pattern, copied (see its
[composite layer](../../backend/docs/composite-layer.md)): a call is logged or counted by a `log_*` or `prom_*`
decorator around `rooms.Executor` or `rooms.Store`, stacked in `matches/module.go`. What the tick does with no call (a
match starts, ends, a room goes) is told to an observer, a struct of functions as ClickPlanet's antibot observer.

- **Every line of a room carries `room=<id>`**, the id the page has in its link. A guest is its guest id, never its
  token. To follow one room on the box: `journalctl CONTAINER_TAG=cc-backend | grep room=<id>`.
- **`Click` and the charges are counted, not logged**: each is a line of Caddy's access log already. The reads, the
  stream's opening and `ChangeFlag` are not logged either.
- **A keep is logged at Debug**: it runs every 2 s while a room changes. A failed keep is an Error.

## Metrics

- **`/metrics` is on the API's listener, with no YAML key**, as in ClickPlanet. The counters start from 0 at each boot.
- **Not public**: Caddy's site routes each service's path and answers 404 for the rest, so `/metrics` is reached only
  inside the box's docker network. `cmd/api/deploy_test.go` fails when the site names `metrics` or routes anything
  wider than one service.
- **ClickPlanet's `cp-metrics-poller` keeps them**, every 5 minutes into `/history/metrics-countryclicker-<day>.prom`.
  **Its filter names each series' prefix: add a new series' prefix to it, or the poller drops it.** The same test
  checks the prefixes. How to read the files: [the box's README](../../../deploy/vps/README.md), "cp-metrics-poller".

```bash
docker compose exec countryclicker wget -qO- localhost:8080/metrics | grep -E '^(rooms|room_|matches_|clicks_|rate_)'
docker compose exec -T metrics-poller sh -c 'tail -40 /history/metrics-countryclicker-$(date -u +%Y-%m-%d).prom'
```
