# The live streams

Each live feed is one Connect server-streaming RPC, `ListenForEvents`, on the same routes and port as every other call
(planet, boxes, quizzes, chat, player, progression, scoring, gamemaster, missions, flag missions, antibot, flags).

- **One stream per API, and an envelope, never a bare payload.** A `PlanetEvent` or a `ChatEvent` is a `oneof`. A new
  kind of live event is a new case in that `oneof`, never a second stream: one connection per client, and a client that
  does not know a case reads an unset `oneof` and skips it.
- **Every stream sends a heartbeat every `httpServer.streamHeartbeat` (30 s), which must stay well under 125 s.**
  Cloudflare cuts a silent response at about 125 s with a 524 (measured three times). A quiet stream would die and
  reconnect forever, losing what was published in each gap.
- **Every stream also sends one heartbeat at once when it opens, once subscribed.** Connect writes nothing, not even the
  headers, until the first `Send`, and the client takes the first event as the sign the stream is live and reads the
  map again then. The planet's carries the map's version and the board, read once subscribed, so a change of board
  cannot come between the two ([The map's version](map-version.md), [Boards and eras](boards-and-eras.md)).
- **A switch of the world's board or an arena's open cuts every planet stream** with a new epoch; the stream that opens
  again names the new board, and the page reloads onto it.
- **A subscriber that falls `subscriberBuffer` changes behind is closed, not skipped**: a skipped change would leave a
  stream open with a hole in it, while a closed one ends, and the client reconnects and reads again.
- **The streams pass only the error net, the drain and the session readers.** Every other interceptor is unary, and
  streams skip those by construction: the throttle, the VPN blocklist and the session check never reach a stream. A
  policy that must reach one is written as a full `connect.Interceptor`.
- **A stream's session reader refuses nothing unless the stream is only the caller's own.** Planet's, the boxes' and the
  quizzes' read a token when the client sends one and open without one: a signed-in stream attends as its account, a
  guest's as its address. Progression's, missions', flag missions' and the antibot's refuse a stream with no account
  (`Unauthenticated`), since all they say is the caller's own. The player stream (the roster) reads none.
- **A planet event that moves tiles also sends them as tile updates** when old pages must draw them: a stake's
  settlement does, before its own `stakes_settled` ([Tile stakes](stakes.md)).
- **The planet stream hears the mines and the traps laid of the caller's flag alone**, read as it opens and moved by a
  pledge ([The mine](charges.md#mine)).

## Ending the streams on shutdown

**`http.Server.Shutdown` waits for every connection to go idle, and a stream never does.** Every deploy used to wait out
the whole `ShutdownTimeout`, then cut the streams hard, and Caddy answered 502.

- **`cpbootstrap` owns a draining context, cancelled just before `Shutdown`**, and `drainInterceptor` gives each
  streaming handler a context that is also cancelled then. The handler returns on `ctx.Done()`, so the stream ends
  cleanly and the connection goes idle. A new stream handler gets this for nothing, as long as it returns when its
  context is done.
- **Unary calls are untouched**: a click in flight finishes. That is why it is not `http.Server.BaseContext`, which
  would cancel the unary calls too.
- **A stream blocked in a `Send` to a client that reads nothing is not woken** by its context: `ShutdownTimeout` is
  still the backstop for it.
- **The frontend reopens a stream that ends cleanly** just as one that fails, without logging `stream failed`.
