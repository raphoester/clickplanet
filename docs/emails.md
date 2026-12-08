# Marketing emails

**Designed 2026-11-28 to 2026-11-30, with the owner. Slices 0, 1 and 2 are built (2026-11-30), slice 3, the engine
and its first scenario, on 2026-12-01: the marketing mails send themselves; and slice 4, each mail's funnel, the same
day.** The game mails a player to bring them back
to something they started, beginning with a flag approved and never paid for. Every marketing mail goes out through the
promo module, from scenarios the operator edits as data. The players' "no" is promo's own. Every mail the game sends,
the sign-in code too, wears one letterhead in the game's colours. Each slice below turns its part of this doc into "how
it works" in the docs of what it changes (the backend's [Promo](../apps/backend/docs/promo.md), [The flags
module](../apps/backend/docs/flags.md), [The shop](../apps/backend/docs/shop.md), [Shared](../apps/backend/docs/shared.md)
and [Support](../apps/backend/docs/support.md); the frontend's [Sign-in](../apps/frontend/docs/sign-in.md), [Flag
submissions](../apps/frontend/docs/flag-submissions.md), [The shop](../apps/frontend/docs/shop.md) and [Pages and
routes](../apps/frontend/docs/routes.md)), then marks itself built in [The slices](#the-slices).

## Why

Production on 2026-11-28, since the shop opened on 2026-11-24: **3 flags opened, 11 approved and never paid, from 10
players.** The judge approves a flag within seconds, while its player is on the page; a player who leaves the paywall
then is never asked again. Two of those 11 show what a reminder must not get wrong:

- **Heiliges Römisches Reich** was approved for a second player 6 minutes before another player's flag of that name
  opened. It can never open. Its player could still pay: the grant was refused (`catalog.ErrNameTaken`) and the shop
  refunded. Slice 0 closed that: `GetPayable` sells nothing for it, and its paywall offers to send it under another
  name.
- **Kurdistan** is approved for two players. The first to pay takes the name, so "another player can take the name"
  is a fact a mail may say.

## What the owner decided

- **Opt-out, not opt-in.** Every signed-in player is in, the ones from before too: there is nothing to backfill.
- **No nudge** asks a player to turn the emails on.
- **The mails send themselves**, in a sale's look and words while a sale runs.
- **From `news@clickplanet.lol`**, so a reminder marked as spam weighs less on the sign-in codes, which go from
  `noreply@`.
- **The rules are data**: scenarios the operator edits through Claude's tools, the backoffice after. Who may enter a
  scenario is code.
- **Live at once**: no dry run in production. The backlog gets its first mail at the deploy.
- **The taken-name gap is fixed first**, on its own.
- **No link signs a player in.** A mail forwarded would hand over the account.

## The map

```
  the page: sets, reads the opt-out ──────────────▶ ┌─────────────┐ ──asks──▶ flags    ListUnpaidSubmissions
  the inbox: one-click POST ──────────────────────▶ │    promo    │ ──asks──▶ player   GetEmail, GetLanguages
                                                    │   emails    │ ◀─hears── player   PlayerLeaving, PlayerReturned,
                                                    │   teasers   │                    PlayerForgotten
                                                    │             │ ──asks──▶ shop     GetSale, GetSourceFunnel
                                                    └──────┬──────┘ ──asks──▶ gamemaster, planet, scoring, publishing,
                                                           │                  bonuses, boxes, quizzes (teasers, as today)
                                                           ▼
  auth: the sign-in code ─────────────────────────▶ shared/cpletterhead, then cpmail
  support: answers and letters ───────────────────▶        │ Cloudflare Email Sending
                                                           ▼
                                                       the inbox: its links open /emails and /play
```

- **Promo sends every marketing mail, and nothing else does.** Nothing depends on promo, so it may ask any module
  without a cycle; its teasers already ask the gamemaster and scoring, which later scenarios will need. Inside it, the
  mails are concepts of their own beside the teasers, and share no type with the cards.
- **Promo now depends on flags, player and the shop** (`cmd/api/modules_test.go`).
  `TestTheShopSpeaksTheFlagsLanguageAloneAndNoModuleSpeaksTheShops` becomes: the shop speaks the flags' language alone,
  and promo alone speaks the shop's.
- **Flags answers one question in its own words**, and still hears and asks no module. **Player** passes the address
  on, as it does for support, and the language it keeps; promo never speaks auth's language.
- **The shop answers the sale that runs** and, for an opaque `source`, the checkouts opened and paid. It never learns
  what a mail is.
- **The sign-in code and support's answers and letters are not marketing**: no opt-out is read, no unsubscribe link,
  nothing changes but the letterhead.

## Consent

- **No row means in** (`promo.optouts`, one row an account, as the clips' `opt_outs`). Auth and player never hear of
  it.
- **At sign-in, a ticked box: "Yes, I want to receive marketing updates".** Unticked, the page sends
  `SetEmails(false)` once the sign-in lands: after the Google or Discord return (the choice kept in the tab's session
  storage across the redirect) and after the emailed code. **A ticked box writes nothing**, so a returning player who
  once said no stays at no. Every place the sign-in buttons show carries the box.
- **In You, a switch: Marketing emails**, beside the clips' switch, for a signed-in account that holds an address.
- **Every marketing mail ends with Unsubscribe**, a link to `clickplanet.lol/emails?k=<key>`: a plain page with one
  button, **Stop marketing emails**, then "Done." and **Turn them back on**. A button, because mail scanners open links
  before people do.
- **Every marketing mail carries `List-Unsubscribe`** (`https://api.clickplanet.lol/promo/unsubscribe?k=<key>`) **and
  `List-Unsubscribe-Post: List-Unsubscribe=One-Click`** (RFC 8058), so Gmail and Yahoo show their own Unsubscribe; their
  POST stops the mails with no page.
- **The key** (`promo.keys`) is random, one per account, drawn the first time a mail needs it, and never expires: the
  link names no account and works for good. The key is the proof: `StopEmails(key)` and `ResumeEmails(key)` take no
  token.
- **An account asked deleted gets no mail**, and a forgotten one loses its row, its key, its sequences and its mailings.
  Promo hears `PlayerLeaving`, `PlayerReturned` and `PlayerForgotten` and takes each twice, late or out of order (the
  backend's [The composite layer](../apps/backend/docs/composite-layer.md)): a leaving and a return are kept with the
  time each was decided at, and the latest wins.

## The engine

**Who may enter is code; everything else is data.** A new audience is a PR; a new sequence over an existing audience
is an edit. A general engine with conditions written as expressions (CEL) was weighed and dropped: every fact would
still need code to fetch it, and expressions are easy to get wrong through a form or a chat.

### Audiences

An **audience** names the accounts that may be in a scenario now, each with its **items**: the things a mail is about,
each with a name, a picture, a link and the moment it joined. A player leaves a scenario when the audience no longer
names it. One audience to start:

- **`flag-waiting`**: an account with a flag approved in the last 30 days, not paid for, whose name no other flag
  holds; its items are those flags. From flags' **`InternalService/ListUnpaidSubmissions(approved_after)`**: each such
  submission's id, account, name, public picture and approval time. Flags hears and asks no module still: the question
  names no mail.

### Scenarios

**A scenario is one audience and an ordered list of steps, each a wait and then a mail, with no branches**
(`promo.scenarios`, one document each, as missions keeps its rules: read whole, saved whole, checked at the save).

- **On or off.** Off, nobody enters and every sequence holds where it is.
- **`reenterAfter`** (7 days for `flag-waiting`): see [A player's sequence](#a-players-sequence).
- **Each step**: its **wait** (the first step's from the moment the sequence starts, each other's from the mail before
  it), **`lastCall`** (below), and its **words**.
- **The words, in four versions**: `one` and `several` (one item, or more), `saleOne` and `saleSeveral` (while a sale
  runs). Each version is a subject, a headline, a line, a button and a fine print. **Placeholders**, filled at each
  send as the teaser cards' are (`placeholders.Fill`): `{flag}` (the one item's name, in `one` versions alone),
  `{flags.count}`, `{sale.percent}` and `{sale.endsIn}` ("2 days", "5 hours", in sale versions alone). A placeholder a
  version cannot fill, or a brace that opens none, is refused at the save.
- **The words are kept per language**, English required. A mail goes in the language player keeps for the account
  (`GetLanguages`) when the scenario has words in it, else in English. The scenarios start with English alone.
- **`lastCall`**: a step that has not gone out goes out in a running sale's last 24 hours, whatever its own wait:
  earlier when it would fall after the sale, later when it would fall before its last day. Its sale versions may say
  "Last day".
- **An edit applies to each running sequence at its next step.** No version is kept. A sequence waiting on a step the
  edit removed ends (`step_removed`).
- **A step more than a day overdue is skipped**, never sent late: after a pause, "2 hours after the approval" never
  lands a week later. The next step waits from the skip.

### A player's sequence

**One row per account and scenario run** (`promo.sequences`): when it started, the step it reached, when the next is
due, and when and why it ended (`finished`, `left` (the audience no longer names it: every flag paid or taken),
`opted_out`, `bounced`, `leaving`, `step_removed`). **The round**, every 10 minutes (runner `promo-mails`):

1. **It reads each audience once**, and the sale (the shop's `GetSale`).
2. **It starts a sequence** for an account the audience names that has none running, if it never ran this scenario,
   or if it holds an item that joined after its last sequence ended and its last mail of this scenario is at least
   `reenterAfter` old. The sequence starts at its oldest new item's moment, so a flag approved days ago is due at once.
3. **A due sequence is checked**: the audience still names it (else it ends `left`), the account said no (`opted_out`),
   its address bounced (`bounced`), it is leaving (`leaving`). A step more than a day overdue is skipped.
4. **The cap holds it**: one marketing mail per account in any 24 hours, every scenario counted. A step the cap holds
   waits, and goes when the cap frees.
5. **The version**: one item or several, a sale or none; the language. The address from player (`GetEmail`): none, and
   the step is skipped.
6. **Kept, then sent** (`promo.mailings`, keyed by the sequence and the step): a crash between the two loses a mail and
   never sends one twice. The next step's due time is set, or the sequence ends `finished`.

### What no scenario changes

In code, out of any edit's reach, so a bad edit cannot spam anyone: **the opt-out, a bounced address, an account asked
deleted, and one marketing mail a day per account.** A **bounce** is an address Cloudflare answers as a permanent
bounce (`cpmail` tells it apart); promo keeps it (`promo.bounced`) and sends it no marketing mail again. The sign-in code
and support's mail still go to it.

### The operator's tools

`promo.v1.AdminService`, so each is a Claude tool through the connector (the backend's [Claude as a
connector](../apps/backend/docs/connector.md)):

- **`ListScenarios`**, and **`SaveScenario(scenario, dry_run)`**: the dry run answers what changes and the refusals,
  saving nothing.
- **`PreviewMail(scenario, step, version, account_id)`**: the subject, the HTML and the text, filled for a real player
  or with sample items.
- **`SendTestMail(scenario, step, version)`**: to the calling operator's own address, never counted or capped.
- **`ListMailings(since)`**: each mail, its player, its items, its step and version, sent, clicked, checkouts opened,
  paid, bounced. **`ListDueMails(within)`**: the mails due next.

The backoffice's page comes after the first slices.

## The first scenario: a flag waiting

Seeded by promo's migration, **on**, audience `flag-waiting`, `reenterAfter` 7 days:

| | wait | `one` subject | `several` subject | sale subjects |
|---|---|---|---|---|
| Step 1 | 2 hours | `{flag} is waiting!` | `Your flags are waiting!` | `−{sale.percent}% on {flag}`, `−{sale.percent}% on your flags` |
| Step 2, `lastCall` | 3 days | `Claim {flag} before someone else does` | `Claim your flags before someone else does` | `Last day: −{sale.percent}% on {flag}`, `Last day: −{sale.percent}% on your flags` |

- **The headline is the subject. The line**: "Approved. Pay and it goes on the map at its capital." ("they go … at
  their capitals" for several; the sale versions add "The sale ends in {sale.endsIn}."). **The button**: "Open my
  flag", "Open" on each row of several. **The fine print**: "Until it's paid, another player can take the name."
- **Each mail lists every item the audience names when it goes out**: a flag paid for or taken in between is left out,
  and with none left the player has left. No "the" before a name: "Claim the Kurdistan" reads wrong.
- **One item is the big card**: its picture, its name, one button. **Several are a row each** (picture, name, Open),
  five at most, then "and 2 more" linking to Your flags.
- **Only approved flags**: their name and picture passed the judge, so nothing unchecked goes in a subject line, and
  the picture is public already. A flag that waits on a person gets no mail.

## The mail

- **The letterhead** (`shared/cpletterhead`, beside `cpmail`; built, see the backend's
  [Shared](../apps/backend/docs/shared.md)): an HTML shell in the game's colours (`--ground`, `--panel`, `--ink`,
  `--gold`, `--action`, copied from the page's `packages/ui/src/tokens.css` with a comment naming it) and its plain-text twin, for
  every mail. Two bodies: **a letter** (the sign-in code, support's answers and letters) and **a card** (pictures, a
  headline, the red button, the fine print, Unsubscribe). Tables and inline styles; the wordmark is an image, since Gmail
  draws no web font; the hard shadow is a thick bottom border, which every client draws; `color-scheme: dark`.
- **The sale's look** is the page's sale nudge (the frontend's [Nudges](../apps/frontend/docs/nudges.md#the-sale)):
  black and gold, the cut on a gold tag, each plan's price crossed out beside the sale's (`GetSale` answers the plans and
  their prices), "Ends in {sale.endsIn}" written at the send. A mail shows no live clock.
- **From `ClickPlanet <news@clickplanet.lol>`, Reply-To `support@clickplanet.lol`**: a reply reaches the operator
  through the mailroom's forward of a stray (the [mailroom](../apps/mailroom/docs/mailroom.md)). Mail sent to `news@`
  itself is routed to the mailroom Worker by a Cloudflare Email Routing rule. Sent through Cloudflare with the token the
  codes use (`env://CLOUDFLARE_EMAIL_TOKEN`).
- **Each link is `clickplanet.lol/play?submission=<id>&m=<mail id>`**: the page opens that flag's pay page, after the
  sign-in buttons on a browser not signed in as its founder. The mail id is random. The page tells promo the first
  click (`EmailService/MailClicked(m)`), keeps `m` in the tab's session storage through the sign-in, and drops both
  from the address bar.

## The funnel

**Each mail reads sent → clicked → Stripe's page opened → paid.**

- **The shop takes an opaque `source` at `CreateCheckout`** (a short tag: letters, digits, `:` and `-`), keeps it on
  its checkout row (`shop.checkouts`) and in Stripe's metadata, and answers per source the checkouts opened and the ones
  paid (`InternalService/GetSourceFunnel(sources)`). It never learns what a source means.
- **The page sends `source: "mail:<m>"`** on a checkout opened in the visit the mail's link started. Another visit
  counts nothing.
- **Promo asks the shop** and shows the four steps in `ListMailings`. No tracking pixel: a mail opened says less than a
  flag paid. Teasers or anything else may tag their own sources later.
- **Decided in the build** (slice 4): a page paid is a week's page or a month's or a year's first invoice, never a
  renewal; each payment counts once whatever order Stripe tells it in; a refund later still counts it; the funnel is
  read from the shop when the operator asks, never kept by promo. See the backend's [A source's
  funnel](../apps/backend/docs/shop.md#a-sources-funnel).

## The slices

Each is one PR, on its own branch, in this order; each passing its app's checks alone.

0. **The taken name** (flags, the page). **Built 2026-11-30.** `GetPayable` refuses a submission that waits or is
   approved while another flag holds its name now (`catalog.ErrNameTaken`, `FailedPrecondition`); `ListMySubmissions`
   says so (`Submission.name_taken`); its paywall reads "Another flag took this name." with no plan, and "Send it under
   another name", a new submission beside the others (a change of one that waits). See the backend's [Paid
   time](../apps/backend/docs/flags.md#paid-time) and the frontend's [Flag
   submissions](../apps/frontend/docs/flag-submissions.md#step-2-the-paywall).
1. **The letterhead** (`shared/cpletterhead`, auth, support, the page's `static/mail/`). **Built 2026-11-30.** The
   shell, its two bodies, the wordmark's image (`npm run mail:wordmark`); the sign-in code and support's answers and
   letters moved onto it; `cmd/letterhead` mails a sample of each shape to one address. Before slice 3 ships, the owner
   looks at them in Gmail (web and iOS), Apple Mail and Outlook.
2. **Consent** (promo, the page, Caddy). **Built 2026-11-30.** `promo.optouts` and `promo.keys`; the public
   `promo.v1.EmailService` (`GetEmails`, `SetEmails`, `StopEmails`, `ResumeEmails`); `POST /promo/unsubscribe` on the
   public listener (a plain handler there, `props.HTTP`, new in cpbootstrap); player's three facts heard
   (`promo.departures`); promo depends on player. The page: the box at sign-in, the switch, `/emails`. How it works:
   the backend's [Promo](../apps/backend/docs/promo.md#the-marketing-emails-consent), the frontend's
   [Sign-in](../apps/frontend/docs/sign-in.md#the-marketing-emails) and [Pages and
   routes](../apps/frontend/docs/routes.md). What it left to slice 3 (drawing a key, the accounts asked deleted before
   its deploy) slice 3 built.
3. **The engine and a flag waiting** (flags, the shop, promo, player, the page, `deploy/`). **Built 2026-12-01.** The key
   drawn the first time a mail needs it; the accounts leaving before slice 2's deploy asked of player at each round
   (`player.v1.InternalService/GetLeaving`); flags' `ListUnpaidSubmissions`; the shop's `InternalService/GetSale` and the
   pinned rule's change (`TestTheShopSpeaksTheFlagsLanguageAloneAndPromoAloneSpeaksTheShops`); promo's audiences,
   scenarios, sequences, mailings, bounces (`cpmail.ErrBounced`), the round and the cap, the admin calls, `MailClicked`,
   the seeded scenario and `promo.emails` in the configuration; the page's `?submission=&m=` and `?flags=mine`. Two
   things the design left open, decided in the build: a several version has a sixth field, `more` ("and {flags.more}
   more"), and the footer, the sale box and the plans' names are the game's words, in English, out of an edit's reach.
   How it works: the backend's [The marketing mails](../apps/backend/docs/promo-mails.md), [The flags
   module](../apps/backend/docs/flags.md#the-flags-that-wait) and [The shop](../apps/backend/docs/shop.md), the
   frontend's [Flag submissions](../apps/frontend/docs/flag-submissions.md#a-mails-link).
4. **The funnel** (the shop, the page, promo). **Built 2026-12-01.** `source` at the checkout (1 to 64 letters, digits,
   `:` and `-`), kept on the page (`shop.checkouts.source`), in Stripe's metadata beside the order's and on the payment
   of the page (`shop.payments.source`), and `InternalService/GetSourceFunnel`; the page carries `m` to every checkout
   of the visit as `mail:<m>`; `ListMailings` reads the funnel (`checkouts_opened`, `paid`). How it works: the
   backend's [The shop](../apps/backend/docs/shop.md#a-sources-funnel) and [The marketing
   mails](../apps/backend/docs/promo-mails.md#the-funnel), the frontend's [The
   shop](../apps/frontend/docs/shop.md#a-mails-visit).
5. **The backoffice's page** for the mailings and the scenarios. Later, when the owner asks.

**Before slice 3 ships**: Cloudflare sends from `news@clickplanet.lol` for the account's sending domain, and an Email
Routing rule hands mail sent to `news@` to the mailroom Worker. **Both done 2026-12-01.** The sending domain
`clickplanet.lol` was onboarded already, and the REST API takes any sender on it, so `news@` needed nothing added. The
rule "news replies to the mailroom" mirrors `support@`'s (the
[mailroom](../apps/mailroom/docs/mailroom.md#cloudflare-set-up)), and the backend answers a mail to `news@` as a stray,
which the Worker forwards to the operator. The test mail went from `ClickPlanet <news@clickplanet.lol>`, Reply-To
`support@`, to the address of one of the operator's own test notes, and the mailroom kept it in that note's
conversation. No player was mailed.
