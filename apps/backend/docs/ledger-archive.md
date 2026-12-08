# The ledger's archive

The ledger keeps every act of every season in `planet.ledger_events`. A season's rows stop changing at the next map
reset: a revert reaches only the events since the last reset (see [A revert erases the takes it
forgot](revert-erasure.md)). Once the gamemaster has kept that season's replay and totals, no regular read uses its rows
again. `ArchiveLedger` moves them to R2 and deletes them from postgres. Built 2026-11-30.

## What reads a season's rows, and what replaces them

| Reader | Before | After the archive |
| --- | --- | --- |
| `GetSeasonReplay` | snapshot on R2 since #1015 | unchanged |
| `GetSeasonTotals` | planet's `GetLedgerTotals`, once per process | `gamemaster.season_totals`, kept once after the next reset ([The gamemaster](gamemaster.md)) |
| Revert, the erasure, the live map's rewinds | the current season only | unchanged |
| The holder card, a province's fortify | the current map only (`map` column) | unchanged |
| `GetLedger`, `GetRecentMapHistory` | from the ledger's head (72 h) | unchanged |
| `GetMapHistory`, `GetLedgerTotals` | any window | a window from before an archived reset is refused (below) |
| progression's `BackfillDaysPlayed` | every season | the seasons left; it never lowers a count |
| progression's `BackfillTakesByCountry` | every season | the seasons left; it fills only an account not filled yet |
| An investigation | psql | the files, loaded back (below) |

## The call

`planet.v1.AdminService/ArchiveLedger{reset_id, dry_run}` (`order_archive_usecase`, `log_order_archive`):

- `reset_id` names a reset as the gamemaster asked it, `season-2`. The rows go up to the first position that reset's map
  kept (`postgres_ledger_positions.From` of its time: a minute early, so the few rows of the last minute before it stay).
- **Refused while the ledger's head has not passed that position** (`archives.ErrTooRecent`, FailedPrecondition): the
  rewinds read the rows after the head. So a reset can be archived 72 h after it at the soonest.
- NotFound for a reset never applied (`resets.ErrUnknown`); FailedPrecondition when `ledgerArchive.enabled` is off.
- It answers at once: `before` (that position), `left` (the rows before it still in postgres) and `archived` (those in
  files already). `dry_run` answers the same and orders nothing.
- **Call it only once the gamemaster has kept the replay parts and the totals of every season before the reset**:
  `gamemaster.season_replays` holds the season and its finale, and `gamemaster.season_totals` holds the season. Planet
  cannot check this, because it does not know the seasons.

The order is kept in `planet.ledger_archive_orders` (one per reset, the first kept stays). The rows to move are the ones
before the highest order.

## The runner

`planet-ledger-archive` (`archive_ledger_usecase`, `log_archive_ledger`) looks every minute, then moves one file after
the other while rows are left:

1. It takes the first row left before the bound.
2. If no file kept holds that position, it writes the next span: 200,000 positions at most
   (`archives.Next`), never past the bound. The rows are written as postgres names their columns (`to_jsonb`), one
   JSON object a line, gzipped, under `planet/ledger-archive/<from>-<before>.jsonl.gz`, with 12-digit positions so the
   keys sort. Then it keeps the file in `planet.ledger_archive_files` (span, key, rows).
3. It deletes the span's rows 10,000 positions at a time, with 50 ms between two deletes, so the map's flush never
   waits long.

Stopped anywhere, it goes on at the next run. A file kept is deleted and never written again. A file not kept yet is
written again from rows that were not touched. Each file is logged at Warn: `moved ledger rows to R2`.

The prefix is private, like the season replays: `media.clickplanet.lol` does not serve it (Cloudflare serves
`/promo/*` and the flags' pictures alone). **A file keeps the account of each row as it was written.** An account
deleted later is blanked in postgres (`AnonymizeTakes`), but not in a file. Its id then names no one, since every
module forgets it. The owner chose this on 2026-11-30, over blanking every account in the files or rewriting them at
each deletion.

## The guard

`archives/postgres_archived.Before` is the time of the last reset ordered. `world_replay.Plan` refuses a map whose blank
map is before it, and `totals_query` refuses a window that starts before it (`archives.ErrArchived`, FailedPrecondition
on `GetMapHistory` and `GetLedgerTotals`). So no read answers from a ledger with a hole in it. A replay of the current
season, the erasure and a revert all start at the last reset, so the guard never stops them.

## Reading a file back

A line loads back into a table of the same shape:

```sql
INSERT INTO ledger_events SELECT (jsonb_populate_record(NULL::ledger_events, line::jsonb)).* FROM lines;
```

`postgres_archive_store`'s test dumps rows with an account, a payload and `forgotten`, deletes them, loads the lines
back, and finds the same rows. For an investigation, load the files into a local postgres (or read the lines with
DuckDB's `read_json`), never into production.

## Tests

- `archives_test`: a file's span, and an order refused until the head passes the reset.
- `order_archive_usecase`: the order and its counts, the dry run, the refusals.
- `archive_ledger_usecase`: every row before the bound moves a file at a time and none after it, a file kept before a
  stop is deleted without being written again, a failed write keeps every row.
- `postgres_archive_store`: the dump loads back as it was, and the counts, the bound and the file that holds a position.
- `s3_archive_bucket`: the gzipped lines under a key that sorts.
- `world_replay` and `totals_query`: the guard.
