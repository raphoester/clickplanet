# The error net and the shared interceptors

**No handler's raw error reaches the wire, and no module has to remember that.** `cpbootstrap` wraps
`cpconnect.NewErrorInterceptor` around every service it mounts, outside the module's own interceptors. An error that is
not a `*connect.Error` is logged once, with its procedure, and answered `internal error` with the cause stripped.
`TestEveryMountedServiceGetsTheErrorNet` pins it for a module that asks for nothing.

- **It is a property of the process, so it lives at the mount.** It was three near-identical constructors, one per
  module; any of them could be left out of a chain, and no test would have missed it.
- **That is why `Mount` takes a builder, not a handler.** A Connect interceptor is baked in at `New<Service>Handler`,
  so there is nothing to wrap afterwards, and an HTTP middleware is too late: the error is already a response body.
- **It is a full `connect.Interceptor`**, so it covers the streaming handlers too.
- **Each module still owns its mapping.** The handler that knows the procedure turns a caller's error into a code, and
  the net passes a `*connect.Error` through untouched.
- **A refused mint is logged at Info by its own handler.** The net logs at Error, and on a public endpoint a refusal
  is the check doing its job, not a fault.
- **The gamemaster's `GetSeasonReplay` is outside the net.** Its answer is tens of MB copied from the bucket as it
  comes, and a Connect handler holds a whole answer in memory, so its handler speaks Connect's unary protocol itself.
  It does what the net does by hand. See [An ended season's replay](gamemaster.md#an-ended-seasons-replay).

## The shared interceptors

`shared/cpconnect` holds the mechanism every context uses: the rate limit, the IP block, the session check (one that
refuses, and a reader that refuses nothing) and the net. **A context names its own policy** in a thin constructor
(the procedures, the refusal's words, the metric), **and never reimplements the mechanism.**

- **The order is the same in every chain: the net outermost, then the blocks, then the limiter.** A refused call must
  not also spend a token, or its next call comes back 429 and the client reports the wrong reason. For clicks it holds
  by construction: the throttle is a use case behind the handler (see [Rate limiting](rate-limiting.md)).
- **The rate-limit interceptor says nothing of what is left.** It is for calls where a refusal is the whole story
  (chat, the mint). A context that shows a player its allowance throttles inside its use case, where the reading is a
  return value.
- **Each session procedure is `Attested(name)` or `Identified(name)`**: see
  [The click token and the identity token](sessions.md#the-click-token-and-the-identity-token).
