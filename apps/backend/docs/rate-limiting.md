# Rate limiting

`throttle_click` throttles clicks with `shared/cpratelimit` token buckets, from the rule set's `clicks` (see
[Rules](rules.md)). A refused click answers `ResourceExhausted` (HTTP 429). `GetMap` is not limited: it is a cacheable
read, and limiting it would punish a page load, not a bot.

- **Every other refusal is decided before the throttle, and spends no token.** The VPN block, the session check, a
  ban, the allegiance and the reach all refuse first. Otherwise the next click comes back 429, and the client shows the
  throttle dialog instead of the real reason.
- **The throttle is a decorator over the click use case, not an interceptor.** So every interceptor is outside it by
  construction, and the allowance comes back as a return value (`click_usecase.Out`), not on the context.

## Two buckets per click

**A click spends from its account's bucket and its scope's bucket together.** The scope is the address, or its /64
over IPv6 (`cpipscope`). The scope's bucket is `clicks.scopeMultiplier` (10) times an account's, because many players
share one address: a campus, a school, a carrier's NAT. A signed-in player behind an address has its own allowance,
and a bot that moves across addresses still spends one account's.

- **A refusal spends from no bucket.** `Limiter.TakeAll` takes from all or none under one lock, so a player refused
  for a busy scope keeps its own tokens.
- **A guest also spends from one bank that every guest behind its scope shares** (`guests:<scope>`). A private tab or a
  second browser is a new guest, so ten tabs were ten banks. Nobody is refused for being second: there is no slot to
  win. Two people behind one address share until one signs in, which is a reason to sign in.
- **An IPv6 network's bucket is smaller** (`clicks.v6ScopeMultiplier`, 4). A /64 is one subscriber line, not a campus
  behind one IPv4 address. One household on a phone hotspot played ten email accounts in turns and made 36% of all
  clicks; under 10×, each account it added was one more bank. **Known risk**: a network that gives one /64 to many
  people (some campus Wi-Fi) shares 4×.
- **A signed-in account refills faster, into the same bank** (`clicks.linkedMultiplier`). Signing in neither fills nor
  empties the bank. **Planet reads "signed in" off the token's linked byte**, so a click costs no call to auth. A player
  who links mid-session refills at the guest pace until the client mints again.
- **A new account starts with `clicks.newAccountClicks`, and earns the rest at the plain rate from when it was made.**
  A start of 10 lost 36% of new accounts at their 10th or 11th click, so production starts them full again. The cost:
  a phone that takes a fresh /64 and a fresh guest each minute gets a fresh bank each minute; the network's guest
  bank does not see it.
  - **Planet reads the age off the account id**, a UUIDv7 whose first 48 bits are when it was made. No call and no
    change to the token. An id of another version starts full.
  - **The limiter computes the start when it makes the bucket** (`Key.Since`, `Start`). Nothing is stored per
    account, and a restart, a sweep or a `Peek` cannot hand over the bank early.
- **A new account refills at the signed-in pace for its fast start** (`clicks.fastStart`, 30 minutes), guest or not.
  Newcomers whose first session lasted 30 minutes or more came back the next day at 80%, the others at 10%. The fast
  start lets a newcomer feel the signed-in pace, and the client asks for a sign-in when it ends.
  - **The network's guest bank takes the pace too**, or a newcomer alone on its network would be held to the guest
    pace by the bank it shares. It is still one bank: ten fresh tabs get what one fresh guest gets.
  - **Each take sets the pace.** So a guest idle across the end refills fast until its next click, and that click is
    the one whose budget no longer says `fast_start`.
- **A click with no account spends one bucket, the scope's at 1×**, a separate key from the scope's shared one:
  a key never changes its scale. That is a click while `auth.enabled` is off.
- **Only the payer's own bucket takes a pace** (the linked multiplier, a country's slowdown). The scope's bucket is a
  ceiling shared by every flag. The rule set's tempo multiplies every bucket.

## Saying what is left

**The server is the only one that knows how many clicks a player holds.** A client copy of the bucket drifts within
seconds: it cannot see the clicks of another tab or of the same address.

- **Every reading carries the policy (`Capacity`, `PerSecond`) beside the tokens**, so the client replays the refill
  between two answers and is exact without polling. Changing the rule set's `clicks` changes the meter with no
  frontend release.
- **A refused click carries its reading as a Connect error detail**, since a refusal has no response message.
  `clickbudget.Encode` is the one place the shape is agreed.
- **The reading is the tighter bucket**, so a player behind a busy campus sees the scope's limit, not a full meter
  that refuses.
- **Its `Capacity` is always the payer's own bank.** A shared bucket is a ceiling, not a bigger bank. Two players on
  one IPv6 line once read "24 of 240", and the client replayed the refill past the 60 either could spend.
- **It says who else spends from that bucket** (`shared_with`). Without it a guest sees its count drop by clicks it
  never made.
- **`GetBudget` is the cold start, and creates no bucket** (`Limiter.Peek`). Reading an allowance must not make the
  limiter remember a caller. It takes the token the client holds, never a fresh one, and refuses nothing. It is not
  `NO_SIDE_EFFECTS`, so it is a POST no cache serves stale.
- **The cost**: the reading tells a script exactly when to fire. A script can already learn that from its own 429s,
  and honest players are no longer refused with no warning.

**The scope is `X-Real-IP`, so the reverse proxy must set that header itself.** Caddy does on every backend route. A
header only forwarded would let a client send its own and get a fresh bucket per request. Anything that reaches the
backend's port directly bypasses the throttle and the VPN block. With no header, the peer address is used, so a
missing header gives a bucket per connection, not one bucket for the whole game.

## Supporting an occupation

Every flag may set a [refill multiplier](allegiance.md#rules-per-flag). For example, `0.1` or
`10` applies a tenth or ten times the usual pace to the account's own bucket. A new pace takes
effect on the next click. It cannot change a shared network ceiling, reset a balance or apply
retroactively. A faster pace also informs the click watchdog.

`GetBudget` and `Click` express the same account, guest and network balances in whole actions
using the price set by the occupation. The Void uses the usual refill multiplier. At four clicks per action, a 60-click reserve refilling at
0.4 per second becomes 15 actions at 0.1 per second. A switch preserves credit and debt.
The occupation sets a single price independent of the flag toll and rally discounts. The map
checks the side, opening, live allowance, defences and land adjacency before invoking the debit
under its lock. See [the world rules](void.md#supporting-the-void).

## A trap leaves a debt

**A trap sprung drains the taker's bank below 0, down to minus one bank** (`Limiter.Drain`, see [The trap](charges.md#trap)):
the account's own bucket and, for a guest, its network's guest bucket; never the scope's. A bank in debt refuses every
take and refills from its debt at its own pace. **`clickbudget.Encode` puts no floor on the tokens.** It once read 0 for
a debt, and the page showed a bank that refilled while the server refused its clicks for minutes. A restart forgets
every debt.

## A big country refills slower (`clicks.Toll`)

**Every click costs one token; a big country's tokens come back slower.** From a share of every tile on the map, a
player of that country refills its `slowdown` times slower (`toll.steps`).

- **The bank never changes size**, with a country, a bonus or a sign-in. So the number a player sees moves only when
  it clicks, when time passes or when a bonus lands, never on a switch of flag.
- **Each click sets the pace from the flag it clicked for, from then on.** Time already past refilled at the pace in
  force over it. A player can refill on a small country and spend on a big one; the bank bounds what that buys.
- **The share is of the whole map, not of owned tiles**, so early in a game nobody is slowed.
- **`inmemory_tile_storage` keeps a tile count per country**, so the share is one read and no scan.
- **Known risk, not handled**: a country on a step can cross it back and forth click to click.

**Chat, auth, support and `GetHeldTiles` have limiters of their own**, because what each call costs has nothing to do
with a click: a chat message fans out to every client, a mint costs a call to Turnstile (see [Sessions](sessions.md)),
a support note is a row the operator reads by hand, and `GetHeldTiles` scans the board under the tiles' read lock (see
[Tile locks](tile-locks.md#reads)).
