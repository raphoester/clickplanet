# The ledger's archive

`planet.v1.AdminService/ArchiveLedger` moves the ledger's rows from before a map reset to R2, as gzipped JSON lines
under `planet/ledger-archive/`, and deletes them from postgres. A season's rows stop changing at the next reset: a
revert reaches only the events since the last one (see [A revert erases the takes it forgot](revert-erasure.md)).

## When to call it

- **Only once the gamemaster has kept the replay and the totals of every season before the reset**
  (`gamemaster.season_replays` and `gamemaster.season_totals`). Planet cannot check it: it does not know the seasons.
  After the archive, those two are the only record a season's replay and totals are read from.
- **It is refused until the ledger's head passed the reset** (FailedPrecondition), since the rewinds read the rows
  after the head. So 72 hours after the reset at the soonest.
- **`dry_run` first**: it answers the rows left and the rows already archived, and orders nothing.

## How it moves the rows

- **The call only keeps an order.** A runner looks every minute and moves one file after the other while rows are left
  before the highest order's position.
- **A file is written and kept before its rows are deleted.** Stopped anywhere, the runner goes on at the next run: a
  kept file is never written again, and a file not kept yet is written again from rows nothing touched.
- **The delete is paced** (10,000 positions, then 50 ms), so the map's flush never waits long.
- **The rows are written as postgres names their columns** (`to_jsonb`), so a line loads back into a table of the same
  shape:

  ```sql
  INSERT INTO ledger_events SELECT (jsonb_populate_record(NULL::ledger_events, line::jsonb)).* FROM lines;
  ```

  Load them into a local postgres, or read them with DuckDB's `read_json`. Never into production.

## What it costs the readers

- **A read of a window before an archived reset is refused** (`archives.ErrArchived`): `GetMapHistory`,
  `GetLedgerTotals` and a world replay whose blank map is before it. No read answers from a ledger with a hole in it.
  The current season's replay, the erasure and a revert all start at the last reset, so the guard never stops them.
- **progression's backfills read only the seasons left**. They never lower a count, and fill only an account not filled
  yet.

## Privacy

**A file keeps the account of each row as it was written.** An account deleted later is blanked in postgres, but not in
a file. Its id then names no one, since every module forgets it. The owner chose this over blanking every account in the
files or rewriting them at each deletion. The prefix is private: `media.clickplanet.lol` does not serve it.
