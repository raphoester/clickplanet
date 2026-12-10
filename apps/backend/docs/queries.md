# Reads are queries

**A read endpoint does not go through the write model.** Domain types are built for the rules a write checks, and a
read that reuses them forces public fields onto them for its own sake. So a read is a query of its own. A command may
still answer a small struct (`SetName`, `IntroducePlayer`); the rule is for what only reads.

## How a query is built

- **One package per read, under the handler that serves it**: `<controller>/<procedure>_handler/<read>_query/`, with
  `query_postgres.go` and its `PostgresQuery` (or `query_memory.go` and `MemoryQuery` for a read of memory). There is no
  `queries/` directory: a query has one caller, so it sits with it.
- **SQL answers the wire's message.** Ordering, windows, counts, `COALESCE`, `json_agg` and lateral joins are in SQL; Go
  only decodes, checks and stitches in what SQL cannot reach.
- **What SQL cannot read is a port in the wire's terms**, implemented by an adapter in a subpackage
  (`messages_query/rpc_player_authors` answers `*player.v1.Player`). **A name the page can compose is not a port at
  all**: the chat's history and scoring's boards answer account ids, and the page reads the names (`GetNameplates`).
- **The adapter is the only bridge to the domain.** A game rule is reached through a port, never written again in SQL:
  progression's titles go through a `Titles` port implemented by the in-process titles catalog, and the level's scale
  the same way. Never a threshold in SQL.
- **A query imports no domain package.** A small display rule that a command also applies is written again in the
  query's SQL (a guest's name, a guest showing no badge), and each side has its own tests.
- **Independent parts run at once** (`errgroup`).
- **The handler only maps**: the caller off the context, the query, the header.
- **A query reads the write side's tables, so its tests seed through the real stores** and check the proto it answers. A
  store's own contract suite covers only what the write side reads back.

## Constraints

- **Strict at the boundary: a stored value the wire cannot carry is an error, never a default**
  (`history_query.ErrUnknownReaction`, `me_query.ErrUnknownProvider`). So a rollback past a new reaction, kind, colour or
  provider refuses the read until those rows are gone. A title id the catalog no longer has is the exception: the
  catalog drops it from what is shown, and the reconciliation revokes it.
- **Every rule written twice has a parity test**, which runs the same stored rows through both copies and asks for the
  same answer (`history_query/parity_test.go`, `me_query/parity_test.go`, `accounts_query/parity_test.go`, …). A rule no
  parity test covers can drift.

## The domain has no exported fields

- **A domain value is built by a constructor, read through nouns, and changed through builders that answer a copy**
  (`NewStats`, `Stats.TilesTaken()`, `Stats.WithTake`). A config block keeps its exported fields, since koanf fills it.
- **A value with no getter is read through a snapshot**: `messages.Snapshot` is a plain struct that mirrors a `Message`.
  `Snapshot.Restore()` is the one way to build a message and the one place its invariant is checked;
  `Message.TakeSnapshot()` is the one way to read one, for the stores, the wire and the tests. What a message does is a
  method on it, so a use case tells it and never asks it. Only `Message` and `Record` follow this so far.
- **A test that must build a value by hand uses a constructor behind the `testing` tag** (`messages.Restored`,
  `reactions.CountOf`).
- **A value a browser holds keeps its format.** `aes_flow_sealer` seals a flow and a challenge through structs of its own
  whose keys are the old exported fields, and `format_test.go` opens a cookie sealed in that JSON.
