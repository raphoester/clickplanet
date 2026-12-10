# Auth (`internal/auth/`)

**One module admits a caller: Turnstile, then the account its cookie holds, then the click token** (see
[Sessions](sessions.md)). It was two modules once, but "not a bot" and "who" are decided on the same request for the
same purpose. Every clicking browser gets an account, a guest one until it signs in. Signing in links to the same
row, so a guest's history needs no merge.

- **The cookie is `cp_sid`**: 32 random bytes, `HttpOnly; Secure; SameSite=Lax`, host-only on the API's domain. The
  API and the page are one site, so it is no third-party cookie. **Only its SHA-256 is stored**, so a copy of the table
  signs nobody in. Caddy redacts `Cookie` and `Set-Cookie` in its logs.
- **A guest's session lasts 90 days, a signed-in one 30**, each extended at most once a day. Whether a session is
  linked is read from the account (it holds an identity), never written, so every session of an account extends as a
  linked one once any browser links it.
- **Only a caller that passed Turnstile gets an account**, so a bot that fails it makes no rows. The mint throttle
  bounds how many guests one address makes.
- **A failing database fails the mint.** There is no token without an account.
- **No cache.** A mint is one indexed read, at most one per 30 s per address, and a sign-out has nothing to
  invalidate.
- **Auth calls no game module, and no game module but player and alerts asks auth.** The others hear auth's events
  through player (see [Player](player.md)).

## Signing in with a provider

**OAuth 2.0 authorization code with PKCE, run by this server over two RPCs** (`StartSignIn`, `CompleteSignIn`). There
is no raw HTTP route and no Caddy change: the provider sends the browser to the page's callback, and the page calls the
API.

- **Nothing is stored on the server during a sign-in.** The flow (state, PKCE verifier, nonce, intent) is sealed with
  AES-256-GCM into the `cp_oauth` cookie for 10 minutes. The key is derived from `auth.secret` with HKDF and a label of
  its own, so there is no second secret, and the browser can neither read the verifier nor change the flow.
- **The cookie is the CSRF defence.** A browser that did not start the sign-in has no cookie that matches, so a code
  carried to a victim's browser is refused before the provider is asked.
- **Google's ID token signature is not checked**: it comes straight from Google over TLS, which OpenID Connect Core
  3.1.3.7 accepts. Its issuer, audience, expiry and nonce are checked.
- **An email is kept only when the provider says it is verified.** An unverified address finds no account and is found
  by none.
- **One verified mailbox is one player** (`accounts.OutcomeOf`, see [One mailbox, one player](mailboxes.md)). A new
  identity whose verified address another account already holds joins that account, and the browser moves there. So an
  email code finds a Google or Discord account, and the other way round. An owner that already holds a user of this
  provider is not joined. Accounts that held one address apart before this rule stay apart: a known identity outranks
  the address.
- **The intent is sign in or link.** A sign-in with an identity another account holds moves the browser there.
- **A link never moves the browser.** An identity or an address held by another account is refused
  (`ErrIdentityLinkedElsewhere`), and so is a second user of a provider. A refusal writes nothing and keeps `cp_sid`.
  When a link moved the browser, the two accounts could never be joined. There is no merge: to move an identity, the
  player signs in with it, deletes that account, and links it after the purge, 30 days later.
- **A link needs an account when it starts**, and `CompleteSignIn` refuses a link whose browser is on another account
  by then, before the provider is asked.
- **A sign-in is one transaction**: the new account if any, the identity if new, the new session, and the deletion of
  the browser's previous session. The session token changes on every sign-in. When two browsers link one new identity
  at once, the second finds it taken and runs once more with the identity known.
- **A new provider is a migration** that adds its value to the type `identity_provider`. Identities linked at the same
  time are ordered by `provider::text`: in the type's own order, the store's contract suite fails.
- **`GetSignInOptions` is not throttled and sets no cookie**, because the page asks it on every load.
- **The client mints again after a sign-in**, so its click token names the new account. The old token names the old
  account until it expires (1 h).

### Discord joins the game's server

**A Discord sign-in also joins the game's Discord server** (`auth.discord.joinServer`): one consent, one trip.

- **Auth calls no module for it.** It keeps a grant (the account, the Discord user and the access token) and records
  `auth.v1.DiscordJoinGranted`, both in the sign-in's transaction. The alerts module hears it and asks for the token by
  the grant's id. When auth called alerts inside the sign-in, the two modules called each other.
- **The token is never in an event.** Redis keeps events, a buried one stays in `events:dead`, and any module may
  subscribe. The grant keeps the token sealed for ten minutes, which covers the bus's retries. The grant's id is the
  sealed token's additional data, so a token moved to another row does not open.
- **A grant that cannot be kept fails the sign-in; a failed join never does.**

## Signing in by email

**A six-digit code, mailed by this server, over two RPCs** (`StartEmailSignIn`, `CompleteEmailSignIn`). No magic link:
a mail scanner opens a link before the player does and spends it, and many players read mail on a phone but play on a
desktop.

- **Nothing is stored on the server.** The challenge (id, code, address, intent) is sealed into the `cp_email` cookie
  for 10 minutes.
- **Disposable domains are refused** (vendored, `make disposable-domains`), subdomains too. A free inbox for anyone
  costs a bot nothing, and this is what keeps an email account worth the signed-in allowance.
- **The address is read first, then Turnstile, then the post.** A bad address costs no Turnstile call. A caller that
  proves nothing cannot spend an address's budget and keep its owner from signing in.
- **Two budgets, both in memory**: per mailbox (3 codes, then one every 20 minutes), so nobody fills an inbox that is
  not theirs; and per challenge (5 guesses). The cookie is sent again with every guess, so guesses can only be counted
  on the server. A restart forgets both: rare, and it buys an attacker 5 more guesses at a million codes.
- **The answer is the same whether the address has an account or not.** Nobody learns which addresses play here.
- **Both ways in go through `signin.Admitter`**: the outcome, the save, the event and the retry are written once.
- **A wrong code keeps `cp_email`**, so the player types again. A lapsed challenge or 5 wrong codes means a new code.
- **A code is not burnt by its success.** The cookie is cleared, and a replay needs the HttpOnly cookie and the code:
  that is the player who just signed in.
- **The code's mail has no Unsubscribe**: a code is not marketing.
- **`auth.email.delivery: log` writes the letter, code included, to the server log.** It is the local choice; the
  server warns at boot when it is on.

## Operators

**An operator is a game account flagged operator** (`auth.accounts.operator`), with a session of its own for the admin
page. The admin account is the player account, so `GrantCharges` to its own id is "give me a bomb to test". The flag is
set by hand (`deploy/vps/README.md`, "Make an account an operator"). It is not the chat crown: neither grants the
other.

- **The admin page signs in with Google only, with a client and a cookie of its own** (`cp_admin_oauth`), so a game
  sign-in in progress is never overwritten. **It only finds an account**: it never makes one, links one or joins by
  email. An identity nobody holds is refused like a non-operator.
- **The admin session is its own** (`admin_sessions`): 12 hours, never extended. Its cookie, `cp_admin`, is
  `SameSite=Strict`. `cp_sid` never opens the admin page, and signing out of one leaves the other.
- **The flag is read on every admin call, with no cache**, so unsetting it ends a session already open. Admin calls
  are a handful a minute.

## Signing out, deleting, pruning

- **`DeleteAccount` asks for the deletion, and a grace period of 30 days lets the player change their mind.** Players
  delete in a rage and come back. Every session goes, and `auth.v1.AccountDeletionRequested` is recorded; nothing else
  is deleted. To the other players it is gone at once: player hears the request and stops naming it.
- **A guest is deleted at once**: nothing could ever sign in to it again.
- **A sign-in within the grace period brings the account back**, by any way in (a known identity, the address's
  owner, the browser's account). Coming back is a sign-in, nothing else: the client decides when to sign in.
- **The purge deletes an account once the grace period is over.** The privacy policy names the 30 days, so a change
  of `auth.deletion.grace` is a change of the policy. To delete one at once, an operator moves its mark back past the
  grace period (`deploy/vps/README.md`, "Delete an account at once"), and the next purge takes it.
- **`auth.v1.AccountDeleted` is the end**, from the purge, a guest's deletion and the prune alike. Only auth (for the
  arrivals) and player hear it. **Every other module forgets the account on player's `PlayerForgotten`**, never on
  auth's event.
- **No unlink RPC.** When one comes, a signed-in account must keep its last provider: without one it is a guest
  holding an email.
- **The prune deletes guests idle past `auth.prune.idleFor`.** It defaults to the guest's session lifetime, and less
  refuses the boot: `last_seen_at` moves when a session is extended, so a guest idle that long has no live cookie.
