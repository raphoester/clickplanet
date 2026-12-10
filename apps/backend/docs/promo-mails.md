# The marketing mails (`internal/promo/`)

Promo's engine that sends every marketing mail, from scenarios the operator edits as data. The design and the owner's
decisions are [Marketing emails](../../../docs/emails.md); the consent the mails read is
[Promo](promo.md#the-marketing-emails-consent).

## Audiences

- **An audience is code**: it names the accounts that may be in a scenario now, each with its items (the things a mail
  is about). A player leaves a scenario when the audience no longer names it.
- **`flag-waiting` names the flags approved in the last 30 days, not paid for, whose name no other flag holds**, from
  flags' `ListUnpaidSubmissions`. That list is held to what `GetPayable` sells, so a mail never offers a flag that
  cannot be paid for.
- **Only approved flags**: their name and picture passed the judge or the operator, so nothing unchecked goes into a
  subject line. A flag that waits on a person gets no mail.

## Scenarios

- **A scenario is one audience and an ordered list of steps, each a wait and then a mail, with no branches.** One
  document each, read whole, saved whole and checked whole at each save, as missions keeps its rules.
- **Off, every sequence holds where it is**: no check, no skip, no end.
- **Four versions per language**: one item or several, with or without a running sale. English is required. A mail goes
  in the account's language when the step has words in it, else in English.
- **A placeholder a version cannot fill, or a brace that opens none, is refused at the save**, with every other refusal
  at once.
- **`lastCall`: while a sale runs, a step not sent yet goes in the sale's last 24 hours**, earlier or later than its
  wait. So its sale versions may say "Last day".
- **An edit applies to each running sequence at its next step.** No version is kept: the due time is computed each round
  from the scenario as it is. A sequence waiting on a step the edit removed ends.

## A player's sequence

- **One sequence of an account and a scenario runs at a time** (a unique index on the ones not ended).
- **It starts at its oldest new item's moment**, so a flag approved days ago is due at once.
- **It enters again only for an item that joined after its last sequence ended**, and only once its last mail of this
  scenario is `reenterAfter` old (7 days for `flag-waiting`).

## The round

Every 10 minutes, runner `promo-mails`.

- **`rounds.Plan` decides, and decides nothing it did not read.** The round reads everything first: the scenarios, the
  sale, each audience, the sequences, the last mails, the opt-outs, and who is leaving.
- **A step more than a day overdue is skipped, never sent late**: after a pause, "2 hours after the approval" must never
  land a week later. The next step waits from the skip. **No step is overdue before the round started its sequence, nor
  while the cap held it**, so the backlog is mailed at the first round and not skipped.
- **Each mail lists every item the audience names when it goes.** A flag paid for or taken in between is left out.
- **Kept, then sent.** The mailing is kept and the sequence moved on in one transaction, then the mail is sent. A crash
  between the two loses a mail and never sends one twice. A mailing is keyed by its sequence and step.
- **A send that failed is never sent again**: it may have gone. It is kept `failed` and logged at Error.
- **The logs never hold an address.**

## What no scenario changes

In code, out of any edit's reach, so a bad edit cannot spam anyone:

- **The opt-out.** An account that said no gets none, and its sequence ends.
- **A bounce.** An address Cloudflare answers as a permanent bounce (`cpmail.ErrBounced`) gets no marketing mail again.
  The sign-in code and support's mail still go to it.
- **An account asked deleted.** Promo keeps its own record of player's facts, **and also asks player at each round**
  (`GetLeaving`): promo's groups started after the stream trim had dropped the older `PlayerLeaving`s, so they never
  heard the accounts asked deleted before.
- **One marketing mail per account in any 24 hours**, every scenario counted. A step the cap holds waits.
- **Every mail's way out**: the Unsubscribe link and the one-click headers.

## The mail

- **Written on the letterhead's card**, from `ClickPlanet <news@clickplanet.lol>`, Reply-To `support@clickplanet.lol`.
- **The footer, the sale box's words and the plans' names are the game's, in English**: no scenario edits them, so no
  edit removes the way out.
- **The key is drawn the first time a mail needs it.** The store keeps the first key drawn, so two mails at once share
  one.
- **The sale price is the full price less the percent, rounded to the cent as Stripe rounds it.**

## The operator's calls

`promo.v1.AdminService`, each one a Claude tool.

- **`SaveScenario` has a dry run**: what would change, every refusal, and the running sequences that would end. It saves
  nothing.
- **`SendTestMail` goes to the calling operator's own address**, with the operator's own key, never kept, counted or
  capped. It needs an operator, so it fails on the console listener.
- **`ListDueMails` reads the due time through the round's own rule** (the wait, `lastCall`, the sale), not a plain
  query.

## A click

- **`MailClicked` is public with no token.** The first click is kept; a later one, or an id no mail holds (a test mail),
  keeps nothing.

## The funnel

- **`ListMailings` asks the shop once for the funnel of every mail it lists.** A shop that fails fails the read: zeros
  would read as a funnel that sold nothing.
- **A page opened twice in one visit counts two**, and two flags paid from one mail count two.

## An account forgotten

- **`PlayerForgotten` takes the account's sequences, mailings and bounced addresses with it**, each on its own group.
- **Accepted gap**: flags keeps a deleted account's submissions, so an audience could name a forgotten account. Only an
  operator's approval, by hand, of a leaving account's flag in its grace period can do it. The round then finds no
  address and sends nothing.

## To stop every mail at once

1. `SaveScenario` with `on` false: every sequence holds where it is.
2. Or set `promo.emails.delivery: log` and deploy: each mail is written to the log.
