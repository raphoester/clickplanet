# Sessions

The backend refuses a `Click` that carries no token it minted, and mints one only after a Turnstile check. Which
procedure takes which token, and why, is the backend's [Sessions](../../backend/docs/sessions.md). This doc is the
page's half: `turnstileSession.ts`, behind the contract in `session.ts`.

- **Two halves, kept apart.** `SessionClient` holds the tokens and decides when to mint, with no DOM and no network
  of its own, and its store is injected, so every rule of it is under test. `turnstileAttester` is the half that
  touches Cloudflare.
- **Auth and calls carrying `X-Session-Token` use the same credentials mode** (`include`). Browsers
  [pool connections by credentials](https://fetch.spec.whatwg.org/#connections). Separate pools can send auth over
  IPv6 and gameplay over IPv4 on the same Wi-Fi, so even a brand new token fails the address check. This applies to
  streams and page-exit requests too. Public map and flag reads keep their cookie-free cross-origin requests.
  Auth needs the `cp_sid` cookie to resume the account. The public API strips cookies from token-bearing requests
  before the game handlers run. A local backend's `httpServer.allowedOrigin` must match the dev server's origin.
- **Signing in or out calls `invalidate()`**, which drops a mint in flight because the cookie now names another
  account. Clicks and chat writes call `invalidate(rejectedToken)` on a refusal so a burst of requests can share
  the same replacement mint.

## The tokens it holds

- **The held token is kept in local storage** (`clickplanet-session`). Nothing mints at load, so without it a reload
  held nothing until its first click, and every read answered for a caller with no account. An invalidation and a
  failed mint both drop it, so a reload after a sign-out does not bring the old account back.
- **It keeps the tokens, never the account.** The account is the HttpOnly cookie. A token lapses within the hour and is
  bound to its address.
- **One token is held at a time: the click token or the identity token.** `held()` and `token()` never answer the
  identity token, so nothing that acts can send it by mistake. `identity()` answers any fresh token, or resumes one
  silently. The page resumes at load, so a player back the next day is named from the first frame with no Turnstile
  check.
- **A resume that lands after a click token was minted leaves the click token**: it names the same account and proves
  more. A kept token with no `identity` flag is a click token, as an older build kept it.
- **Each new token is told** (`listenForTokens`), and the planet follows it: the stream opens again under it, and the
  flag and the charges are read again. When the planet followed only its own clicks' tokens, a phone whose address had
  changed showed no flag until its first click. **Each read of the flag is numbered**, and an answer older than the
  newest is dropped: it would put back "no flag" over a first click's pledge.
- **The phone can still change networks.** A refused token on a flag or chat read can trigger a silent
  `ResumeSession`. Concurrent refusals share the resume. A late refusal cannot discard a newer token or cancel
  a click mint. The planet's token listener reads the flag again without starting another recovery, and a chat
  stream gets one recovery attempt until it receives another event. Only an attested token can pay for a click.

## Minting

- **Concurrent clicks share one mint.** A page load fires a flurry, and the first second of play would spend the whole
  mint budget (one every 30 s per address).
- **A token is minted again a minute before it lapses**, not after a refusal: a token that lapses between the check and
  the server's read costs a round trip the player feels.
- **A refused click is retried once against a fresh mint, silently.** A lapsed token, or an address that changed when
  a phone moved to cellular, is not worth a dialog. A second `unauthenticated` raises `SessionUnavailableModal`.
- **The dialog names browser verification only when the widget failed or the server refused the proof.**
  `SessionUnavailableError` carries a separate reason for a rate-limited mint or a session that the game rejected
  after verification succeeded. A refused mint uses the same wire code as the VPN block on a click.

## The Turnstile widget

- **A fresh widget per check.** A Turnstile token is redeemed once, and a widget made and removed each time has no
  lifecycle left to get wrong.
- **`appearance: "interaction-only"`**: the widget draws nothing for almost every visitor.
- **A box that asks for a tick covers the screen**, on a scrim, so the globe behind takes no tap until it is ticked.
  About one network in seven had to tick it. When the box sat small under the menu, every tap painted its tile and
  then turned red with no word, and many never passed. No text of ours is added: the box says what to do.
- **A box that asks gets 5 minutes, not 30 s.** A person has to find it and tick it. With 30 s, the box was removed and
  every tap waiting on it failed.
- **Never `pointer-events: none` on the widget's host.** Turnstile draws the box inside a closed shadow root, the
  property inherits across it, and no rule of ours can give it back: the box shows but every tap goes to the globe, and
  the player cannot play. Measured on the deployed site. Nothing is needed instead: the host shrink-wraps the widget,
  which is 0×0 while it does not challenge. Its `z-index` is above every layer: a challenge must always be answerable.

## The sitekey

- **`VITE_TURNSTILE_SITEKEY` switches sessions on.** Unset, the page sends no token, which a local backend with auth
  off expects. A server that enforces sessions refuses every click from a build with no sitekey: set both together. The
  sitekey is public; the secret is the backend's.
- **It is a build variable, inlined by Vite.** Setting it on the Workers project changes nothing until a build runs.
  Built without it, the bundle holds neither the sitekey nor Turnstile's script, but still holds `X-Session-Token`: that
  is the sign of a stale build. The project rebuilds only on changes under its watch paths, so a backend change that
  turns sessions on does not ship a page that can mint. Check the deployed bundle, not the dashboard:

```bash
B=$(curl -s https://clickplanet.lol/play | grep -oE '/assets/play-[A-Za-z0-9_-]+\.js' | head -1)
curl -s "https://clickplanet.lol$B" | grep -c 'challenges.cloudflare.com/turnstile'
```
