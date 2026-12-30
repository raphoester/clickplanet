# `src/backends/`: the contracts and the transport

**One contract per bounded context of the backend.** What every context needs and none
owns (`retrying`, `retryingAtOnce`, `NO_TIMEOUT`, `openStream`) is `transport.ts` in `packages/net`, which Country
Clicker's page runs too. It is generic over the message and knows nothing of what it carries, so each context keeps
its own mapping. `planetBackend.ts` is production, `fakeBackend.ts` development, and `main.tsx` wires one.

`gameClients` shares a Connect transport across services that use the same request options. `clientTransport`
defines the five policies. Standard calls allow GET for safe reads. POST-only calls, credentialed authentication,
flag revalidation and page-exit requests each have their own transport. Smaller entry points such as Home import
just the service factories they use.

## The streams

- **One stream per API, carrying an envelope.** Each stream sends one `oneof`. A context unwraps the cases it knows and
  returns `undefined` for the rest: heartbeats, and any case this build does not know, which reads as an unset `oneof`.
  So the backend adds an event with no second stream and without breaking a deployed page.
- **A heartbeat every 30 s keeps a quiet stream alive.** Cloudflare cuts a silent response after about 125 s with a 524
  (measured). `openStream` resets its backoff on any message, heartbeats included.
- **A stream is a one-shot async iterable, and Connect has no reconnect.** It ends on a dropped connection, a restart
  or a proxy timeout, so `openStream` reopens it with a capped exponential backoff. The backoff resets on a message, not
  on connect: a connection is known to work only once something came down it. The planet stream is the only source of
  live changes: a drop not retried freezes the globe until a reload.
- **A message the handler throws on is dropped, and the stream stays.** Each reconnect sends the same message again, so
  a reconnect only loops on it: a new `EntryKind` once made every tab opened before the deploy reconnect every 500 ms.
- **Each attempt's signal is aborted when its loop ends.** connect-es drops `return()` from a stream's iterator, so
  leaving the `for await` on an error leaves the fetch open, and the server's heartbeats keep it alive.
  Only the current attempt can deliver messages, including those buffered before cancellation. One timer watches
  for silence while connected and schedules the next attempt during backoff.
- **A reopened stream has a gap, and nothing replays it.** `openStream` calls `onResumed` on the first message of a
  connection after an earlier live one. The chat reads its history again; the planet reads again what is older than the
  opening (see [The counts are the server's](counts.md)), and `GetBudget` and `GetChargeRules`, since a `rulesChanged`
  may have fallen in the gap. The roster and the board need nothing: each connection starts with the whole of it.
- **A silent stream is reopened after 60 s** (`SILENCE_LIMIT_MS`, two heartbeats): a socket killed while the page slept
  can look open forever. A server heartbeat slower than 30 s would trip it.
- **The page coming back is a wake** (`visibilitychange` to visible, `resume`, `pageshow`, `online`): it connects at
  once rather than wait out the backoff.
- **`NO_TIMEOUT` is load-bearing.** The clients are built with `timeoutMs: 10_000`, and connect-web applies it to a
  stream as to a unary call: a stream called without `timeoutMs: NO_TIMEOUT` dies ten seconds in and reconnects
  forever.
- **A guest page holds seven streams.** Fine on HTTP/2 in production. Locally, on plain HTTP/1.1, they fill Chrome's
  six connections to a host, and every unary call waits.
- **The planet stream carries the token held, never a mint** (`heldIdentity()`): watching the planet is not worth a
  Turnstile check. The server reads the token only as the stream opens, so `followSession` reopens the stream when a
  call the server accepted went out under another token: the first click of a page, the first after a sign-in or a
  sign-out, and the hourly re-mint (telling them apart would mean reading the token, which is the server's business).
  A refused call reopens nothing.

## Reads

- **Two transport options are load-bearing, and both default to `false`**: `useBinaryFormat` (without it the map's
  bytes travel as base64 in JSON, a third bigger) and `useHttpGet` (without it the reads are POSTs, which no cache
  serves).
- **Each owner is a two-byte index into the batch's code table.** A live read indexes the protobuf bytes directly,
  using a little-endian `DataView` because the first byte can be unaligned. The first tile is `startTileId`.
  Replays materialize their opening as maps because they need to iterate and retain it.
- **Live range reads opt in to `denseShields`.** One unsigned byte per tile gives its shield count. An empty field
  selects the legacy list, including on an older server or a nearly empty range. An array with a different tile
  count from the owner array fails the read before the first change is applied. See
  [the server's map read](../../backend/docs/map-version.md#the-map-read-getmap).
- **Eight `GetMap` reads are open at a time** (`MAP_READS_IN_FLIGHT`). One after the other, the batches and their CORS
  preflights were 4.7 s of a 9.6 s load on Fast 4G; eight at a time, 0.7 s. A batch sets only its own tiles, so they
  land in any order. A batch that fails after its retries stops the others.
- **A read's end is inclusive, and no read starts at 0 or ends past the board's last tile**: the backend's antibot
  takes such a read for a bot's walk (its `scraper`, in [antibot.md](../../backend/docs/antibot.md)).
- **A read is retried while the server cannot be reached or does not answer in time**, never when the server chose its
  answer: eight tries, the second at once (a dead pooled connection), then 1, 2, 4 and 8 s, about 30 s, so a phone in a
  tunnel does not fail the map. A 2 s timeout with no retry once failed the whole globe on one slow batch.
- **A failed fetch is `unknown`, not `unavailable`**: connect-web wraps the fetch's `TypeError` as the cause. `outcomeOf`
  in `packages/net` tells "cannot be reached" from an `unknown` the server sent. Until this was known, no dropped
  connection was ever retried.

## A click

- **Five tries with no wait, and never again after a timeout** (`retryingAtOnce`): a click may have landed, and costs a
  click and maybe a charge. It is rolled back, and the stream's echo paints it again if it did land.
- **Each refusal is its own error class**, declared beside the contracts, so `globe.ts` never sees a Connect code. Each
  asks the player for something else: ease off (the meter shakes), wait for the ban's end, turn the VPN off, reload, take
  a tile next to your land. A detail (`BanRefusal`, `FrozenRefusal`, `ReachRefusal`) tells apart the
  refusals that share a code. Everything else is a transport fault and goes to the console.
- **A bomb or a shield refused for a ban stays in hand**: the server spent nothing.

## The click budget

- **The count is the server's and nothing else's.** A bucket kept here would drift within seconds: it cannot see the
  clicks the same address makes from another tab, and its idea of when a click was spent is a round trip late.
- **Nothing polls for it.** The server sends a reading and its policy (`tokens`, `capacity`, `refill_per_second`), and
  `tokensAt` replays the refill between two readings. Every click answer anchors it again, so the error never adds up.
  The refusal's detail is the reading that matters most. `GetBudget` is read again on `rulesChanged` and after a gap:
  the server can change the whole game's refill at once.
- **`GetBudget` carries the token held, never a mint**: without it the server reads the bucket of an address with no
  account, always full, and the next click contradicts it.
- **The counter only ever under-promises**: it takes off the clicks in flight (`withInFlight`, in `packages/ui`). A
  counter that says 1 and is refused is a bug the player sees.
- **The globe sends no click the counter cannot pay** (`canClick`): it paints nothing, plays the refusal and shakes the
  meter. A painted tile that flips back looks exactly like an enemy's retake: a player on a train read 25 refusals as a
  bot retaking Antarctica. The cost is the click a counter at 0 would have won when a click in flight fails. With no
  reading, nothing is held.
- **One bank, whose size never moves.** The more of the map a country holds, the slower its players refill. The server
  sets the pace at each click from the country clicked for, so a change of flag moves nothing on the meter until the
  next click.
- **A server that reports nothing leaves the counter hidden**, never a made-up allowance.

## A frozen map

- **Planet says when the map takes no play, since planet is what refuses it** (`ClickBudget.frozen`, from `GetBudget`).
  A rule set taking over sends `rulesChanged`, so an open tab reads the freeze and its end within a second.
- **The mood is decided in one place** (`moodOf` in `domain/mood.ts`): frozen wins over a battle, since planet takes no
  play whatever the schedule's turn says.
- **`globe.ts` sends no click on a frozen map**: the meter shakes; a click from orbit still flies down.
- **A frozen map is when players have time to bring friends**, so the dock holds the flag's recruit link and the
  Discord in place of the clicks.
- **A map reset needs nothing here**: planet starts a new epoch, and the page reads everything again as after a
  restart (see the backend's [The map reset](../../backend/docs/map-reset.md)).

## The boxes stream

- **A box goes only to a caller with this stream open**, to the account it names. So the stream carries the token held
  (never a mint) and follows each token a planet call carried (`listenForSessions`): a signed-in account hears the boxes
  as that account.
- **`ClaimBox` pays nothing.** The bonuses module draws what the box holds and pays it about a second later, told on
  the planet stream (`charges_granted`). `claimBox` listens to the grants from before the claim and takes the first one
  after it as the box's, or nothing after 2.5 s, and then no card shows. A grant of another kind in that window (an
  operator's) would be taken for the box's.
- **The bonuses module has no stream**, so its grant rules are read again when the gamemaster's turn moves to another
  entry, and told only when they changed.

## The quizzes stream

- **A quiz goes only to a caller with this stream open**, and the stream follows the tokens as the boxes' does.
- **`AnswerQuiz` answers right or wrong, and pays nothing**: the bonuses module pays a right answer a moment later, and
  the quiz store takes the first grant after it as its reward ([Quizzes](quizzes.md)).

## The flags stream

- **It carries no token**: it is the same for every page.
- **Each connection's first message reads `ListFlags` again, past the cache.** Nothing told before the stream opened is
  sent again, so a read covers what changed while it was closed, and the race with the load's read.
- **`flag_changed` goes into the catalog with no read.** A server with no flags module answers `Unimplemented`, and the
  stream stops for good. See [The list of flags](flag-catalog.md).

## Connection health

- **Every call is the probe, so there is no ping.** `connectionInterceptor` (`packages/net`) sits on every transport
  and tells one `ConnectionHealth` how each call went. A health RPC would only say whether the health RPC gets through.
- **Any answer is the server reached**, a refusal included. A failed fetch, a timeout and a proxy with nothing behind it
  (`Unavailable`, a 502 to 504) are misses; a call the page cancelled says nothing. A stream's message is reached, its
  break a miss.
- **Two misses in a row is down, and the first answer is up.** The browser's `offline` is down at once; `online` waits
  for an answer.
- **Clicks still go out while down, and roll back**: they are how the page finds the way back. A deploy's restart reads
  as down, which is what it is from here.
