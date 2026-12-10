# Marketing emails

The game mails a player to bring them back to something they started. The first scenario mails a flag approved and
never paid for. The engine is the backend's [marketing mails](../apps/backend/docs/promo-mails.md); the consent's code
is the backend's [Promo](../apps/backend/docs/promo.md#the-marketing-emails-consent).

## The owner's decisions

- **Opt-out, not opt-in.** Every signed-in player is in, the ones from before too.
- **No nudge asks a player to turn the emails on.**
- **The mails send themselves.** No dry run in production: the backlog got its first mail at the deploy.
- **From `news@clickplanet.lol`**, so a reminder marked as spam weighs less on the sign-in codes, which go from
  `noreply@`. Reply-To `support@`: a reply reaches the operator through the mailroom's forward of a stray.
- **The rules are data**: scenarios the operator edits through Claude's tools. Who may enter a scenario is code.
- **No link signs a player in.** A forwarded mail would hand over the account.

## Who sends what

- **Promo sends every marketing mail, and nothing else does.** Nothing depends on promo, so it may ask any module with no
  cycle.
- **Flags answers one question in its own words** (`ListUnpaidSubmissions`), and still hears and asks no module.
- **Player passes on the address and the language.** Promo never speaks auth's language.
- **The shop answers the running sale and, for an opaque `source`, the checkouts opened and paid.** It never learns what
  a mail is.
- **The sign-in code and support's answers and letters are not marketing**: no opt-out is read and no Unsubscribe link.
  They only share the letterhead.

## Consent

- **No row means in** (`promo.optouts`). Auth and player never hear of it.
- **At sign-in, a ticked box.** Unticked, the page sends `SetEmails(false)` once the sign-in lands; the choice is kept in
  the tab across the Google or Discord redirect. **A ticked box writes nothing**, so a returning player who once said no
  stays at no.
- **A switch in You** for a signed-in account that holds an address.
- **Every marketing mail ends with Unsubscribe**, a link to `clickplanet.lol/emails?k=<key>`: a page with one button.
  **A button, never a stop on load**, because mail scanners open links before people do.
- **Every marketing mail carries `List-Unsubscribe` and `List-Unsubscribe-Post: List-Unsubscribe=One-Click`** (RFC 8058),
  so Gmail and Yahoo show their own Unsubscribe.
- **The key is random, one per account, and never expires**: the link names no account and works for good. The key is
  the proof, so the stop and the resume take no token.
- **An account asked deleted gets no mail**, and a forgotten one loses its opt-out, key, sequences and mailings.

## The engine

- **Who may enter is code; everything else is data.** A new audience is a PR; a new sequence over an existing audience is
  an edit. A general engine with conditions written as expressions (CEL) was weighed and dropped: every fact would still
  need code to fetch it, and expressions are easy to get wrong through a form or a chat.
- **What no scenario changes is code**: the opt-out, a bounced address, an account asked deleted, and one marketing mail
  a day per account. See [What no scenario changes](../apps/backend/docs/promo-mails.md#what-no-scenario-changes).

## The mail

- **Every mail the game sends wears one letterhead** (`shared/cpletterhead`): a letter for the sign-in code and
  support's mail, a card for marketing. The colours are copied from `packages/ui/src/tokens.css`.
- **Email clients limit the HTML**: tables and inline styles; the wordmark is an image, since Gmail draws no web font;
  the hard shadow is a thick bottom border, which every client draws.
- **A sale's mail shows no live clock**: "Ends in 2 days" is written at the send.
- **Each link carries a random mail id** (`m`) that names no account. The page tells promo the first click and keeps `m`
  in the tab through the sign-in.
- **The footer, the sale box and the plans' names are the game's words, in English, out of any edit's reach**, so no
  edit removes the way out.
- **Mail sent to `news@` goes to the mailroom Worker** by a Cloudflare Email Routing rule, as `support@`'s does.

## The funnel

**Each mail reads sent → clicked → Stripe's page opened → paid.**

- **The shop takes an opaque `source` at `CreateCheckout`** and counts per source the checkouts opened and paid. The page
  sends `source: "mail:<m>"` on each checkout of the visit the mail's link started; another visit counts nothing.
- **No tracking pixel**: a mail opened says less than a flag paid.
- **Promo keeps no copy of the funnel.** It asks the shop when the operator reads the mailings, so nothing depends on the
  order of Stripe's events.

## Not built yet

- The backoffice's page for the mailings and the scenarios. Later, when the owner asks.
- The scenarios' words in other languages than English.
