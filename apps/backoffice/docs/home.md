# The home page

`src/home/`, the page the backoffice opens on: how the game is doing now and over the last hours.

- **The backend sends what happened and what is, never a chart.** The page counts, charts and draws on its own side from
  raw reads (`GetLedger`, `GetTerritories`, `GetRoster`, the open reports and notes), so a new view of the game needs no
  new endpoint. Each read fails alone.
- **A refresh reads only the ledger's new changes, not the whole span again** (`sinceOf`, `caughtUp` in `ledger.ts`).
  On 2026-10-25 a tab left open read 24 hours every minute, 7 to 8 s each on the 1 GB droplet, until the backend swapped
  and clicks took 300 to 600 ms for a quarter of an hour. The backend's pages bound what one call holds; this bounds how
  often the page asks.
  - A refresh reads from a minute before the end of the last read (`SETTLE_MS`), since a change reaches postgres a flush
    after it happened, later when a flush fails.
  - The next read starts `REFRESH_MS` (a minute) after the last one ended: never while one runs, and never while the tab
    is hidden.
  - A new span, or a pause longer than the span, reads the span whole.
- **It reads every page of `GetLedger`, one after the other**, each with `LONG_CALL_MS` (see the backend's
  [`GetLedger`](../../backend/docs/admin.md#getledger)).
- **A read that finds the world on another board reads the span whole again**: `GetLedger` answers the board the world
  plays alone, so what was kept holds another board's tile ids. Three reads in a row that each meet a switch give up and
  say so. A board the page does not carry is said where the heatmap would be; the counts, the charts and the countries
  still show.
- **The last answer stays shown, dimmed, while the next is read**, so a refresh never empties the page.
- **Two charts of one series each, never one chart with two scales.** The slot still filling is a hollow dot off the
  line, since its count is short.
- **A player is told apart by `by`, which the page compares and never reads**: an account on every address, or an
  address with no account.

## Not built yet

- HTTP requests. The clicks come from the ledger, which keeps 72 hours and survives a restart; the backend's request
  counters are in-process, and the metrics poller's history is files on the server.
