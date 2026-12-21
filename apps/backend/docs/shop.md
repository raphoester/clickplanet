# The shop

[Permanent cosmetics](cosmetics.md) and flag time share one checkout mode. The wallet defaults to
off, so a configured shop sells directly. [Production](../../../deploy/vps/README.md#the-shop) enables
live Shekels for both.

## Shekels

For the sandbox, set `shop.wallet.enabled: true` with a separate test database and Redis, a test Stripe key
(`sk_test_` or `rk_test_`), its webhook secret and the game's return URL. Leave `shop.cosmetics.liveMode`
and `shop.wallet.liveMode` false. Use `shop.cosmetics.enabled` and the existing offers to include the
reviewed art. The direct Stripe price IDs for flag plans are optional in this mode. Top-ups use standard
hosted Checkout with an inline EUR price. The Managed Payments setup below still applies to earlier
direct orders.

The browser echoes the mode it displayed on each top-up and spend. Missing mode means test, so an
older screen promising a simulated payment cannot create a real order.

The public wallet catalog supplies the pack tiers and each available product's cost in Shekels. The
smallest pack supplies a reference for comparing packs. There is no fixed conversion for a purchase.
An exact shortfall is tied to one offer and the buyer's current balance. Shop rounds the quantity up
to a multiple of five between 15 and 3,000, then rounds the interpolated pack price up to a whole cent.
If the gap exceeds 3,000 the buyer can choose a standard pack instead. Funding and spending
each require a linked buyer, a fresh decision with explicit consent and the expected amount. A retry
keeps that decision's UUID. Two tabs can share a pending page for the same quote. Each receives its
own request UUID, and both refer to the same order.

**A redirect never grants anything.** A signed notice, recovery or a buyer's `GetMyTopUp` can verify
the bound session. The key needs access to Checkout Sessions, prices, products, payment intents, charges,
refunds and disputes. With a restricted key, check permission to list refunds for a charge.
Subscribe the matching webhook to Checkout completion, expiry, asynchronous success and failure, refunds and
closed disputes. A verified payment credits the balance once. A reversal can take it below zero.
A purchase requires a separate `SpendShekels` request. `GetMySpend` finds the buyer's receipt by operation
UUID if the initial answer was lost. The top-up receipt keeps the original quantity and price alongside
the cumulative refund and units revoked. Activity reports each recent order's net change and EUR amount.
[Commerce](../../backoffice/docs/commerce.md) counts verified live funding as a one-time payment.
Only the top-up adds cash revenue. Spending draws down that balance. A source on the top-up does
not establish what prompted a later spend. Test reports remain separate.

**Switching modes closes new and resumed direct checkouts** while the wallet is enabled. `ListPlans`
and `GetSale` return no plans or sale: the wallet's catalog tells the [packs' sale](wallet.md#a-sale-on-the-packs). Older clients format every plan as a cash price and require a
currency. `GetWalletCatalog` lists all three flag durations as one-time purchases in Shekels. Cosmetic
previews keep the configured item metadata. Previously published Stripe pages can still settle. Their
reservations, delivery, refunds and subscription cancellation remain in force. Earned Coins and flag
credits remain separate.

Cosmetic delivery shares the buyer lock and inventory with direct purchases. Flag time and streak freezes
use a durable debit and a repeatable grant keyed by the server's receipt ID. A lost reply leaves delivery
pending. A definitive refusal restores the debit. A rejected flag submission requires revoking the grant
before restoring the balance.

See [Operating the wallet](wallet.md#operating-the-wallet) for deployment checks and how to pause
new funding while players spend existing balances.

## Direct flag sales

**A player pays for a sold flag's time on Stripe's own page: a week paid once, or a month or a year that renews.**

- **The founder pays as it sends the flag, before the review**: a buyer who waits for the review to pay may change
  their mind. The approval opens the flag with the time paid; a rejection is refunded.
- **Stripe Managed Payments: Stripe is the merchant of record.** It charges the VAT, sends the receipts, and handles
  refunds and disputes. The shop keeps no name, address or card.
- **Off by default**: with no Stripe key or no webhook secret (`shop.stripe`), there are no plans, no pay button and no
  webhook endpoint, and every call that would reach Stripe is `FailedPrecondition`. The operator's `OpenSubmittedFlag`
  still sells a flag by hand.
- **A deleted account's payments keep its id**: the accounts keep the payment, as the privacy policy says.

## Its place among the modules

- **The shop is downstream of the flags and speaks their words.** Before a checkout it asks `GetPayable`. A payment
  is told as the shop's own `PaymentTaken` (a full refund or a dispute lost as `PaymentTakenBack`) through its outbox,
  in the transaction that keeps the payment. The shop hears each itself and calls the flags' `GrantTime` (or
  `TakeBackTime`) under the grant id `stripe:<payment id>`, and acks once the flags answered. The flags never hear the
  shop: the shop already asks them, so that would be a cycle, and the flags must stay upstream of planet, chat,
  scoring, player and alerts.
- **A refusal for good is the shop's own state.** `GrantTime` answers `FailedPrecondition` or `InvalidArgument` for a
  payment that bought nothing: in one transaction, the shop keeps the payment refused and tells `PaymentRefused`, once.
  A refused `TakeBackTime` is logged and acked. Any other error is no answer: the fact comes again.
- **Shop asks progression to grant a purchased streak freeze.** Progression owns the cap and answers how
  many were kept. Only promo asks the shop for `GetSale` and `GetSourceFunnel`.
  `TestShopHearsFlagsAndCallsFlagsAndProgressionAndOnlyPromoAsksShop` pins these dependencies.
- **No time for a submission whose name another flag took**: its flag could never open, and the payment would be
  refunded.
- **No second plan while a renewal of the flag runs, whoever bought it** (a `past_due` one too, while Stripe tries the
  card again): it would charge the holder twice, and another player may not claim a flag whose renewal still runs.

## When Flags removes a flag

On `FlagRemoved`, Shop expires open Stripe pages and cancels subscriptions for both the flag and its
submissions. It remembers the removal time so a late checkout response or subscription notice also stops.
A purchase agreed after the removal belongs to a later opening. A repeated expiry or cancellation is safe.
This applies equally to manual removal and withdrawal of a wrong approval.

For an open flag, `FlagApprovalWithdrawn` asks for a [wallet return](wallet.md#withdrawn-flag-approvals).
Before opening, `SubmissionRejected` with `approval_withdrawn` stops sales and names any grants held for
review. Both paths return eligible purchases in Shekels. Support decides separately whether to refund real money.

## Refunds the shop makes itself

**Shop refunds direct payments for an ordinary rejection in full.** The rejection time limits the affected
orders so a delayed event cannot refund a new purchase after an appeal.

1. Close each Stripe page opened for it less than a day ago (`expire`), so the buyer cannot pay. The judge often
   rejects while the buyer is on Stripe's page.
2. Cancel its renewals that may still charge.
3. Reserve the provider refund in `payment_returns`, then refund each eligible payment (idempotency key
   `refund-<intent>`). A refusal uses the same reservation. A Shekel return already reserved bars both paths.

Stripe's answers for a page already paid or expired, a renewal already cancelled (`resource_missing`) and a charge
already refunded are no errors. Any other Stripe failure fails the event, which comes again up to the dead letters,
with "failed to refund a rejected flag" in the log: then the operator refunds by hand.

- **A payment the flags refuse is refunded too** (on its own `PaymentRefused`): a payment that lands after a
  rejection, or a renewal Stripe charged after another player claimed the flag. The buyer's renewals of its target are
  cancelled first, since a renewal that runs keeps every other player from claiming the flag.
- **Stripe's `charge.refunded` takes the time back**, whoever made the refund.

## A payment's states

- **Paid, then refused or taken back.** Refused: the flags refused its time, and it is refunded. Taken back: Stripe
  told a full refund or a dispute lost.
- **Only a paid payment is refused**: one taken back was refunded already.
- **A refused payment is still refundable**: its money is kept until the refund. Stripe's `charge.refunded` then takes
  it back, and the flags' `TakeBackTime` finds no time to take.

## The Checkout Session

- **Direct flag payments use Stripe's hosted page.** Managed Payments requires hosted Checkout or Payment Links.
- **The order goes in the `metadata` of the session and of `payment_intent_data` (a week) or `subscription_data` (a
  month or a year)**, so every invoice of a subscription names the order and its source.
- **No `automatic_tax`, `payment_method_types`, `custom_text` or `invoice_creation`**: Managed Payments refuses them.
  The tax codes are set on the products in Stripe: `txcd_10201003` for the week, `txcd_10201004` for the month and the
  year.
- **The page asks for the EU withdrawal waiver before the redirect (`starts_now`)**: Stripe's Managed Payments pages
  do not ask the buyer to waive the 14 days for content supplied at once, and `custom_text` is refused. The server
  refuses an order without it, and its `starts_now_agreed_at` goes to Stripe with the payment.
- **What the shop never sold is not its business** (`ErrNotOurs`): the Stripe account sells other things.

## Confirming a checkout

**Only the shop confirms payment.** Both returns carry an opaque `checkout` UUID alongside the existing `shop`
navigation hint. A cancellation can leave a session open, and Stripe can send a buyer back before a bank payment
settles. A legacy return with no reference has no verifiable receipt.

- **A reference belongs to one checkout.** The server creates it before contacting Stripe and sends it in the order
  metadata. The first invoice of a subscription carries that metadata but has no Checkout Session id. A later
  renewal pays a new period and cannot confirm the first invoice.
- **`GetMyCheckout` is private to the linked buyer.** Unknown, malformed and other accounts' references all answer
  `NotFound`. The query matches the recorded account, plan, target and reference. A week must also match the exact
  Stripe session. The records join at read time so a webhook that arrives before the checkout is saved still counts.
  When Stripe is on, a pending reference with a bound session can trigger one inspection of that exact page.
  The return screen polls the same RPC, so Shop allows one inspection per buyer every 15 seconds and gives it
  three seconds. Other reads stay local. The check cannot open or close a page, confirm payment or spend credit.
  A confirmed expiry is kept against the same session. Shop reads the receipt again after inspection so a payment
  that arrived meanwhile wins. An unavailable or ambiguous answer leaves the local state in force.
- **Paid confirms a charge only.** The flags module decides review and access. A refusal awaiting refund has its own
  state. A full refund or lost dispute reads as reversed. Payment records take precedence over a delayed failure or
  expiry notice. Automatic expiry updates require [the optional event](../../../deploy/vps/README.md#the-shop).
  An expired session must be unpaid, without a subscription or a payment in flight. A lookup expands the intent
  and requires any attempt to have failed or been canceled with no money collected or authorized. A completed
  unpaid session can still settle, so only a matching signed delayed failure can release it. Contradictory intent,
  subscription or invoice details keep the guard in place.
- **A reversal can arrive before the payment.** An advisory lock serializes both transactions by PaymentIntent.
  The inbox keeps a digest of an unmatched intent since the same Stripe account handles other sales. If the payment
  follows, the shop records it as reversed and never requests a grant.

## Resuming a flag checkout

- **One payable page per buyer and flag.** A short transaction locks the buyer and checks both the submission and
  its opened flag. It reserves a checkout before contacting Stripe. No transaction waits on Stripe. The shop binds
  the session before giving out its URL and returns the checkout id for use after a browser Back or cancellation.
  An abandoned page never reserves a flag against other players.
- **A fresh request still needs consent.** The same plan, price and coupon can reopen the same page only after
  Stripe confirms the order, an open session and an unpaid balance. A different offer requires the buyer's
  `previous_checkout_id` and confirmation from Stripe that the old page expired. The shop checks again after
  closing it. No clock or return URL retires a published page. A completed page awaiting its webhook stays blocked.
- **An explicit retry of the same plan cannot start another checkout.** When a retry cannot proceed, the shop
  returns `AlreadyExists` with a `CheckoutInProgress` detail. Read that checkout with `GetMyCheckout`. Another
  account's reference or one belonging to a different target answers `NotFound`. A paid order blocks a fresh
  purchase until flags acknowledges the grant. For a subscription the shop must also hear the renewal state.
  An incomplete first payment cannot release that guard. A refused grant waits for its reversal.
- **A lost response can be recovered.** The next request replays an unpublished reservation using the original
  Stripe idempotency key, order, price and coupon. After 23 hours, or a failed replay, the shop retires it only if
  no session was attached. A late response can no longer publish it. A failed replay returns an error so the buyer
  can retry with the current offer.

**Rollout.** Ship the compatible client, stop the previous shop writers and drain their grants before migrating.
Resolve any pending or dead-lettered grants on older pages first. The old writer kept no successful grant
acknowledgement. The migration marks existing paid receipts on unpriced pages without a subscription id or
verified mode as legacy deliveries. Only a drained writer makes that safe. It leaves receipt mode and all dates
untouched. New receipts on those same pages wait for delivery, even if the event is old or its mode unknown.
An active renewal still blocks a second plan.

Start the new backend after migration. Older readers expect every checkout to have a session id. For rollback,
stop writers first and review unbound reservations before applying the down migrations and restarting the
previous version. Drain grant delivery again before dropping the legacy marker. Rolling back the checkout guard
discards only unpublished reservations and the guard fields. It preserves hosted sessions and payment records. Sessions from
before checkout references have no recorded buyer and cannot participate in resumption.

## Choosing credit or cash

The public, attested credit action is `shop.v1.ShopService/UseCredit`. Only shop knows whether a cash order can
still charge. It checks the linked buyer and the aliases from `GetPayable`, then calls the flags module's internal
`UseCredit` once. Flags still owns the credit and adds the time in the same transaction. This works with no catalog.
Switch the client and backend together. The former public flags route is gone so no tab can bypass the check.

- **While a request is running**, the [one API process](composite-layer.md#wiring) registers the buyer and target
  before asking flags. A conflicting choice fails immediately. Concurrent cash requests can still share a session.
  No mutex or database transaction spans a remote call. A disconnected browser cannot release a credit spend in
  flight. The loopback call has seven seconds to hear back from the flags transaction, which has five seconds.
- **Once a checkout exists**, the persisted order protects the buyer through payment, grant or refund. An abandoned
  session only releases on confirmed failure or expiry. A credit request can verify expiry directly with Stripe
  even if the notification was missed. It never closes an open page. An unpublished reservation left after an error
  can retire immediately because the session comparison prevents a late URL from reaching the buyer.
- **A later choice can extend time.** Once flags confirms delivery, the holder can add a credit even while a
  subscription renews. A running renewal continues to bar another cash plan. Other buyers and flags are independent.

This relies on a single API writer. Two live instances would need a common coordinator for the interval between
checking the order and spending the credit. If the internal reply is lost, the spend may have committed. Refresh
the buyer's credits before another deliberate choice. A later request carries no version of the offer the buyer
saw, so a stale tab acting after settlement can still buy an extension.

## A sale

In wallet mode a sale is a cut off the Shekel packs' euro prices, with no coupon: see
[A sale on the packs](wallet.md#a-sale-on-the-packs). What follows is the direct sale, for direct mode only.

**A sale takes a Stripe coupon off every plan's first payment, from one moment until another** (`shop.stripe.sale`: the
coupon, its percent off, `from` and `until`; a sale given in part refuses the boot).

1. The owner makes the coupon in Stripe, in test and live mode: `percent_off`, `duration: once`, `redeem_by` the sale's
   end, limited to the three flag products. `once` keeps the renewals at the full price.
2. The config's percent off must be the coupon's own: it is what the page shows.

- **A checkout sends the coupon only while the sale runs by the server's clock**: after `redeem_by` Stripe refuses it.
- **`ListPlans` tells the sale as raw facts at each call**, so a sale starts and ends with no deploy. A page of an older
  build ignores it, and Stripe's page lowers the price.

## A source's funnel

**A checkout may carry an opaque source (`mail:<id>`), and the shop counts per source the Stripe pages opened and the
ones paid**, for promo's marketing mails.

- **The shop never reads a source.** It is 1 to 64 letters, digits, `:` and `-`, refused otherwise before Stripe, so
  Stripe's metadata never refuses one. A source that does not read back is none: a payment's time never waits on the
  funnel.
- **A page paid is a week's session paid, or a month's or a year's first invoice.** A renewal counts none: it pays for
  no page opened.
- **Each payment counts once, whatever order Stripe tells it in**: a payment is a row per Stripe object that took the
  money, and the funnel is read when asked, never kept as a tally.
- **A refund still counts the page paid**: the mail brought a payment.

## Stripe's events

**`POST /stripe/webhook` is on the admin listener, outside the admin gate**: Stripe's signature says who may call it.
It is mounted only while the shop is on.

- **The endpoint must be made on stripe-go's API version (`2026-10-28.endive`)**: an event of another version is
  refused `400`.
- **Each event is acted on once**: its id is kept in `shop.stripe_events` in the transaction of what it did. A `500`
  makes Stripe send it again, for 3 days.
- **A week is granted on its session paid; a month or a year on its invoice.** A session paid by a bank debit is told
  by `checkout.session.async_payment_succeeded`.
- **`invoice.paid` reads its PaymentIntent from `GET /v1/invoice_payments`**: since API 2025-03-31 an invoice no
  longer names it.
- **`invoice.paid` grants only for `billing_reason` `subscription_create` or `subscription_cycle`.** A change of a
  subscription sends a €0 invoice with no intent, which failed with a `500` until the shop ignored the other reasons.
  Managed Payments also sends a week its own invoice, which is ignored.
- **A full refund or a lost dispute takes the payment's time back, once. A refund in part does nothing**: it is the
  operator refunding the unused time of a flag closed already.
- **A renewal is Stripe's latest word on its subscription, by the event's time.**
- **Not tried in test mode: a dispute, and a refund Stripe makes on its own.** If Managed Payments sends nothing for
  one, the operator closes the flag by hand (`flags_close_flag`).

## Monthly commerce

The [backoffice report](../../backoffice/docs/commerce.md) reads one finished UTC month in this database, even
when Stripe is off. It counts positive, verified live charges, including charges reversed later. No account or
payment identifier leaves the query.

- **The signed Stripe event supplies the mode for flags.** For cosmetics the matching paid InvoicePayment
  supplies it. It must match the checkout environment recorded with the order. Reversals preserve the original receipt mode.
  An earlier transaction without mode evidence stays unclassified, even if its ID looks like a live payment.
  Both reports show separate counts for test and unclassified receipts. Neither can establish gross, payers,
  repeat purchases, reversals or renewals in a live report. An older real purchase can therefore be missing.
- **Invoice accounting follows the provider's payment date in UTC.** New flag invoices use a positive
  `status_transitions.paid_at`. Missing or zero values and weekly Checkout payments use Stripe's signed event
  creation time. The existing grant date, inbox event time and subscription lifecycle still follow the
  event. A delayed notice cannot shorten the buyer's access. Historical dates stay unchanged.
- **Apply the additive receipt-mode migration before deploying the writer.** Older writers leave mode unknown.
  Deploy the report service before the operator UI. During rollback retain the nullable columns and avoid
  relying on older reports that combine modes. The older per-mail source counter tracks page outcomes across
  modes, independently of these financial reports. Keep test activity in an isolated database.
- **Buyers count once across products and currencies.** A repeat buyer paid again after a strictly earlier positive
  charge in either ledger, including earlier that month. Tied timestamps alone prove no order.
- **A checkout id or a source identifies a subscription's first invoice.** For older untagged invoices, an earlier
  invoice matching the buyer, plan, target and agreement timestamp suggests a renewal. Two orders agreed in the
  same second could match. Everything else stays unclassified. Weekly flags and cosmetics are one-offs.
- **Reversals follow the charge month.** A later reversal can change an old report. The current counts and face
  value combine full refunds and lost disputes. A refusal alone proves no reversal. These rows cannot establish
  partial refunds, actual dispute losses, fees or settlement.
- **One snapshot covers charges and inputs.** Indexed lookups check prior payments. The query stops at the 50,001st
  charge across both ledgers and refuses an oversized report in full. All three calls require an operator from the admin
  page, with a five-second deadline, 16 KiB request limit and a shared rate limit of eight calls in a burst,
  replenished at one a second. The connector offers none of these calls.
- **Operator entries live separately.** A single write records the latest operator, save time, up to 20 named costs,
  their completeness and an optional signed net for one month and currency. A revision check prevents concurrent
  edits from silently overwriting one another. Only costs from the latest earlier entry can recur as suggestions.
  The admin gate logs the request. The write leaves payments, subscriptions, cosmetics and flag time intact.

## Shop journeys

The public `shop.v1.JourneyService` accepts a single small observation from an identified guest or registered
session while the shop sells. The session supplies the account, linked status and, for v7 account ids, age band.
The browser supplies a step and bounded dimensions. The source is a mail tag or unknown. Anyone can copy a tag.
It cannot establish acquisition. No URL, referrer, mail id, free-form label, tile, IP or raw user agent belongs
in a report.

- **Eligibility is observed.** The game reports the first accepted take with an offer each UTC day. Shop has no
  dependency on planet and cannot verify that take. A unique index keeps the first observation per account and
  server UTC day across tabs. An account's random event id deduplicates all other retries through retention.
- **Storage is pseudonymous.** A SHA-256 digest of the account UUID permits distinct counts and an exact match to
  the shop's buyers. Someone with an account id can still compute its digest. A separate random journey id lives in
  the tab for 30 minutes to observe sign-in across an account change. It cannot identify a buyer or match a payment.
- **Bounded reporting.** A report is at most 1 KiB. An address bucket allows a burst of 48, then two per second.
  An insert and its two budgets commit together, up to 200 reports per account and 50,000 overall per UTC day. A
  site limit reached appears on reads. The worker prunes at boot and hourly, keeping today and the preceding
  13 UTC days. Neither access nor checkout depends on reporting.
- **Operator-only reads.** `shop.v1.AdminService.GetJourneyFunnel` shares the monthly report's operator check,
  rate limit and deadline. It returns aggregates from one consistent snapshot of up to 14 UTC days including today.
  Filters apply independently to each step. For sign-in attrition they apply to each journey's first matching prompt.
  A linked return within 30 minutes and within the window counts once, even on another account. A prompt still
  within its return window stays open.
- **Hosted checkouts count by open time.** Their current state uses the buyer's checkout matching rules for flags
  and the recorded order state for cosmetics. Page openings, failures and expirations can include tests. Only
  verified live payments show as paid, reversed or refused. Others appear under unknown outcome. Unbound
  reservations never count. Legacy pages without a reference have unknown outcomes and no plan.
  Expiry can include a deliberate offer change. A missing payment can arrive
  later. Neither a cancellation return nor an expired page proves abandonment.
- **Charges count by payment time.** Positive flag and cosmetic payments include renewals and later reversals.
  A reversal can be a full refund or a lost dispute. Repeat payers made at least two matching payments in the
  window. The separate monthly report looks back through earlier months too. Both use the same
  [receipt modes](#monthly-commerce). Unknown mode counts refer to the filtered period, by payment date.
- **Attribution has limits.** Only product and mail-tag filters apply to shop records. With no segment filters the
  panel divides paying accounts and gross payments by distinct observed active accounts, matching both numerators
  on that same account set and period. An account change can break this match. A non-euro charge in the matched
  set suppresses the euro amount. Browser eligibility can include testers. The operator UI also withholds
  conversion and gross per active account when any payment in this window has an unknown mode.
