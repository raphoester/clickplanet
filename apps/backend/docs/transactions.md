# Transactions

- **A use case opens the transaction and calls its stores and its outbox inside it as it does outside**
  (`cpatomic.Transactioner.InTx`, `cpatomic.Outbox.Record`). Nothing in the use case names postgres, and no store holds
  the transaction. The module wires the same `db` into the transactioner, the outbox and the stores.
- **Recording an event is the use case's decision**, so a store never takes the event: it writes its rows and nothing
  else.

## The smallest transaction, and events for the rest

**A transaction holds only what must change together: one change, and the event that tells of it.** Everything that can
follow a moment later is eventually consistent: the use case records an event, and a subscriber makes the other change.
That is the default; strong atomicity needs a reason.

- **What must be atomic**: a change and its outbox record, so an event is never lost nor told of a change that did not
  happen; and the rows one rule reads together, where a reader that sees one without the other would be wrong (a shield
  spent from the hand and the placement that holds it until the map saves it: see [Placements](placements.md)).
- **What follows by an event**: a history or a ledger beside the change, a projection or a count, another concept of the
  same module, and always another module's state (see [The composite layer](composite-layer.md)). Ask: if this write
  lands a second later, or after a retry, does anybody see something wrong that matters? If not, it is not in the
  transaction.
- **Why**: a transaction holds a connection and its locks as long as it runs, and it couples what it holds. A failed
  write of a side table (a history, a counter) undoes the change the caller asked for, and the caller is told it failed.
- **The subscriber is idempotent**, since an event can come twice. An event a module hears from itself is fine.
- **Not all code follows this yet**: when you touch a use case whose transaction holds more than it must, move the rest
  behind an event.
- **A switch of the world's board is one large transaction, on purpose**: the era started on the new board, and the old
  board's rows replaced by the carried ones. A boot between the two would play the new board on the old ids, or the old
  board on the new ones (see [Boards and eras](boards-and-eras.md)).

## How a store reaches postgres

- **Only through `db.On(ctx)`.** A store holds a `cppg.Conn`, whose `On(ctx)` is the transaction `ctx` carries for this
  database, or the pool. `Conn` has no `ExecContext`, and `*cppg.Postgres` is not a `Querier`, so a store cannot run SQL
  without naming the context.
- **`InTx` joins the transaction `ctx` carries, or begins one.** So a store's own multi-statement write is atomic alone,
  and part of the use case's transaction inside one. There is no `BeginTx` outside `cppg`.
- **The transaction is keyed by the database**: a context that carries auth's transaction reaches scoring's pool as the
  pool.
- **`Outbox.Record` refuses outside a transaction** (`cppg.ErrNoTransaction`): an event is never kept apart from what it
  tells of.

## The one gap, and the rule that closes it

**A write on the outer context inside `InTx` runs outside the transaction**
(`TestAWriteOnTheOuterContextIsNotInTheTransaction` pins it). So the context the closure takes is always named `ctx`,
which hides the outer one. The ruleguard rule `transactionContext` (`tools/ruleguard/rules.go`) refuses any other name,
and revive's `unused-parameter` refuses a `ctx` the closure never uses.

## Tests

- **A use case's test takes `cpatomic.FakeTransactioner{}` and `&cpatomic.FakeOutbox{}`** (behind the `testing` tag).
  `Recorded()` is what committed: the fake drops what a failed closure recorded.
- **An in-memory store keeps what a failed closure wrote**, so a store's rollback is pinned once, on a real postgres, in
  `cpoutbox/transaction_test.go`.
