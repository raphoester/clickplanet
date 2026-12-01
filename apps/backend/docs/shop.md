# The shop

**The founder pays for its flag's time on Stripe's own page as it sends the flag, before its review; the approval opens
the flag with that time, and a rejection is refunded** (step 4 of the regional flags, 2026-11-24; pay first since the
owner's word that day: a buyer who waits for the review to pay may change their mind). The shop sells three plans: a week at €4 paid once, a month at €10 and a year at €60
that renew, prices with VAT. It is **Stripe Managed Payments**: Stripe, through Link, is the merchant of record. It
charges the VAT, sends the receipts, and handles refunds and disputes. The shop keeps no name, address or card.
Once the payment opens or claims the flag, its buyer may move every tile it holds to it, once
([The move offer](move-offer.md)).

**Off by default.** With no Stripe key or no webhook secret (`shop.stripe`), `ListPlans` answers none, the page shows no
pay button, every call that would reach Stripe is `FailedPrecondition`, and Stripe's webhook endpoint is not served. The
operator's `OpenSubmittedFlag` stays, for flags sold by hand. Production sells: `deploy/vps/backend.yaml` names both
secrets and the live prices ([deploy/vps/README.md](../../../deploy/vps/README.md), "The shop").

## A module of its own

`internal/shop/`, its own schema (`shop`), its own proto package (`shop.v1`, the page's `ShopService`), one postgres
connection. **It is downstream of the flags**: it asks and hears the flags module in the flags' words, and promo alone
asks it (`TestTheShopSpeaksTheFlagsLanguageAloneAndPromoAloneSpeaksTheShops`): the shop never learns what a mail is.

- **`shop.v1.InternalService/GetSale`** (2026-12-01, `get_sale_handler`), on the internal listener: the plans and the
  sale by the server's clock, exactly as `ListPlans` tells the page (the handler reads `ListPlans` itself), for promo's
  marketing mails, which show a running sale's cut, each plan's price crossed out beside the sale's, and its end (see
  [The marketing mails](promo-mails.md#the-mail)). No plans while the shop is off; no sale outside one.
- **`shop.v1.InternalService/GetSourceFunnel(sources)`** (2026-12-01, slice 4 of the [marketing
  emails](../../../docs/emails.md#the-funnel), `get_source_funnel_handler`), on the internal listener: per source a
  checkout carried, the Stripe pages opened and the ones paid, for promo's `ListMailings`. See [A source's
  funnel](#a-sources-funnel). The shop never learns what a source means.

- **Before a checkout it asks** `flags.v1.InternalService/GetPayable(account, target)`: may this account buy time for
  this submission or flag now? A submission: its founder alone, while it waits or once approved with no time paid, or
  opened, never while another flag holds its name (`catalog.ErrNameTaken`, `FailedPrecondition`, since 2026-11-30: its
  flag could never open, and the payment would be refunded). A flag: its holder, or any account once its time ended (a claim, which makes the payer its holder; see the
  flags' [Holders and claims](flags.md#holders-and-claims)); never a removed one. The answer names every target whose
  time goes to the same flag (`same_flag`: the flag and the submission that opened it).
- **No second plan while a renewal runs, whoever bought it** (`renewals.NoneRenewing`, over the renewals of every
  target of `same_flag`): a second plan would charge the holder twice, and another player may not claim a flag whose
  renewal still runs, a `past_due` one too while Stripe tries the card again.
- **Each payment's time goes to the flags module as a command**, `flags.v1.GrantTime` with the buyer (`account_id`) and
  when the order was placed (`ordered_at`, its `starts_now_agreed_at`, which each renewal's invoice repeats), a refund's
  as `TakeBackTime`,
  through the shop's outbox, in the transaction that keeps the payment. A command in the flags' words, not a
  `shop.v1.TimeBought` event the flags module hears: the shop already asks the flags module, so hearing the shop would
  make a cycle, and the flags module, which planet, chat, scoring, player and alerts hear, stays upstream of all.

- **A rejected flag is refunded** (`refund_rejected_usecase`, on the flags' `SubmissionRejected`, group
  `shop-refund-rejected`), the rejection being often the judge's while its buyer is on Stripe's page: first each page
  opened for it less than a day ago is closed (`POST /v1/checkout/sessions/{id}/expire`; Stripe refuses one paid or
  expired already with an `invalid_request_error`, which is no error), so the buyer cannot pay; then its renewals that
  may still charge are cancelled now (`DELETE /v1/subscriptions/{id}`; one
  cancelled already answers `resource_missing`, which is no error), then every payment for it still kept is refunded in
  full (`POST /v1/refunds`, idempotency key `refund-<intent>`; `charge_already_refunded` is no error). Stripe's
  `charge.refunded` then takes the time back as any refund does. A Stripe call that fails fails the event, which comes
  again, up to the dead letters, with "failed to refund a rejected flag" in the log: then the operator refunds by hand.

- **A payment the flags refuse is refunded** (`refund_refused_usecase`, on the flags' `TimeRefused`, group
  `shop-refund-refused`): first the buyer's renewals of its target that may still charge are cancelled
  (`renewals.CancellableOf`, `DELETE /v1/subscriptions/{id}`): the order never buys time, and a renewal that runs keeps
  every other player from claiming the flag. Then the payment of its grant (`payments.PaymentOfGrant`) is refunded in
  full unless it was taken back already. Such is a payment that lands after the rejection, its page closed a moment
  too late, or a renewal Stripe charged late, after another player claimed the flag.

The flags' side is in [The flags module](flags.md#paid-time).

## The concepts

`internal/shop/internal/`, one package each:

- **`plans`**: `Plan` (week, month, year; `Renews`), `Price` (its Stripe price id from the config, the amount and the
  currency the page shows), `Catalog`, all three plans or none (off), and the sale over them. `Sale`: a Stripe coupon
  taken off every plan's first payment from one moment until another (`Runs`, from its start until its end, the end
  excluded; `CouponsAt`, the sale's coupon while it runs, else none); the zero `Sale` is none. `Catalog.OfferAt(plan,
  now)` is the `Offer` a checkout sends: the plan's price and the coupons; `Catalog.SaleAt(now)` is what `ListPlans`
  tells of it. See [A sale](#a-sale).
- **`orders`**: `AccountID`, `BuyerOf` (a signed-in account alone, as a submission's founder), `Target` (a submission's
  id or a flag's code), `Source` (where the buyer came from, below), `Order`. `Place` refuses an order without
  `starts_now` (`ErrNoAgreement`). `Metadata` is what Stripe keeps of the order (`account_id`, `submission_id` or
  `flag`, `plan`, `starts_now_agreed_at`, and `source` when it has one), and `FromMetadata` reads it back from each
  event: `ErrNotOurs` for what the shop never sold, since the Stripe account sells other things. `SourceOf` reads the
  source back, and a tag that does not read is none: a payment's time never waits on what the funnel counts.
- **`payments`**: `Payment`, kept once per Stripe object that took the money: a week's Checkout Session (`cs_`) or an
  invoice of a month or a year (`in_`), the first and each renewal. Its PaymentIntent (`pi_`), which a refund and a
  dispute name. `Pay` answers the payment and its `GrantTime`; `TakenBack` its `TakeBackTime`, once. The grant id is
  `stripe:` and the payment's id. It keeps the source of the checkout it paid (`Charged.Source`): a week's page, or a
  month's or a year's first invoice; none for a renewal, which pays for no page opened.
- **`renewals`**: `Renewal`, a Stripe subscription as Stripe told it last (`renewing`, `stopping`, `ended`, the end of
  the period paid). `Heard` keeps the latest word by the event's time. `StoppedBy` stops it for its buyer alone.
  `NoneRenewing`: no second plan while a renewal of the flag runs (one stopping charges no more). `CancellableOf`: the
  buyer's renewals that may still charge.
- **`checkouts`**: each Checkout Session the shop opened (`shop.checkouts`: the session, its target, its source, when),
  kept by `CreateCheckout` so a rejection closes the pages still open (`Checkout.Expirable`: Stripe closes a page itself
  after a day), and so the funnel counts the pages opened per source.
- **`notices`**: what one Stripe event tells, in the shop's words (`Paid`, `TakenBack`, `Renewal`, `Ignored`), the
  `Reader` port, and the `Inbox` of event ids acted on (`shop.stripe_events`).
- **`stripe_gateway`**: Stripe's API with stripe-go (`github.com/stripe/stripe-go/v87`, API version `2026-10-28.endive`),
  dumb: the session (its id and its page), its expiry, the stop, an invoice's intent, a refund, a cancel, and the
  `Reader` of the webhook. `Off` answers `plans.ErrOff`.

## The page's calls

`shop.v1.ShopService`, behind its own session check (`shop_session_checks`): `ListPlans` reads no token, the three
others any token that names the account (`Identified`).

- **`ListPlans`**: the three prices from the config, or none while off, and while a sale runs by the server's clock its
  `Sale` (`percent_off`, `ends_at`): raw facts, the page takes the cut off the prices itself.
- **`CreateCheckout(plan, submission_id | flag, starts_now, source)`** (`create_checkout_usecase`): the buyer (a guest is
  `PermissionDenied`), the plan's price (`FailedPrecondition` while off), the source (`InvalidArgument` for one of another
  shape, see [A source's funnel](#a-sources-funnel)), the order (`InvalidArgument` without `starts_now`), the flags
  module's word (`NotFound`, `PermissionDenied`, `FailedPrecondition`, each kept as its code
  through `rpc_payables`: a name another flag took is `FailedPrecondition` like the other refusals), no renewal running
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
- `client_reference_id` the account; `metadata` the order and its `source`, and the same metadata on
  `payment_intent_data` (a week) or `subscription_data` (a month or a year), so each invoice of the subscription names
  the order and the source (`parent.subscription_details.metadata`);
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
  ignores. It answers it from the config at each call, with no deploy at its start or its end. `GetSale` tells promo
  the same, and a mail sent while it runs is in its sale version.

`BLACKFRIDAY2026` is production's: [deploy/vps/backend.yaml](../../../deploy/vps/backend.yaml).

## A source's funnel

**The page tags a checkout with where its buyer came from, and the shop counts per tag the Stripe pages opened and the
ones paid** (2026-12-01, slice 4 of the [marketing emails](../../../docs/emails.md#the-funnel)). The page sends
`source: "mail:<mail id>"` on every checkout of the visit a marketing mail's link started (the frontend's [The
shop](../../frontend/docs/shop.md#a-mails-visit)); promo asks the shop for its mails' sources and shows the funnel in
`ListMailings` (see [The marketing mails](promo-mails.md#the-funnel)).

- **A source is opaque** (`orders.Source`): 1 to 64 letters, digits, `:` and `-`, none when empty. `CreateCheckout`
  refuses any other shape (`InvalidArgument`, `ErrInvalidSource`) before it asks Stripe, so Stripe's metadata (a value
  of 500 characters at most) never refuses one. The shop reads no source: it keeps it, tells Stripe, and counts it.
  Teasers or anything else may tag their own later, with no change here.
- **Where it is kept**: on the checkout row (`shop.checkouts.source`), in Stripe's metadata beside the order's (on the
  session, and on the payment intent of a week or the subscription of a month or a year, so each payment Stripe tells
  names it), and on the payment of the page (`shop.payments.source`).
- **A page paid is a payment that carries its page's source**: a week's Checkout Session paid
  (`checkout.session.completed` or `async_payment_succeeded`), or a month's or a year's first invoice (`invoice.paid`,
  `billing_reason` `subscription_create`). A renewal (`subscription_cycle`) keeps none: it pays for no page opened,
  though its subscription's metadata still names the source. So a month bought from a mail reads one page paid, a year
  later too.
- **Each payment once, whatever order Stripe tells it in** (the backend's [Every listener takes a fact twice, late or
  out of order](composite-layer.md#every-listener-takes-a-fact-twice-late-or-out-of-order)): a payment is a row per
  Stripe object that took the money (`payments.id`, the session or the invoice), so an event sent again (the inbox), the
  same payment told by two events (a session completed then its bank debit succeeded, either first), an invoice before
  its subscription or after it, and a month's `checkout.session.completed`, which the shop leaves to its invoice, each
  count once. The funnel is read when it is asked (`funnel_query`), never kept as a tally: nothing waits on the order
  of the facts.
- **A refund later still counts the page paid**: the mail brought a payment. The payment keeps its row, `taken_back`.
- **`GetSourceFunnel(sources)`** answers each source asked once, in the order first asked, with zeros for one no
  checkout carried; `InvalidArgument` for a source of another shape, an empty one, or more than 1,000 (promo lists 500
  mails at most). A page opened before 2026-12-01, or with none, has no source and counts under none.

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
| `checkout.session.completed`, `checkout.session.async_payment_succeeded` | a week paid (`mode=payment`, `payment_status=paid`): the payment kept, `GrantTime` of a week. A session paid by a bank debit is told by the second event; one not paid yet, and a month's or a year's session, are left to their later event |
| `checkout.session.async_payment_failed` | nothing: no time was granted |
| `invoice.paid` | a month or a year paid, the first invoice and each renewal (`billing_reason` `subscription_create` or `subscription_cycle`; Managed Payments subscriptions are Billing's, with their invoices): its intent read from Stripe (`GET /v1/invoice_payments?invoice=…&status=paid`: since 2025-03-31 an invoice no longer names it), the payment kept, `GrantTime` of the plan's period. Any other reason (a change's prorations, often of €0 with no intent) and a week's own invoice: nothing |
| `charge.refunded` | refunded in full: the payment's `TakeBackTime`, once. In part: nothing (the operator refunds the unused time of a flag closed already) |
| `charge.dispute.closed` | `lost`: the payment's `TakeBackTime`, once. Won or else: nothing |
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
  and `TakeBackTime` of that payment.
- A stop from the game: `cancel_at_period_end`, then `customer.subscription.updated` reads it as stopping.
- A change of the subscription (`billing_cycle_anchor` reset): an `invoice.paid` of €0 with no intent, which failed
  with a 500 until the shop ignored invoices of other `billing_reason`s.
- Not tried: a dispute, and a refund Stripe makes on its own. The shop takes back on `charge.dispute.closed` (lost);
  if Managed Payments sends nothing for one, the operator closes the flag by hand (`flags_close_flag`).

## The schema

`shop.payments` (one per payment, its order, intent, amount, `payment_state`, the source of the page it paid),
`shop.checkouts` (one per page opened, its target, its source), `shop.renewals` (one per subscription, `renewal_state`,
the period's end, `decided_at`), `shop.stripe_events`, and the outbox (`outbox_event`:
`flags.v1.GrantTime`, `flags.v1.TakeBackTime`). Enums `plan`, `target_kind`. A deleted account's payments keep its id:
the accounts keep the payment (the privacy policy says so).

## Tests

`stripe_gateway`'s tests read signed events (`webhook.GenerateTestSignedPayload`: each kind, a forged one, a stale one,
another API version, the account's other sales) and send the gateway's calls to a fake Stripe (`httptest`), never the
real one: the session's form (`managed_payments[enabled]`, the mode, the metadata, the URLs, a sale's coupon or none),
the stop, an invoice's intent. `plans`' tests and `create_checkout_usecase`'s read a sale's edges (its start in, its end
out), `list_plans_handler`'s the plans with and without a sale. `paid_test.go` posts signed events through the endpoint with postgres and Redis, and sees `GrantTime` and
`TakeBackTime` reach the flags' command streams once. The funnel: `create_checkout_usecase`'s tests keep a page's
source and refuse one of another shape before Stripe; the gateway's send it in the session's and the payment's or the
subscription's metadata; `notices_test.go` reads it from a week and a first invoice and not from a renewal, and a tag
that does not read as none; `funnel_query` reads, on postgres, the pages opened and paid per source in the order asked
(a page refunded still paid, a renewal and a page with none not counted); `funnel_test.go` posts a week's and a month's
signed events through the endpoint in Stripe's order, the other way, and each again, and reads one page paid each.
