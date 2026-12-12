# Every action, on every page

- **Every action that changes something asks first** (`components/ConfirmAction`), then says what the server answered,
  or the refusal. A video's upload is the one exception. **A read asks nothing** (an inspection, a dry run, a list, a
  replay): `useAction` runs it on a click.
- **Steps the operator picks together ask one question that names each.** They run in order and stop at the first
  refused, saying what was done before it.
- **What nothing can undo counts first**: a revert stays disabled until its dry run, and the question quotes its count.
  A question whose action turns disabled under it is taken back.
- **A refusal is shown in plain words** (`wordsOf` in `refusal.ts`, and each section's `refusalOf`), never as a bare
  Connect code. `deadline_exceeded` says the call may have done part of its work.
- **A time the server quotes is shown in the operator's own time zone** (`localized`), so no refusal asks the operator
  to convert from UTC.
- **The long calls take `LONG_CALL_MS` (2 minutes)** instead of the transport's 10 s: a replay is megabytes, and some ops
  runs page through every player. **A revert is no long call**: the server answers at once and runs it in the
  background. The visible page reads the history every 2 s while a known revert waits or runs, retrying transient
  read failures. A lost submission reply triggers a history check because the server may have accepted the request.
  If a read fails before any pending job is known, Retry reads the history again. It never resubmits the request.
- **Every page takes its clients as a prop** (`clients.ts`, `CLIENTS` by default), so a test hands it `FakeAdmin`, which
  answers every method, records each request, and can refuse a method or hold its answer. The jsdom tests drive each
  action through its page.
