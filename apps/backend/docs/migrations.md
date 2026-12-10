# Migrations

**Each module keeps its migrations in `internal/<module>/internal/migrations`**: embedded golang-migrate pairs named
`<yyyymmddhhmmss>_<snake_case>.up.sql` and `.down.sql`, run at boot in the module's own schema (see
[Durability](durability.md#each-module-owns-its-schema)). **A new migration takes the current UTC time as its
version**, never a round guess like `120000`: two sessions on one day pick the same one.

## What golang-migrate does with them

**It keeps one number per schema: the newest version it ran.** At boot it runs every version after that number, in
order, and nothing before it. So:

- **A migration older than the newest that ran is skipped, with no error.** Two branches each add one, and the later
  version deploys first: production once never made `auth.recruitments` this way.
- **The version the database is at must still be in the code**, or the boot fails (`no migration found for version`).
  So an image older than the newest migration cannot be rolled back to.
- **Two files of one version and direction fail the boot** (`duplicate migration file`).
- **A name it cannot read is skipped, with no error.** A version with 13 digits reads as a much older one.
- **Never rename a migration that ran in production**: the database keeps its number.

## A column on a table of millions of rows

- **A constant default changes the catalog alone.** Postgres 11 and later write no row for
  `ADD COLUMN ... NOT NULL DEFAULT <constant>`. A `DROP DEFAULT` after it keeps the rows' value, and every later write
  must name the column.
- **A constraint added to such a table is `NOT VALID`** when the rows already hold a valid value. Otherwise a foreign
  key or a check scans the whole table under its lock at boot.
- **A backfill updates only the rows whose value differs from the default.** An `UPDATE` of every row rewrites the
  table.

## The check

`make check-migrations` (`cmd/migrationcheck`) refuses a bad name or version, two migrations on one version, and a
version with no `.up.sql`. With `BASE=<git revision>` it assumes a database that ran every migration of that revision,
and also refuses a new migration older than the newest one there (it would be skipped) and the newest one there gone
(the boot would fail). A module new or gone is not compared.

**It runs three times, each with the base that fits:**

- **pre-push**: `BASE=origin/main`, as last fetched.
- **`check backend` on a pull request**: `BASE=HEAD^1`, main as it is when the job runs.
- **`deploy backend`, before any image builds**: against the revision the box runs, read from the image's
  `org.opencontainers.image.revision` label over SSH. **This is the one that counts**: a pull request checked green can
  still merge after a newer migration deployed. When it fails, nothing is built or rolled.

**When it fails, give the new migration the current UTC time as its version.**

**It cannot see a skip that already happened**: it trusts that the database ran every migration of the base. Move a
migration skipped before the check existed to a new version, with `IF NOT EXISTS` where a database may hold what it
makes.
