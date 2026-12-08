# Every action, on every page

- **Every action that changes something asks first** (`components/ConfirmAction`), but a video's upload (see
  [Videos](videos.md)): the button opens a question with "Yes, …" and Cancel, and only Yes calls the server. Then it
  says what the server answered ("Muted until …"), or the refusal. **Steps the operator picks together ask one
  question that names each** (a report's verdict: "Remove the message, mute Ana for 1 day and close this report as
  Acted?"), run in order, and stop at the first refused, saying what was done before it. **A read asks nothing**
  (inspect, a dry run, a list, a replay): `useAction` runs it on a click and holds its answer, as `useCall` does on
  mount.
- **What can be undone by nothing counts first**: a revert stays disabled until its dry run, and the question
  quotes it ("Give back the 120 tiles Ana holds?"). **A question whose action turns disabled under it is taken back**
  (`ConfirmAction` with `disabled`).
- **The refusals in plain words** (`wordsOf` in `refusal.ts`, and each section's `refusalOf` over it, which says
  what its `not_found`, `failed_precondition`, `unimplemented` and `unavailable` mean): `not_found` is a message, a
  report or a note no longer kept, or no ban left to lift; `unimplemented` is the antibot off (no ban, unban, warning or
  inspection) or the Discord pings off; `failed_precondition` is a bucket off or a file not in it, a warning while the
  bans are not enforced, a note with no address or a player with no verified address; an approval's or an open's of a
  flag submission is quoted (decided already, a name another flag took); `unavailable` is an answer or a letter whose mail did not go;
  `invalid_argument` quotes the server (an unknown country, a grant of nothing); `deadline_exceeded` says the call may have done part
  of its work; a session that ended says to sign in again. **A time the server quotes is in the operator's own time**
  (`localized`): each UTC stamp (`2026-11-28T15:00:00Z`) and each time of day in UTC (`21:00 UTC`, on the day of the
  first stamp), so no refusal asks the operator to convert.
- **The long calls take `LONG_CALL_MS`** (`api.ts`, 2 minutes) instead of the transport's 10s: a revert is
  paced on the server, a replay is MBs, and the two ops runs page through every player.
- **Every page takes its clients** (`clients.ts`: `AlertsAdmin`, `AntibotAdmin`, `BonusesAdmin`, `ChatAdmin`, `PlanetAdmin`, `PlayerAdmin`,
  `ProgressionAdmin`, `GamemasterAdmin`, `MissionsAdmin`, `QuizzesAdmin`, `CoinsAdmin`, `SupportAdmin`, `ClipsAdmin`, `PromoAdmin`,
  `PublishingAdmin`, `VandalsquadAdmin`, `FlagsAdmin`, defaulting to `CLIENTS`), so a test hands it `FakeAdmin` (`fakeAdmin.ts`), which answers every method, records
  each request (`askedFor`), can refuse a method with a code, and can hold its answers until released (`hold`). The jsdom tests drive each action through its
  page.
