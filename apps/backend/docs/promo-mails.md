# The marketing mails (`internal/promo/`)

**Slices 3 and 4 of [Marketing emails](../../../docs/emails.md), built 2026-12-01: the engine, its first scenario, a
flag approved and never paid for, and each mail's funnel.** Every marketing mail goes out through promo, from scenarios the operator edits as data.
Who may enter a scenario is code (an audience); everything else (its waits, its words, on or off) is data. **Live at
once**: the owner chose no dry run, and the deploy mails every account whose flag waits, from the last 30 days, at its
first round. The consent the mails read (the opt-out, the keys, the departures) is [Promo](promo.md#the-marketing-emails-consent).

```
internal/promo/internal/
  audiences/                     Name (FlagWaiting), Item, Members, the Audience port: who may be in a scenario now
    rpc_flags_waiting/           flag-waiting, from flags.v1.InternalService/ListUnpaidSubmissions
  scenarios/                     Scenario, its Snapshot (Restore checks it whole, Refusals), Kind (the four versions),
                                 Tag, Version (Filled), Due, Words, Changes; MemoryStore and TestFlagWaiting (testing)
    scenariomessage/             a scenario as promo.v1.Scenario, and back: the wire's form and the stored document
    postgres_scenario_store/     promo.scenarios, each one's protojson
    usecases/save_scenario_usecase/   the dry run's changes and refusals, or the save
  sequences/                     Sequence (Start, Moved, Closed), EndReason, Entry; MemoryStore (testing)
    postgres_sequence_store/     Running, LastEnded, Save (ErrRunning), Forget
    usecases/forget_sequences_usecase/
  mailings/                      MailID, Mailing, Outcome; MemoryStore (testing)
    postgres_mailing_store/      Keep (once per sequence and step), Settle, Click, LatestSince, LatestByEntry, Forget
    usecases/click_mail_usecase/  usecases/forget_mailings_usecase/
  bounces/                       Of (the address in lower case), the Store port; MemoryStore (testing)
    postgres_bounce_store/  usecases/forget_bounces_usecase/
  sales/                         Sale: its percent, its end, EndsIn ("2 days"), Look (the letterhead's sale box)
    rpc_shop_sale/               the shop's InternalService/GetSale
  departures/                    Either: promo's own record of player's facts, or player asked at the send
    rpc_player_leaving/          player.v1.InternalService/GetLeaving
  keys/usecases/draw_key_usecase/   an account's Unsubscribe key, drawn the first time a mail needs it
  rounds/                        Plan: what a round decides from what it read; DueWithin; Cap, Overdue
    usecases/run_round_usecase/  Execute (a round), Runner (promo-mails)
    usecases/list_due_usecase/   the mails due next
  mails/                         Links, Letter, Compose: a step's words on the letterhead's card, with the headers
    rpc_player/                  an account's address (GetEmail) and language (GetLanguages), from player
    uuid_ids/                    a random id per sequence and per mail
    usecases/write_mail_usecase/  usecases/send_test_mail_usecase/
  promov1controller/             list_scenarios_handler/scenarios_query, save_scenario_handler, preview_mail_handler,
                                 send_test_mail_handler, list_mailings_handler/mailings_query (its funnel from the
                                 shop's GetSourceFunnel, rpc_shop_funnel), list_due_mails_handler, mail_clicked_handler
```

## Audiences

**An audience names the accounts that may be in a scenario now, each with its items**, the things a mail is about: an
id, a name, a public picture, the page that opens it, and the moment it joined (`audiences.Item`). A player leaves a
scenario when the audience no longer names it. An audience is code, read once per round: a new one is a PR.

- **`flag-waiting`** (`rpc_flags_waiting`): flags' `InternalService/ListUnpaidSubmissions(approved_after)`, 30 days
  back. Each submission approved at that moment or later and not opened, with no time paid, whose name no other flag
  holds now (see [The flags module](flags.md#the-flags-that-wait)), is an item of its founder's: its name and its
  picture (public since its approval, a PNG on the media domain), `/play?submission=<id>` on the page's origin, joined
  at its approval. The newest first. Its "and N more" opens `/play?flags=mine`, Your flags. Flags names no mail and
  still hears and asks no module.
- **Only approved flags**: their name and picture passed the judge or the operator, so nothing unchecked goes in a
  subject line. A flag that waits on a person gets no mail.

## Scenarios

**A scenario is one audience and an ordered list of steps, each a wait and then a mail, with no branches**
(`promo.scenarios`, one document each: `promo.v1.Scenario` as protojson, read whole and saved whole, checked whole at
each save, as missions keeps its rules).

- **On or off.** Off, nobody enters and every sequence holds where it is: no check, no skip, no end.
- **`reenterAfter`**: see [A player's sequence](#a-players-sequence). 0 to 365 days.
- **1 to 10 steps**, each with its **wait** (0 to 90 days: the first step's from the moment the sequence starts, each
  other's from the mail before it, or from its skip), **`lastCall`**, and its **words**.
- **The words are kept per language tag** (`en`, `fr`, `pt-BR`, as the page names them), **English required**. A mail
  goes in the language player keeps for the account (`GetLanguages`) when the step has words in it, else in English,
  and the mailing keeps the one it went in (`Scenario.Words`).
- **Four versions per language**: `one` and `several` (one item, or more), `saleOne` and `saleSeveral` (while a sale
  runs) (`scenarios.KindOf`). Each is a subject (1 to 120 characters), a headline (1 to 120), a line (1 to 400), a
  button (1 to 30), a fine print (0 to 300), and in the several versions alone **`more`** (1 to 60, "and {flags.more}
  more"), the link to the items past the five a mail lists. A subject is one line. The lengths count a placeholder as
  it is written.
- **Placeholders**, `{path}` as the teaser cards' (`Version.Filled`): `{flags.count}` in every version, `{flag}` (the
  one item's name) in `one` and `saleOne` alone, `{sale.percent}` and `{sale.endsIn}` ("2 days", "5 hours") in the
  sale versions alone, `{flags.more}` in `more` alone. **A placeholder a version cannot fill, or a brace that opens
  none, is refused at the save**, with every other refusal at once (`Snapshot.Refusals`). A filled subject is one
  line whatever a name holds.
- **`lastCall`** (`Scenario.Due`): while a sale runs, a step not sent yet goes in the sale's last 24 hours whatever its
  wait: earlier when its wait would fall at or after the sale's end, later when it would fall before its last day.
  Its sale versions may say "Last day", since a sale running makes it that day. With no sale, its wait.
- **An edit applies to each running sequence at its next step.** No version is kept: the due time is computed each
  round from the scenario as it is, so a wait changed moves every sequence waiting on that step. **A sequence waiting
  on a step the edit removed ends** (`step_removed`) at the next round.

## A player's sequence

**One row per account and scenario run** (`promo.sequences`): when it started (its oldest new item's moment, so a flag
approved days ago is due at once), when the round started it (`entered_at`), the step it waits on, the moment that
step's wait counts from (`waits_from`), and when and why it ended: `finished` (its last step went, or was skipped),
`left` (the audience no longer names it: every flag paid for or taken), `opted_out`, `bounced`, `leaving`,
`step_removed`. **One sequence of an account and a scenario runs at a time** (`sequences_running`, a unique index on
the ones not ended; `ErrRunning`).

**It enters** when the audience names the account and none of its sequences of this scenario runs: if it never ran
this scenario, or if it holds an item that joined after its last sequence ended and its last mail of this scenario
is at least `reenterAfter` old (7 days for `flag-waiting`), or it was sent none (`Facts.startOf`).

## The round

**Every 10 minutes** (`promo.emails.interval`), runner `promo-mails`, the first round at the boot. A round
(`run_round_usecase`) reads, once each: the scenarios, the sale (the shop's `GetSale`), each audience a scenario that is
on names, the sequences running, each entry's last end and last mail, each account's latest mail of the last 24 hours,
every opt-out, and who is leaving among every account it may touch. **`rounds.Plan` decides, and decides nothing it
did not read**:

1. **It starts the sequences** that enter (above).
2. **A due sequence is checked**, the most overdue first: the audience still names it (else it ends `left`), the
   account said no (`opted_out`), it is leaving (`leaving`). A sequence not due is not checked.
3. **A step more than a day overdue is skipped**, never sent late, and the next waits from the skip. **No step is
   overdue before the round started its sequence**, so the backlog is mailed at the first round and not skipped, **nor
   while the cap held it**: overdue counts from the latest of its due time, the sequence's entry and the cap's end.
4. **The cap**: one marketing mail per account in any 24 hours, every scenario counted, the mails of this round too.
   A step the cap holds waits, and goes when the cap frees.
5. **The version**: one item or several, a sale or none (`KindOf`), and the language (`GetLanguages`, asked once for
   the round's mails). Each mail is about every item the audience names when it goes: a flag paid for or taken in
   between is left out, and with none left the player left.
6. **The address** (player's `GetEmail`): none, and the step is skipped. An address kept as bounced ends the sequence
   `bounced`.
7. **Kept, then sent**: the mailing is kept and the sequence moved on (to its next step, waiting from now, or ended
   `finished`) in one transaction, then the mail is sent. **A crash between the two loses the mail and never sends one
   twice.** A mailing is keyed by its sequence and its step: a step kept already keeps nothing again, sends nothing,
   and moves its sequence on. **What came of the send is kept on the mailing**: `sent`, `failed` (Cloudflare refused
   it or could not be reached: it may have gone, so it is never sent again, and the round logs it at Error), or
   `bounced`. A mailing with no answer kept stays `kept`.

A round logs what it did at Info ("a round of the marketing mails": started, ended, skipped, held, sent, failed,
bounced, unaddressed), and each mail ("a marketing mail": its id, account, scenario, step, version, language,
outcome), never an address. A round that fails is logged at Error and the next one tries again: nothing was kept for
a mail that was not written.

## What no scenario changes

In code, out of any edit's reach, so a bad edit cannot spam anyone:

- **The opt-out** (`promo.optouts`): an account that said no gets none, and its sequence ends.
- **A bounce**: Cloudflare's answer that an address bounced for good is `cpmail.ErrBounced` (see [Shared](shared.md)).
  Promo keeps the address, in lower case, with the account whose mail bounced (`promo.bounced`), and sends it no
  marketing mail again. The sign-in code and support's mail still go to it.
- **An account asked deleted**: leaving by promo's own record of player's facts (`promo.departures`), or by player
  asked at the send (`InternalService/GetLeaving`, once per round for every account it may touch, `departures.Either`).
  **Player is asked because promo did not hear the accounts asked deleted before 2026-11-30's deploy**: its groups read
  what was left of player's streams. So no mail goes to an account whose player asked it deleted, whenever it did.
- **One marketing mail a day per account** (`rounds.Cap`).
- **Every mail's way out**: the Unsubscribe link and the one-click headers (below).

## The mail

**`mails.Compose` writes a step's version on the letterhead's card** (`cpletterhead.Card`, see [Shared](shared.md)): the
headline, the line, one item as the big card with its button, or several as a row each with theirs, five at most then
`more` linking to the audience's page of every item, the fine print, and in a sale version the sale's box
(`sales.Sale.Look`: the cut on a gold tag, each plan's price crossed out beside the sale's, "Ends in 2 days", written
at the send).

- **Every link carries the mail's id**, `m=<mail id>`: `clickplanet.lol/play?submission=<id>&m=<mail id>` and
  `/play?flags=mine&m=<mail id>`. The id is random (a UUID) and names no account. The page keeps it for the visit, and
  tags each checkout of the visit with it (see [The funnel](#the-funnel)).
- **From `ClickPlanet <news@clickplanet.lol>`, Reply-To `support@clickplanet.lol`** (`promo.emails`), so a mail marked as
  spam weighs less on the sign-in codes, and a reply reaches the operator through the mailroom's forward of a stray.
- **Every marketing mail ends with Unsubscribe**, `clickplanet.lol/emails?k=<key>`, under "You get this mail because
  you play ClickPlanet with this address.", and carries **`List-Unsubscribe: <https://api.clickplanet.lol/promo/unsubscribe?k=<key>>`
  and `List-Unsubscribe-Post: List-Unsubscribe=One-Click`** (RFC 8058).
- **The key is drawn the first time a mail needs it** (`draw_key_usecase`: 128 random bits, `keys.Draw`; the store keeps
  the first one drawn for an account, `Drawn`, so two mails at once keep one).
- **The footer, the sale box's words and the plans' names are the game's, in English**: no scenario edits them, so no
  edit removes the way out. A language with words of its own still reads them in English.
- **Prices** are written from the shop's plans: `€4.00`, `$9.99`, `60.00 CHF`; the sale's price is the full one less
  the percent, rounded to the cent as Stripe rounds it.

## The operator's calls

`promo.v1.AdminService`, on the console and admin listeners, so each is a Claude tool through the connector (see
[Claude as a connector](connector.md); a method's comment is its description): `promo_list_scenarios`,
`promo_save_scenario`, `promo_preview_mail`, `promo_send_test_mail`, `promo_list_mailings`, `promo_list_due_mails`.

- **`ListScenarios`**: every scenario as kept, by name, and the audiences a scenario may name (`scenarios_query`, the
  documents themselves).
- **`SaveScenario(scenario, dry_run)`**: a new scenario, or the one of its name replaced whole. The dry run answers
  what would change (`scenarios.Changes`, one line each: "step 1 wait: 2h0m0s → 1h0m0s", "step 2 removed"), every
  refusal, the running sequences that would read it and those of them that would end; it saves nothing. Without it,
  `InvalidArgument` names every refusal.
- **`PreviewMail(scenario, step, version, language, account_id)`**: the subject, the HTML and the text, as the step
  would go now: filled with the items the audience names for the account (`FailedPrecondition` for an account it names
  none for), or with samples (seven of the page's own flags, so a several version shows its five rows and "and 2
  more"), the running sale or a sample one (half off for two days). Nothing is sent or counted. A preview for an
  account draws its key; one with samples links to a key nobody holds. `NotFound` for no such scenario or step.
- **`SendTestMail(scenario, step, version, language)`**: the same with samples, to **the calling operator's own
  address** (player's `GetEmail` of the account the admin gate let in), with the operator's own key: never kept,
  counted or capped. `FailedPrecondition` for an operator with no address, or on the console listener, which has no
  operator.
- **`ListMailings(since)`**: every mail kept since a moment, the newest first, 500 at most: its id, account, scenario,
  step (1 for the first), version, language, items, when it was kept, its outcome, its first click, and its funnel:
  the Stripe pages its visits opened and the ones paid (`checkouts_opened`, `paid`; `mailings_query`, see [The
  funnel](#the-funnel)).
- **`ListDueMails(within)`**: each running sequence's step due within the window (up to 30 days), the due ones too, by
  its due time and whether a sale's last day moved it. **Not a plain query**: the due time is a rule (the wait,
  `lastCall`, the sale), read through `rounds.DueWithin` with the scenarios and the sale as they are now. The cap, the
  opt-out, the audience and the address are the round's, when each one is due.

## A click

**`EmailService/MailClicked(mail_id)`, public, with no token**: the page tells it when a mail's link opens (the
frontend's [Flag submissions](../../frontend/docs/flag-submissions.md#a-mails-link)). The first click is kept on the
mailing (`clicked_at`); a later one changes nothing, and an id no mail holds keeps nothing (a test mail's link, a link
opened again): twice is once. `InvalidArgument` for an id that is not a UUID. Caddy routes it already, with the game's
CORS (`/promo.v1.EmailService/*`).

## The funnel

**Each mail reads sent → clicked → Stripe's page opened → paid** (slice 4, 2026-12-01). Sent is the mailing's outcome,
clicked its first click (above); the last two are the shop's.

- **The page tags each checkout of the visit a mail's link started** with `source: "mail:<mail id>"`
  (`MailID.Source()`; the frontend's [The shop](../../frontend/docs/shop.md#a-mails-visit)): the tab keeps `m` through
  a sign-in and Stripe's page, and another tab or visit sends none. So a page opened twice in one visit counts two, and
  two flags paid from one mail count two.
- **`ListMailings` asks the shop once** for the sources of every mail it read (`rpc_shop_funnel`,
  `shop.v1.InternalService/GetSourceFunnel`) and fills each mail's `checkouts_opened` and `paid`. The shop counts a
  page paid once, whatever order Stripe tells it in, and a refund later still counts it (the backend's [A source's
  funnel](shop.md#a-sources-funnel)). A source the shop answers nothing for counts none. **A shop that fails fails the
  read**: zeros would read as a funnel that sold nothing.
- **Promo keeps no copy of it**: the shop's count is read when the operator asks, so nothing waits on the order
  Stripe's events come in. No tracking pixel: a mail opened says less than a flag paid.

## An account forgotten

**Player's `PlayerForgotten` takes the account's sequences, its mailings and its bounced addresses with it**, each on a
group of its own, each a delete that finds nothing the second time: `promo-sequences-forgotten` (its mailings go with
its sequences: `ON DELETE CASCADE`), `promo-mailings-forgotten` and `promo-bounces-forgotten`, beside the opt-out's, the
key's and the departure's. The purge forgets an account 30 days after its player asked it deleted, and the round writes
nothing to it meanwhile: it reads it leaving.

- **What stays uncertain**: flags keeps a deleted account's submissions, so the audience could still name a forgotten
  account. It does not in practice: its flag was approved when it was sent, and a forget comes 30 days after the
  leaving, past the audience's 30 days. **Only an operator's approval by hand of a leaving account's flag, in its grace
  period, names a forgotten one**: the round then starts a sequence, finds no address (auth deleted the account), skips
  its steps and keeps the sequence ended `finished`, an account id and times. No mail goes.

## Kept

Migration `20261201125418_mails`: `scenarios(name, document, saved_at)` with the first scenario seeded on;
`sequences(sequence_id, account_id, scenario, started_at, entered_at, step, waits_from, ended_at, end_reason)`, one
running per account and scenario; `mailings(mail_id, sequence_id, step, account_id, scenario, version, language,
items, kept_at, outcome, clicked_at)`, unique by sequence and step; `bounced(address, account_id, bounced_at)`.

## The first scenario: a flag waiting

**Seeded by the migration, on, over `flag-waiting`, `reenterAfter` 7 days**, the words of [The first
scenario](../../../docs/emails.md#the-first-scenario-a-flag-waiting): step 1 two hours after the approval ("{flag} is
waiting!", "Your flags are waiting!", "−{sale.percent}% on {flag}", "−{sale.percent}% on your flags"), step 2 three
days after it, a last call ("Claim {flag} before someone else does", "Claim your flags before someone else does", "Last
day: −…"). The headline is the subject; the line "Approved. Pay and it goes on the map at its capital." ("they go … at
their capitals" for several; the sale versions add "The sale ends in {sale.endsIn}."); the button "Open my flag", "Open"
on each row of several; the fine print "Until it's paid, another player can take the name." ("Until they're paid,
other players can take the names." for several); `more` "and {flags.more} more". `scenarios.TestFlagWaiting` holds the
same words, and the store's test holds the seed to it.

## Configuration

`promo.emails` (see [Configuration](configuration.md)), a `cpmail.Config` as `support.email`, squashed: `delivery`
(`log` unless set: each mail is written to the log, and the boot warns), `from` (`news@clickplanet.lol`), `fromName`
(`ClickPlanet`), `cloudflare.accountId` and `cloudflare.apiToken`, beside `replyTo` (`support@clickplanet.lol`),
`oneClickURL` (`https://api.clickplanet.lol/promo/unsubscribe`) and `interval` (10m). The page's origin is
`httpServer.allowedOrigin`. Production sends through Cloudflare with `env://CLOUDFLARE_EMAIL_TOKEN`, the codes' token
(`deploy/vps/backend.yaml`); the local stack and the example write to the log.

## The deploy

- **Live at once**: the first round after the deploy mails every account with a flag approved in the last 30 days and
  never paid for, one mail each (the cap), in English. A flag approved more than two hours before gets step 1 at once;
  its step 2 follows three days later, or on a running sale's last day.
- **Cloudflare, done 2026-12-01**: the sending domain `clickplanet.lol` sends from any address on it, so `news@` needed
  nothing; an Email Routing rule hands mail sent to `news@` to the mailroom Worker, which forwards it to the operator
  as a stray (the [mailroom](../../mailroom/docs/mailroom.md#cloudflare-set-up)).
- **Before it ships**, the owner looks at the letterhead's card in Gmail (web and iOS), Apple Mail and Outlook
  (`cmd/letterhead`, or `SendTestMail` for a step's own words), as slice 1 asks.
- **To stop every mail at once**: `SaveScenario` with `on` false (every sequence holds), or `promo.emails.delivery: log`
  and a deploy.

## Tests

- **The rules, on fakes** (`rounds/plan_test.go`): a flag approved enters and goes two hours later; the backlog is
  mailed at the first round and not skipped; re-entry with a new item once the last mail is a week old, and not with an
  old item or a mail six days old; a last call on the sale's last day, earlier and later, in the sale version; a step a
  day overdue skipped and the next waiting from the skip, the last one finishing, a day to the minute still going; the
  cap over every scenario, the most overdue first, and a step the cap held going when it frees; each end (left, opted
  out, leaving, step removed); a sequence not due not checked; off, nothing at all; the four versions. `due_test.go`
  pins the mails due next.
- **The scenario** (`scenarios`): the first scenario taken, every refusal named at once (a name, an audience, a wait,
  English missing, a tag, a placeholder a version cannot fill, a brace, a subject of two lines, a length, `more` where
  it is refused or missing), the due time and the last call, the language and its fallback, the fill, the changes.
- **The round on fakes** (`run_round_usecase`): a mail from news@ with its headers and its key drawn, kept and its
  sequence moved; nothing again at the next round; the last call three days later, then finished; the sale version;
  the player's language and English; a bounce kept, and the address mailed nothing after; a failed send kept failed
  and never sent again; a mail kept before a crash lost and not sent twice; no address skips; player's leaving and the
  opt-out send nothing.
- **The mail** (`mails`): the big card, its link carrying the mail, the Unsubscribe link and the headers; five rows and
  "and 2 more"; the sale's look. `sales`: the time left and the prices crossed out.
- **The operator's** (`write_mail_usecase`, `send_test_mail_usecase`, `save_scenario_usecase`): a preview of a player's
  items and its key drawn, of samples and the running sale, its refusals; a test mail to the operator alone; a dry run
  that saves nothing and says who ends, a save, a refusal. `mails_codes_test.go` pins the codes on the wire.
- **The stores and queries on postgres**: each store's contract on memory and postgres (a scenario whole, one sequence
  running per entry, the last end, a step kept once, the cap's read, a bounce in any case, each forget twice); the
  seed held to `TestFlagWaiting`; `ListScenarios` as saved; `ListMailings` since a moment with every version and outcome
  read back, the first click, and the shop's funnel asked once for the mails' sources (none asked for no mail, and a
  shop that fails failing the read); the keys drawn once.
- **The listeners**: each forget told twice, and an account promo never mailed (`forget_*_usecase`).
- **The adapters**: flag-waiting from flags' answer, the shop's sale and funnel, player's address, language and
  leaving.
- **The smoke test** `TestAFlagWaitingIsMailedAndItsFirstClickKept` (`e2e/mails_test.go`): a player linked with an
  address, its submission approved three hours ago, mailed by the seeded scenario at the next round (flags, the shop and
  player over the internal listener), read on the console listener, its link's click told on the public one with no
  token, and a page its visit opened (written in the shop's schema, the stack's shop being off) read back as the shop's
  count. The e2e stack runs a round every 100 ms, with the shop (off) and the page's and the media's origins.

## What is left

- **The words in other languages**: the scenario starts with English alone; the footer and the sale box are English
  in code.
- **The backoffice's page** for the mailings and the scenarios (slice 5).
