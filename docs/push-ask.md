# The push ask

**A fake door: before any web push or a Google Play app is built, the game asks its own players whether they want an
alert on their phone when their land is attacked.** No alert is sent and the browser's permission prompt is never
shown. Built 2026-12-04, to run about two weeks; **ended after five days**: 71% of 127 accounts said yes (Android 53 of
75), over the 20% bar, and the owner approved real web push on 2026-12-09 ([Web push](web-push.md)). The card stays,
as the real ask: its yes now leads to the browser's prompt.

## Why

The owner doubts players accept notifications from a website. Chrome measured about 21% of notification prompts
accepted on Android in 2020, but there is no number for teenagers on a web game. So the game asks first.

## The decision rule

Read the share of yes among the accounts shown the card, after about two weeks, on Android first:

- **Under about 5% yes**: drop web push and the app idea.
- **20% or more**: build web push on Android.
- In between: the owner decides; the device split says where.

## What the player sees

- **When**: once a page, right after the moment "France is under attack" ends (8 s), the frontend's
  `useUnderAttack` signal: the flag the player took a tile for in this page loses ground on the board (see the
  frontend's [Discord pings](../apps/frontend/docs/discord-alerts.md)). It was picked because it already exists, fires
  once a page, and only for a player who plays. `usePushAsk` (`src/app/alerts/`) waits for that news to leave the news
  line, then asks the server.
- **What**: a line on the news line (`PushAsk`, news kind `push`): "Alert me when someone attacks my land?", Yes, No
  and a close. It stays until one is pressed; a newer news line passes over it and it comes back after. Yes says
  "Thanks, coming soon" for 3 s. No and the close remove it.
- **Who**: the server decides (`AskPush`): an account, a guest too, made on an earlier UTC day than today, never once
  answered, shown at most twice, and never twice on one UTC day. So a card closed with no answer comes back once, on a
  later day, and never after a yes or a no.
- **The device** is the browser's own word (`deviceOf`, `src/domain/device.ts`): Android, iPhone, desktop, or other (an
  iPad, which says it is a Mac with touch, or another phone). Sent with each step.
- In fake mode, `askPush()` in the console tells the attack, and the card follows its moment.

## What the server keeps

**It extends the one tracking mechanism there is, auth's arrivals**: the same module, the same path (the browser says,
auth keeps it, an admin count read, the Lab shows it). An arrival is one per account at its creation, so the steps are
not arrivals: they have a table of their own beside them.

- **`auth.push_asks`**: `id`, `account_id` (`NULL` once anonymized), `step` (enum `push_ask_step`: `shown`, `yes`,
  `no`, and since 2026-12-09 `granted` and `denied`), `device` (enum `device`: `android`, `iphone`, `desktop`,
  `other`), `reask` (since 2026-12-09, below), `taken_at`. Migrations `20261204120000_push_asks` and
  `20261209101257_push_permission`. The package is `internal/auth/internal/pushasks/`: the rule is `Asked.Shown`,
  `Asked.Answered` and `Asked.Permitted`, the account's age `accounts.Account.Returning`.
- **`auth.v1.AuthService/AskPush(device)`** answers `asked` and keeps a `shown` step when it asks;
  **`AnswerPush(device, yes)`** keeps a `yes` or a `no`, FailedPrecondition for an account never shown it or answered
  already. Both read the session cookie, as every call of auth's; the account's steps are read under an advisory lock,
  so two tabs at once show it once.
- **`AnswerPermission(device, granted)`** (since 2026-12-09) keeps the browser's answer to its own prompt, which the
  page shows after a yes: `granted` or `denied`, once per yes, FailedPrecondition when the last answer is no yes or the
  browser's answer was told already. A prompt the player closed with no answer tells nothing.
- **The re-ask** (since 2026-12-09): an account whose yes no browser answer followed (every yes of the fake door,
  which showed no prompt, and a prompt closed since) is shown the card once more, a single time, on a later UTC day than
  its last step, answered or not. Its steps (`shown`, `yes` or `no`, then `granted` or `denied`) are kept with
  `reask` true, so the fake door's numbers stay as they were and the re-ask counts apart. A no, or a yes the browser
  answered, is never asked again.
- **Only a page that asks the browser re-asks** (`AskPushRequest.prompts`): the fake door's page sends no `prompts`,
  so while it is live a yes is never shown the card again, and the single re-ask waits for the page that can turn
  push on. Before, the fake door's page spent it on a card with no prompt.
- **The page asks only while push is offered** (`alerts.v1.AlertsService/GetPushOffer`): auth knows nothing of the
  alerts' switch.
- **An account deleted keeps its steps, with no account** (`anonymize_push_asks_usecase`, consumer group
  `auth-push-asks-accounts`), so a count never shrinks.

## Reading it

- **`auth.v1.AdminService/CountPushAsks(since, until)`**: the accounts that took each step on each device in the
  window, the re-ask's apart (`PushAskCount.reask`). An account shown on two devices counts on each; an anonymized step
  counts as one account.
- **Old tabs and the new steps**: no page decodes `PushAskStep` but the backoffice's Lab, through this count, and
  `pushAskRowsOf` sums only the steps it knows: a step added later is left out, never a loop (see the frontend's
  old-tab rule).
- **The backoffice's Lab**, "Push ask": the first ask and the re-ask, each a row per device and all with shown, yes,
  no, yes / shown, granted, denied and granted / yes; a day picked before 2026-12-09 adds the fake door's shown, yes
  and no up to that day in a table of its own, so its yes never weighs on granted / yes; and the alerts sent and opened
  (see the backoffice's [The Lab](../apps/backoffice/docs/lab.md#the-push-ask)).
- **Claude** calls it as `auth_count_push_asks`.

## When it ended

The fake door ended on 2026-12-09. The card, the table and the read stay: the card is the real ask now, and since the
web push PR 2 its yes opens the browser's prompt.
