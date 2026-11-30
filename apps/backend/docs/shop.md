# The shop

**The founder pays for its flag's time on Stripe's own page as it sends the flag, before its review; the approval opens
the flag with that time, and a rejection is refunded** (step 4 of the regional flags, 2026-11-24; pay first since the
owner's word that day: a buyer who waits for the review to pay may change their mind). The shop sells three plans: a week at €4 paid once, a month at €10 and a year at €60
that renew, prices with VAT. It is **Stripe Managed Payments**: Stripe, through Link, is the merchant of record. It
charges the VAT, sends the receipts, and handles refunds and disputes. The shop keeps no name, address or card.

**Off by default.** With no Stripe key or no webhook secret (`shop.stripe`), `ListPlans` answers none, the page shows no
pay button, every call that would reach Stripe is `FailedPrecondition`, and Stripe's webhook endpoint is not served. The
operator's `OpenSubmittedFlag` stays, for flags sold by hand. Production sells: `deploy/vps/backend.yaml` names both
secrets and the live prices ([deploy/vps/README.md](../../../deploy/vps/README.md), "The shop").

## A module of its own

`internal/shop/`, its own schema (`shop`), its own proto package (`shop.v1`, the page's `ShopService`, and its facts in
`events.proto`, which only the shop hears), one postgres connection. **It is downstream of the flags**: it asks, calls
and hears the flags module in the flags' words, and no module hears or asks it
(`TestTheShopSpeaksTheFlagsLanguageAloneAndNoModuleSpeaksTheShops`).

- **Before a checkout it asks** `flags.v1.InternalService/GetPayable(account, target)`: may this account buy time for
  this submission or flag now? A submission: its founder alone, while it waits or once approved with no time paid and
  no flag of its name, or opened. A flag: its holder, or any account once its time ended (a claim, which makes the payer its holder; see the
  flags' [Holders and claims](flags.md#holders-and-claims)); never a removed one. The answer names every target whose
  time goes to the same flag (`same_flag`: the flag and the submission that opened it).
- **No second plan while a renewal runs, whoever bought it** (`renewals.NoneRenewing`, over the renewals of every
  target of `same_flag`): a second plan would charge the holder twice, and another player may not claim a flag whose
  renewal still runs, a `past_due` one too while Stripe tries the card again.
- **Each payment is the shop's own fact, and the shop's own subscriber calls the flags module for its time** (the
  owner, 2026-11-29; built 2026-11-30): see [The shop tells its payments and calls the
  flags](#the-shop-tells-its-payments-and-calls-the-flags). The flags module never hears the shop, so it stays upstream
  of all: planet, chat, scoring, player and alerts hear it.

- **A rejected flag is refunded** (`refund_rejected_usecase`, on the flags' `SubmissionRejected`, group
  `shop-refund-rejected`), the rejection being often the judge's while its buyer is on Stripe's page: first each page
  opened for it less than a day ago is closed (`POST /v1/checkout/sessions/{id}/expire`; Stripe refuses one paid or
  expired already with an `invalid_request_error`, which is no error), so the buyer cannot pay; then its renewals that
  may still charge are cancelled now (`DELETE /v1/subscriptions/{id}`; one
  cancelled already answers `resource_missing`, which is no error), then every payment for it still kept is refunded in
  full (`POST /v1/refunds`, idempotency key `refund-<intent>`; `charge_already_refunded` is no error). Stripe's
  `charge.refunded` then takes the time back as any refund does. A Stripe call that fails fails the event, which comes
  again, up to the dead letters, with "failed to refund a rejected flag" in the log: then the operator refunds by hand.

- **A payment the flags refuse is kept refused, then refunded**: see [A payment refused](#a-payment-refused). Such is
  a payment that lands after the rejection, its page closed a moment too late, a renewal Stripe charged late, after
  another player claimed the flag, or time held for an approval whose name a flag took since.

The flags' side is in [The flags module](flags.md#paid-time).

## The shop tells its payments and calls the flags

**The shop records what it decided in its own words, and its own subscribers call the flags module**, as [Asking another
module to change something: a call](composite-layer.md#asking-another-module-to-change-something-a-call) says (the
owner, 2026-11-29). Until 2026-11-30 the shop recorded the flags' commands, `flags.v1.GrantTime` and `TakeBackTime`, in
its own outbox, and heard the flags' `TimeRefused` to refund.

- **The facts** (`proto/shop/v1/events.proto`), each recorded in the transaction that keeps the payment:
  `PaymentReceived` (`pay_usecase`: the payment, its target, its plan, the buyer, `ordered_at`, its
  `starts_now_agreed_at`, which each renewal's invoice repeats, `paid_at`, and `lasts_until`, below);
  `PaymentTakenBack` (`take_back_usecase`: a refund in full or a dispute lost, of a payment paid or refused);
  `PaymentRefused` (`refuse_payment_usecase`, with the flags' why). Names in the shop's words: a payment is received,
  taken back or refused, as its `payment_state` says.
- **The calls**: `shop-grants` hears `PaymentReceived` and calls `flags.v1.InternalService/GrantTime`; `shop-take-backs`
  hears `PaymentTakenBack` and calls `TakeBackTime` (`deliver_time_usecase`, `recall_time_usecase`, through
  `rpc_grants`). **The idempotency key is the grant id, `stripe:` and the payment's id**, as the flags module kept it
  before: one per payment, each renewal its own. The fact is acked only once the call answers.
- **OK is acked**: granted, held for a submission that waits, or taken back before the flags heard of it.
- **A refusal for good** (`FailedPrecondition` or `InvalidArgument`, `payments.Refusal` with the flags' message) goes
  to `refuse_payment_usecase`: the payment is kept `refused` and `PaymentRefused` recorded in one transaction, then the
  fact is acked. Heard again after a crash, the flags module answers the same refusal, and the use case finds the
  payment refused already and records nothing.
- **Any other error is no answer**: the fact stays pending and is tried again. `TakeBackTime` refuses nothing for good.
  Until a subscription names its own window ([How long a fact is tried](composite-layer.md#how-long-a-fact-is-tried),
  not built yet), the shop's are tried as every other, about four minutes, then buried in `events:dead`: a flags module
  that answers nothing for longer leaves the payment unasked until the operator tells it again, as the commands did.
- **Every listener takes the facts twice, late and in any order**: `PaymentTakenBack` may be called before
  `PaymentReceived`, on two streams; the flags module then keeps the refund and grants nothing.

## A payment refused

**Two roads end in one use case**: the call's answer, and the flags' own `TimeRefused` (group `shop-refund-refused`,
its name kept), which the flags module tells at every refusal, and alone for time held that cannot open at the approval
(a name a flag took since). Each goes to `refuse_payment_usecase`, so one payment is refused once whichever comes first.

- **Refused, its money goes back** (`refund_refused_usecase`, on the shop's own `PaymentRefused`, group `shop-refunds`):
  first what may still charge for its order is cancelled (`DELETE /v1/subscriptions/{id}`; one cancelled already
  answers `resource_missing`, which is no error): **the subscription its invoice was paid for**, kept on the payment
  (`payments.subscription`, `invoice.parent.subscription_details.subscription`), so the cancel no longer waits for
  `customer.subscription.created` to have come first; then the buyer's other renewals of its target that may still
  charge (`renewals.CancellableOf`). The order never buys time, and a renewal that runs keeps every other player from
  claiming the flag. Then the payment is refunded in full (`refund-<intent>`).
- **A refused payment stays refundable until it is taken back**: Stripe's `charge.refunded` then keeps it taken back,
  told as `PaymentTakenBack`, which the flags module takes with nothing to shorten.
- **A payment taken back before its refusal is heard stays taken back**, and its refusal records nothing: its money went
  back already. Its subscription, if one, is cancelled at its next refused renewal.
- Logged: "a payment the flags module refused: its money goes back" (a warning, with why), then "a payment refused
  refunded".

## A renewal's grace

**A flag that renews stays open until its renewal lands** (the owner, 2026-11-30). Stripe's period runs from the first
payment, and Billing charges a renewal's invoice about an hour after the period rolls over, while the flag's end was
counted from its grant, a moment after the payment, and closed at that end with no slack: the flag closed, its players
changed flag, and opened again an hour later.

- **The shop tells until when an invoice's time lasts at least** (`PaymentReceived.lasts_until`): the end of the period
  the invoice paid for, plus `payments.RenewalGrace`, **one day**. It is the shop's knowledge of Stripe's billing: the
  flags module only hears until when the flag stays open at least (`open_at_least_until`).
- **The period's end is the subscription line's** (`lines.data[].period.end`, of a line whose parent is
  `subscription_item_details`), never the invoice's own `period_end`: for a subscription, that is when the invoice was
  drawn, at the period's start.
- A week (`mode=payment`) renews nothing, and tells none.
- The flags module ends the flag at the later of its period and that time: see [The flags module](flags.md#paid-time).
  A card Stripe retries for longer than a day still closes the flag, and its late payment opens it again for its holder.

## A refund told before its payment

**A refund in full or a dispute lost of an intent no payment was kept for is kept by its intent**
(`shop.early_takebacks`, `take_back_usecase`, in the transaction that keeps its event), since Stripe tells two events in
any order. `pay_usecase`, finding one for its payment's intent, keeps the payment `taken_back` at the refund's time and
records no `PaymentReceived`: the flags module never hears of it, and its money went back already. Until 2026-11-30 the
refund was taken for another sale's and its event marked handled, and the payment, told after, granted its time anyway.

- **A payment and its refund told at once wait on each other**: `OfIntent` and `EarlyTakeBack` lock the intent
  (`pg_advisory_xact_lock`) before they read, so the second sees what the first kept
  (`TestAPaymentAndItsRefundToldAtOnceWaitOnTheIntent`).
- **Most early take-backs are the Stripe account's other sales**, whose payments never come. Each is forgotten
  `payments.EarlyKept` (30 days) after it was decided, by the next one kept: Stripe sends no event older than 30 days,
  so no payment can be told after that. The table holds a month of the account's other refunds at most.

## The concepts

`internal/shop/internal/`, one package each:

- **`plans`**: `Plan` (week, month, year; `Renews`), `Price` (its Stripe price id from the config, the amount and the
  currency the page shows), `Catalog`, all three plans or none (off), and the sale over them. `Sale`: a Stripe coupon
  taken off every plan's first payment from one moment until another (`Runs`, from its start until its end, the end
  excluded; `CouponsAt`, the sale's coupon while it runs, else none); the zero `Sale` is none. `Catalog.OfferAt(plan,
  now)` is the `Offer` a checkout sends: the plan's price and the coupons; `Catalog.SaleAt(now)` is what `ListPlans`
  tells of it. See [A sale](#a-sale).
- **`orders`**: `AccountID`, `BuyerOf` (a signed-in account alone, as a submission's founder), `Target` (a submission's
  id or a flag's code), `Order`. `Place` refuses an order without `starts_now` (`ErrNoAgreement`). `Metadata` is what
  Stripe keeps of the order (`account_id`, `submission_id` or `flag`, `plan`, `starts_now_agreed_at`), and
  `FromMetadata` reads it back from each event: `ErrNotOurs` for what the shop never sold, since the Stripe account
  sells other things.
- **`payments`**: `Payment`, kept once per Stripe object that took the money: a week's Checkout Session (`cs_`) or an
  invoice of a month or a year (`in_`), the first and each renewal. Its PaymentIntent (`pi_`), which a refund and a
  dispute name, and an invoice's subscription. Its state: `paid`, `refused` (the flags module refused its time for
  good) or `taken_back` (refunded in full or lost in a dispute). `Pay` answers the payment and its `PaymentReceived`;
  `TakenBack` (from paid or refused) its `PaymentTakenBack`, once; `Refused` (from paid alone) its `PaymentRefused`,
  once; `Refundable` the intent while paid or refused. `Received` is a `PaymentReceived` in the shop's words
  (`ReceivedOf`), `Refusal` the flags' refusal for good, `EarlyTakeBack` a refund told before its payment,
  `RenewalGrace` and `EarlyKept` the two durations above. The grant id, the key of each call, is `stripe:` and the
  payment's id.
- **`renewals`**: `Renewal`, a Stripe subscription as Stripe told it last (`renewing`, `stopping`, `ended`, the end of
  the period paid). `Heard` keeps the latest word by the event's time. `StoppedBy` stops it for its buyer alone.
  `NoneRenewing`: no second plan while a renewal of the flag runs (one stopping charges no more). `CancellableOf`: the
  buyer's renewals that may still charge.
- **`checkouts`**: each Checkout Session the shop opened (`shop.checkouts`: the session, its target, when), kept by
  `CreateCheckout` so a rejection closes the pages still open (`Checkout.Expirable`: Stripe closes a page itself after
  a day).
- **`notices`**: what one Stripe event tells, in the shop's words (`Paid`, `TakenBack`, `Renewal`, `Ignored`), the
  `Reader` port, and the `Inbox` of event ids acted on (`shop.stripe_events`).
- **`rpc_grants`**: the flags module's `GrantTime` and `TakeBackTime`, in the flags' words: a refusal for good is
  `payments.Refusal`, any other error no answer. `rpc_payables` is its `GetPayable`.
- **`stripe_gateway`**: Stripe's API with stripe-go (`github.com/stripe/stripe-go/v87`, API version `2026-10-28.endive`),
  dumb: the session (its id and its page), its expiry, the stop, an invoice's intent, a refund, a cancel, and the
  `Reader` of the webhook. `Off` answers `plans.ErrOff`.

## The page's calls

`shop.v1.ShopService`, behind its own session check (`shop_session_checks`): `ListPlans` reads no token, the three
others any token that names the account (`Identified`).

- **`ListPlans`**: the three prices from the config, or none while off, and while a sale runs by the server's clock its
  `Sale` (`percent_off`, `ends_at`): raw facts, the page takes the cut off the prices itself.
- **`CreateCheckout(plan, submission_id | flag, starts_now)`** (`create_checkout_usecase`): the buyer (a guest is
  `PermissionDenied`), the plan's price (`FailedPrecondition` while off), the order (`InvalidArgument` without
  `starts_now`), the flags module's word (`NotFound`, `PermissionDenied`, `FailedPrecondition`), no renewal running
  for any target of the flag, whoever bought it (`FailedPrecondition`), then a Checkout Session. The page only goes to
  its `url`.
- **`ListMyRenewals`**: the caller's renewals that renew or stop, the soonest first. None for a guest.
- **`StopRenewal(renewal_id)`** (`stop_renewal_usecase`): Stripe's `cancel_at_period_end` first, then the renewal kept
  as stopping. Another account's renewal is `NotFound`; an ended one `FailedPrecondition`. No transaction is held over
  Stripe's call: Stripe's own `customer.subscription.updated` comes after, and the latest word holds.

## The Checkout Session

`POST /v1/checkout/sessions`, Stripe's hosted page (Managed Payments works with it or with Payment Links alone: no
Elements, no embedded form):

- `managed_payments[enabled]=true`; `line_items[0]` the plan's price, quantity 1;
- `mode=payment` for the week, `mode=subscription` for the month and the year;
- while a sale runs, `discounts[0][coupon]` its coupon (see [A sale](#a-sale)), and outside it no `discounts`;
- `client_reference_id` the account; `metadata` the order, and the same metadata on `payment_intent_data` (a week) or
  `subscription_data` (a month or a year), so each invoice of the subscription names the order
  (`parent.subscription_details.metadata`);
- `success_url` `<returnURL>?shop=paid`, `cancel_url` `<returnURL>?shop=cancelled` (see the frontend's
  [The shop](../../frontend/docs/shop.md)).

No `automatic_tax`, `payment_method_types`, `custom_text` or `invoice_creation`: Managed Payments refuses them. The
products' tax codes are set on the products in Stripe: `txcd_10201003` (video game, streamed, not a subscription) for
the week, `txcd_10201004` (subscription) for the month and the year.

**The EU's right of withdrawal.** Stripe's Managed Payments pages say only that "Stripe applies applicable consumer
protection requirements, such as regional cooling off periods where required", and that the page's footer shows
standard terms; no page says Stripe asks the buyer to waive the 14 days for content supplied at once (checked
2026-11-24), and `custom_text` is refused. So the page asks before the redirect (`starts_now`), and the order's
`starts_now_agreed_at` goes to Stripe with the payment.

## A sale

**A sale takes a Stripe coupon off every plan, from one moment until another** (Black Friday 2026, the owner's call on
2026-11-26: 50% off from Thu 26 Nov 17:15 UTC (planned for Fri 27 Nov 09:00 UTC, started at once by the owner) until Mon 30 Nov 22:59 UTC, 23:59 in Paris; the shop had made no sale yet,
so it is also a price test). `shop.stripe.sale` in the config: the coupon's id, its percent off, `from` and `until`.
None, no sale; a sale given in part refuses the boot.

- **The coupon is made in Stripe**, by the owner, in test and live mode: `percent_off`, `duration: once`, `redeem_by`
  the sale's end, limited to the three flag products. `once` takes it off the week's one payment, and the first invoice
  of a month or a year: the renewals are at the full price. The config's percent off is what the page shows: it must be
  the coupon's own.
- **`CreateCheckout` sends the coupon only while the sale runs by the server's clock** (`discounts[0][coupon]`, accepted
  under Managed Payments in `mode=payment`, 400 to 200, and `mode=subscription`, 1000 to 500, tried in test mode on
  2026-11-26). The sale's end is the coupon's `redeem_by`: from then on the checkout sends none, and Stripe would refuse
  it.
- **Nothing else changes**: the time each plan grants, the refunds (of what was paid) and the renewals.
- **`ListPlans` tells the sale while it runs**: an optional `Sale` beside the plans, which a page of an older build
  ignores. It answers it from the config at each call, with no deploy at its start or its end.

`BLACKFRIDAY2026` is production's: [deploy/vps/backend.yaml](../../../deploy/vps/backend.yaml).

## Stripe's events

`POST /stripe/webhook` on the admin listener (`receive_notice_handler`), outside the admin gate, as the mailroom's
endpoint: what it serves says who may call it. Caddy routes `/stripe/*` there with no CORS. It is mounted only when the
shop is on.

- **The signature**: stripe-go's own check (`webhook.ConstructEventWithOptions`), the `Stripe-Signature` header with
  the endpoint's `whsec_` secret, 5 minutes of tolerance. A forged or stale one is `400`; Stripe sends nothing again
  for it. An event of another API version than stripe-go's release train is `400` too: the endpoint must be made on
  `2026-10-28.endive`.
- **Once per event**: each event's id is kept in `shop.stripe_events`, in the transaction of what it did
  (`notices.Inbox`); one sent again changes nothing. `500` when it failed: Stripe sends it again for 3 days.
- **What each event does** (`stripe_gateway/notices.go`):

| event | what the shop does |
|---|---|
| `checkout.session.completed`, `checkout.session.async_payment_succeeded` | a week paid (`mode=payment`, `payment_status=paid`): the payment kept, `PaymentReceived` of a week. A session paid by a bank debit is told by the second event; one not paid yet, and a month's or a year's session, are left to their later event |
| `checkout.session.async_payment_failed` | nothing: no time was granted |
| `invoice.paid` | a month or a year paid, the first invoice and each renewal (`billing_reason` `subscription_create` or `subscription_cycle`; Managed Payments subscriptions are Billing's, with their invoices): its intent read from Stripe (`GET /v1/invoice_payments?invoice=…&status=paid`: since 2025-03-31 an invoice no longer names it), its subscription and its subscription line's period end read from the event, the payment kept, `PaymentReceived` of the plan's period, lasting at least until that end and a day. Any other reason (a change's prorations, often of €0 with no intent) and a week's own invoice: nothing |
| `charge.refunded` | refunded in full: the payment taken back, `PaymentTakenBack`, once; of an intent no payment was kept for, an early take-back. In part: nothing (the operator refunds the unused time of a flag closed already) |
| `charge.dispute.closed` | `lost`: as a refund in full. Won or else: nothing |
| `customer.subscription.created`, `.updated`, `.deleted` | the renewal as told: renewing (active, trialing, past due), stopping (`cancel_at_period_end` or `cancel_at`), ended (deleted, cancelled, never paid, unpaid, paused) |
| any other, or one the shop never sold | `200`, nothing |

**Tried on ClickPlanet's test environment** (2026-11-24, API `2026-11-18.endive`, the shop's real gateway, signature
check and use cases, events from `stripe listen`, the test card 4242):

- A week: `checkout.session.completed` grants it. Managed Payments then sends an `invoice.paid` of no subscription,
  which the shop ignores.
- A month: `customer.subscription.created` and `invoice.paid` (`subscription_create`), in either order; the invoice's
  intent read; the month granted once.
- A renewal, on a test clock moved 32 days: `customer.subscription.updated`, then `invoice.paid`
  (`subscription_cycle`): one more month.
- A refund in full, of the week and of a renewal (`POST /v1/refunds` works under Managed Payments): `charge.refunded`,
  and `TakeBackTime` of that payment (then a command, a call since 2026-11-30).
- A stop from the game: `cancel_at_period_end`, then `customer.subscription.updated` reads it as stopping.
- A change of the subscription (`billing_cycle_anchor` reset): an `invoice.paid` of €0 with no intent, which failed
  with a 500 until the shop ignored invoices of other `billing_reason`s.
- Not tried: a dispute, and a refund Stripe makes on its own. The shop takes back on `charge.dispute.closed` (lost);
  if Managed Payments sends nothing for one, the operator closes the flag by hand (`flags_close_flag`).

## The schema

`shop.payments` (one per payment, its order, intent, an invoice's `subscription` (null for a week, and for the payments
kept before 2026-11-30), amount, `payment_state`: `paid`, `taken_back`, `refused`), `shop.renewals` (one per
subscription, `renewal_state`, the period's end, `decided_at`), `shop.early_takebacks` (`intent`, `decided_at`),
`shop.stripe_events`, `shop.checkouts`, and the outbox (`outbox_event`: `shop.v1.PaymentReceived`, `PaymentTakenBack`,
`PaymentRefused`, and `flags.v1.GrantTime` and `TakeBackTime`, which postgres keeps). Enums `plan`, `target_kind`. A
deleted account's payments keep its id: the accounts keep the payment (the privacy policy says so).
`20261130161344_payment_facts` adds the enum values alone, since postgres uses a new value only once it is committed;
`20261130161345_early_takebacks` the column and the table.

## Tests

`stripe_gateway`'s tests read signed events (`webhook.GenerateTestSignedPayload`: each kind, a forged one, a stale one,
another API version, the account's other sales) and send the gateway's calls to a fake Stripe (`httptest`), never the
real one: the session's form (`managed_payments[enabled]`, the mode, the metadata, the URLs, a sale's coupon or none),
the stop, an invoice's intent. `plans`' tests and `create_checkout_usecase`'s read a sale's edges (its start in, its end
out), `list_plans_handler`'s the plans with and without a sale. The use cases' tests deliver each fact twice and in the
other order: a refusal answered twice records once (`deliver_time_usecase`, `refuse_payment_usecase`), an early refund
then its payment grants nothing (`pay_usecase`, `take_back_usecase`), a refused invoice's subscription cancelled with
no renewal kept (`refund_refused_usecase`). `stripe_gateway` reads an invoice's period from its subscription line, not
its own `period_end`. `paid_test.go` posts signed events through the endpoint with postgres and Redis, and a fake of the
flags' `InternalService` over HTTP: a week, a renewal told twice called once with its grace, its refund, an early
refund and its payment calling nothing, a refused invoice refunded and its subscription cancelled, a `TimeRefused` told
twice refunding once, and the flags' commands left in the outbox at the deploy still sent to their streams.

## The deploy of 2026-11-30

**One deploy**: the shop and the flags module are one process. At boot the migrations run (the shop's enum values, then
its column and table; the flags' `time_refusals` and `time_held.open_at_least_until`), the flags module mounts
`GrantTime` and `TakeBackTime` on its `InternalService`, and the shop subscribes `shop-grants`, `shop-take-backs` and
`shop-refunds`, which read their new streams from the start.

- **The drain**: rows of `flags.v1.GrantTime` and `TakeBackTime` still in `shop.outbox` at the deploy are sent by the
  one relay to the flags' command streams, by type (`redis_outbox_sender`), and the commands already on those streams
  are handled: the flags module keeps both handlers for this release. Commands and calls share the use cases and the
  grant ids, so a payment grants once whichever road it took. A `TimeRefused` already on its stream is now kept as a
  refusal, then refunded through `PaymentRefused`, as a new one is.
- **The refusals kept before** stay in `flags.time_takebacks`: asked again, such a grant answers as a payment taken
  back before it was heard, OK, and its payment was refunded already. No `PaymentReceived` is ever told for a payment
  kept before the deploy, so none is asked again.
- **The release after removes** the flags' two command handlers, the two command types from the shop's
  `redis_outbox_sender`, and `proto/flags/v1/commands.proto`, once `SELECT count(*) FROM shop.outbox WHERE event::text
  LIKE 'flags.v1.%'` is 0 and `XINFO GROUPS` shows `handler` with no lag and nothing pending on both streams; then by
  hand `XGROUP DESTROY commands:flags.v1.GrantTime handler`, `XGROUP DESTROY commands:flags.v1.TakeBackTime handler`,
  and `DEL` of the two streams (see [The composite layer](composite-layer.md)).
