# Logs and metrics

What happens in a room is a log line, and what the process holds is a number. Both are ClickPlanet's patterns, copied:
its `log_*` and `prom_*` decorators (see [its composite layer](../../backend/docs/composite-layer.md)), its antibot
observer (`apps/backend/internal/antibot/internal/observer`), `cpprom` and the bootstrap's `mountMetrics`.

**No use case and no room logs or counts by itself.** A call is logged or counted by a decorator around it. What the
tick does with no call (a match starts at its countdown's end, ends, a room goes) is told to an observer.

## Where each line comes from

| Piece | What it wraps | Does |
|---|---|---|
| `rooms.Executor` | every call a guest makes to the rooms; `*rooms.Rooms` is the one behind | the interface the two below decorate |
| `rooms/log_rooms` | `rooms.Executor` | logs the calls that change a room |
| `rooms/prom_rooms` | `rooms.Executor` | counts the clicks |
| `rooms/log_keep` | `rooms.Store` | logs each keep with its time |
| `rooms/prom_keep` | `rooms.Store` | measures each keep |
| `observer` | `rooms.Observer`, a struct of functions as ClickPlanet's `guard.Observer`; one left empty hears nothing | logs and counts what the rooms tell |
| `cpconnect.CountRefusals` | a rate limiter | counts the calls it refuses |

`matches/module.go` stacks them: `log_rooms.New(prom_rooms.New(rooms, metrics), logger)` is the controller's `Rooms`,
`log_keep.New(prom_keep.New(store, metrics), logger)` is the rooms' store. A decorator embeds what it wraps, so a call
it does not log or count passes through as it is.

## Logs

On the box: `journalctl CONTAINER_TAG=cc-backend`. To follow one room, grep its id: every line below carries
`room=<id>`, the id the page has in its link. A guest is its guest id, never its token.

| Line | Level | From | Carries |
|---|---|---|---|
| `room opened` | Info | observer | `room`, `guest` (its first owner), `board`, `size` |
| `a guest has a seat by Play` | Info | `log_rooms` | `guest`, `flag`, `room`: a new room, one that waited, or the one the guest was in already |
| `a guest joined a room` | Info | `log_rooms` | `room` (asked), `guest`, `flag`, `seatedIn` (another room when the guest plays there) |
| `a guest asked for a rematch` | Info | `log_rooms` | `room`, `guest`, `seatedIn` |
| `a guest left a room` | Info | `log_rooms` | `room`, `guest` |
| `a room's owner kicked a guest` | Info | `log_rooms` | `room`, `owner`, `guest` |
| `a room's owner stopped its countdown`, `restarted its countdown`, `started its match now`, `changed its settings` | Info | `log_rooms` | `room`, `owner`; `bots`; `length`, `seats`, `seatsPerNation`, `size` |
| `match started` | Info | observer | `room`, `match`, `board`, `humans`, `bots`, `rematch` |
| `match ended` | Info | observer | `room`, `match`, `reason` (`time_up`, `last_standing`), `played` (how long it played), `humans` |
| `room closed` | Info | observer | `room`: the store no longer keeps it |
| `kept the rooms` | Debug | `log_keep` | `took`, `matches`, `gone`, `guests` (rooms whose guests it wrote) |
| `failed to keep the rooms, retrying next time` | Error | `log_keep` | the same, and `error` |
| `cut off match listeners that fell behind` | Warn | observer | `listeners`, `backlog`; at most one line a second |
| `refused ...` (to seat a guest by Play, to seat a guest in a room, a rematch, to take a guest out of a room, to kick a guest, to stop or restart a countdown, to start a match now, a room's settings) | Warn | `log_rooms` | what the call carried, and `error`: why |

Not logged: `Click` and the charges (counted, and each is an access-log line of Caddy's), `ChangeFlag`, the reads
(`ListRooms`, `GetCurrentMatch`) and the stream's opening. A keep runs every 2 s while a room changes, so `kept the
rooms` is at Debug.

## Metrics

`GET /metrics` on the API's listener (`httpServer.bindAddress`), as ClickPlanet serves its own: one registry a
process, handed to each module as `props.Metrics`. There is no YAML key for it, as in ClickPlanet. The counters start
again from 0 at each boot.

| Series | Kind | Means |
|---|---|---|
| `rooms{phase}` | gauge | rooms held, by the phase of each one's match: `countdown`, `playing`, `ended` (a result still shown). Read at each scrape (`Rooms.Census`). |
| `room_listeners` | gauge | streams listening to a room |
| `room_listeners_cut_total` | counter | streams dropped for falling 512 events behind |
| `rooms_opened_total`, `rooms_closed_total` | counter | rooms Play made, rooms that went |
| `matches_started_total{kind}` | counter | `first` or `rematch` |
| `matches_ended_total{reason}` | counter | `time_up` or `last_standing` |
| `rooms_keep_seconds{outcome}` | histogram | a keep's time in postgres, `kept` or `failed` |
| `clicks_total{outcome}` | counter | clicks that reached a room: `accepted`, `throttled` (the seat's stock is empty), `refused` (any other reason) |
| `rate_limit_refusals_total{limiter}` | counter | calls a rate limiter refused before they reached a room: `guests`, `rooms`, `clicks`, `chat_messages`, `chat_reports`, `chat_history` |

A click the `clicks` limiter refuses is in `rate_limit_refusals_total` only: it never reaches `clicks_total`.

**Not public.** Caddy's site for `api.countryclicker.com` lists each service's path and answers 404 for the rest, so
`/metrics` is reachable only inside the box's docker network. `cmd/api/deploy_test.go` fails when the site names
`metrics` or routes anything wider than one service.

**Kept by ClickPlanet's poller.** `cp-metrics-poller` (`deploy/vps/docker-compose.yaml`) scrapes
`countryclicker:8080/metrics` every 5 minutes beside ClickPlanet's, into `/history/metrics-countryclicker-<day>.prom`,
kept 14 days. Its filter names the series above: add a new series' prefix to it, or the poller drops it (the same test
checks the ones above). How to read the files: [the box's README](../../../deploy/vps/README.md), "cp-metrics-poller".

```bash
docker compose exec countryclicker wget -qO- localhost:8080/metrics | grep -E '^(rooms|room_|matches_|clicks_|rate_)'
docker compose exec -T metrics-poller sh -c 'tail -40 /history/metrics-countryclicker-$(date -u +%Y-%m-%d).prom'
```
