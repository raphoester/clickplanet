# Sessions (`internal/auth/`, `shared/cpsession`)

The rate limiter and the VPN blocklist key on an address, so against a residential proxy pool they hold nothing.
**A session makes clicking cost something to start**: `Click` needs a token this server minted
(`X-Session-Token`), and `auth.v1.AuthService/CreateSession` mints one only after a Cloudflare Turnstile check. A
script that only reads the proto and POSTs `Click` must now drive a real browser.

- **The token is stateless.** It holds a version, an expiry, an id, the account, a linked byte and an attested byte,
  signed. Nothing is stored, swept or replicated, and a check is one signature in memory. That fits a process that
  holds the game in memory.
- **It is signed with Ed25519, not a MAC.** With an HMAC, every module that checks a token could also mint one. Only
  auth holds the seed (`auth.secret`); every other module holds the public key. A check costs tens of microseconds,
  which is nothing at this traffic.
- **The modules ask auth for the key once per process, on the first token checked**
  (`auth.v1.InternalService/GetVerifyingKey`). There is one verifier per process (`props.Sessions`), built by
  `cpbootstrap`. It cannot ask at boot: the internal listener is not up while modules are built. A failed fetch is
  not remembered, so the next click tries again. The cost: a misconfigured auth shows on the first click, not at boot.
- **Callers that arrive during the fetch share it, and each waits on its own context.** The fetch runs on
  `context.WithoutCancel` with a 2 s timeout, so a caller that hangs up fails nobody else.
- **The first byte is a version.** Before it, the length told the formats apart, so each format change broke every
  token in flight at once. A rollout or a key rotation can now verify two versions. Today `Verify` takes version 3
  alone.
- **The token is bound to the address that minted it.** The scope is signed over but never sent, so the token leaks
  nothing, and a token lifted off the wire is worth nothing elsewhere. A phone that moves from Wi-Fi to cellular fails
  the check; the client mints again and retries, silently.
- **The signature is checked before the expiry**, so a forger learns nothing about a token's date.
- **A click with no valid click token is refused `Unauthenticated` (401)**, and the client mints and retries.
- **Public map reads and streams need no token.** A visitor loads the planet, watches it and reads the chat with none.
  `GetMap` is a cached GET, and a per-session header would defeat the cache.
- **The public RPC listener strips cookies from game calls carrying `X-Session-Token`** before they reach the services.
  `AuthService` keeps its account and sign-in cookies even when the caller also supplies a token.
  The [browser](../../frontend/docs/sessions.md) uses the same connection pool as auth for these calls.
  The token still has to verify against the caller's network. A cookie never substitutes for that proof.
- **`GetAllegiance` distinguishes a rejected token from an unpledged account.** An unrecognized token gets
  `Unauthenticated` so the page can resume its identity after a network change. A request without a token and a
  recognized account with no pledge both get an empty answer. Treating every case as empty hid the country chat.
- **A strike on the [world Void](void.md#binding-the-world-adapter) is an ordinary authenticated `Click`.**
  The client includes `occupation_target` with the opening version and growth beat. An accepted hit costs one
  click at the current rally price. `UseVirus` requires the same target to infect tissue. A stale or sealed
  target cannot debit the player or turn into a conquest. Map reads remain public.
- **The invited [Void rehearsal](void.md#shared-rehearsal) requires a click token for both calls.**
  `void.v1.RehearsalService.GetVoidFront` admits a player and returns an account-specific practice balance. `StrikeVoid` spends from
  that balance. The invitation alone cannot identify a player.
- **Minting has its own throttle** (`auth.rateLimiter`, one every 30 s, 10 in hand), shared by `CreateSession` and
  every sign-in call. A mint costs a call to Turnstile, so an open endpoint would spend this server's Turnstile quota.
  `ResumeSession` has a bucket of its own: it costs one row read, and every page load makes one.

## The click token and the identity token

**A token says who holds it, and whether it passed a Turnstile check. Only the second must be fresh.** A token lives
an hour, and nothing mints at load. With one kind of token, a player back the next day held none, and every read
answered for nobody, though the `cp_sid` cookie still named the account.

- **`CreateSession` mints the click token**, after a Turnstile check: `attested` is set. Nothing else sets it.
- **`ResumeSession` mints the identity token** from the cookie alone: the same account, `attested` clear. A cookie with
  no live session gets no token, and no guest is started: only a Turnstile check starts one.
- **Each procedure names the token it takes**: `cpconnect.Attested(name)` or `cpconnect.Identified(name)`, never a bare
  name, so no procedure takes the weaker token by default. An identity token on an attested procedure counts as none,
  and the client answers that by minting through Turnstile.
- **What acts is attested**: anything that writes what other players see, or spends or earns something (a click, a
  claim, a bomb, a message, a name). **What reads, or writes only the caller's own state, is identified** (the
  streams, the budget, a seen mark, a language).
- **So "an account on the context" still means "passed Turnstile"** on every attested procedure, and the use cases did
  not change.
- **What it opens**: a browser that passed Turnstile once reads as its account for as long as its cookie lives. It
  cannot act.

## Turnstile and the secrets

- **The Turnstile check fails closed on everything**: a network error, a non-2xx, a body that is not JSON. Failing open
  makes the check decorative: an attacker who reaches the backend can also make Turnstile unreachable from it.
- **It checks `action` and `hostname`, not only `success`.** The sitekey is public, so without them a token from the
  same widget on any other page would pass.
- **`auth.turnstile.enabled: false` mints for anyone.** That is how a local backend runs with no widget. It is never
  the production choice, and the server warns at boot.
- **An empty or malformed `auth.secret` refuses the boot** when auth is on. A server that invented a key would invent
  another at each restart, and could not verify the tokens it had just minted. The public half is derived from the
  seed, so there is one key to set. Both secrets are `env://` values in `deploy/vps/backend.yaml`, never in git.

**What this does not stop**: a person who passes Turnstile in a real browser and runs a userscript. That is the
[Anti-bot](antibot.md)'s, keyed on the account the token names.
