# The Shekels wallet

**Funding and spending are separate decisions.** A verified top-up adds integer Shekels to one linked account.
Only a separate confirmation spends them. Even an exact shortfall leaves the buyer free to choose a different
item later. The balance has no expiry, transfer, cash-out or automatic refill. Earned [Coins](coins.md), flag
credits and existing direct purchases retain their own rules.

## Operating the wallet

[Production](../../../deploy/vps/README.md#the-shop) sets `shop.wallet.enabled` and `shop.wallet.liveMode`
to true. Both default to false. Use the [Shop sandbox](shop.md#shekels) with isolated test data, Redis
and Stripe. Keep one Shop writer because choices between flag credits, cash and Shekels share an
in-process guard.

For live funding, the operator sells game credits through standard Checkout. Confirm the
[seller, product classification and registrations](../../../docs/storefront.md#shekels)
before accepting money. Prices include any applicable tax. Check a test payment with the chosen code,
including an address that incurs tax. The Checkout Session total must equal the agreed euro amount.

- Use the matching key, webhook, HTTPS return URL and cosmetics mode. Keep the direct prices for
  earlier hosted pages and subscriptions.
- Set `shop.wallet.taxCode` to the verified Stripe product tax code. Validation checks the format only.
  The order preserves its code and mode for recovery. A code in sandbox mode exercises the tax path.
- Before switching, check that recorded wallet, flag and cosmetic payment modes match the Stripe key.
  Old flag receipts without mode evidence stay unclassified.
- Pause **new funding** with `shop.wallet.pauseTopUps: true`. Players can spend their balances and
  open pages can still settle. Keep the key, webhook and [recovery worker](#recovery-limits) running.
  Disabling the wallet stops spending and restores configured direct sales. Earlier orders still
  protect their flag targets.

After migration, any rollback image must include Shop migrations through `20261222205034_wallet_gifts`
and Progression migrations through `20261222164253_streak_repair`. The server checks each recorded version
at startup, even when the wallet is off. The quantity limit applies to both funding and spending.
Restoring the old limit fails if any order exceeds 1,875 Shekels. Retain the freeze and repair decisions so
a retried delivery keeps its original outcome. The Shop down migration refuses to discard wallet orders
or reversal evidence. A direct-only server checks for wallet history once at startup and skips the
additional workers when there is none.

## Local payment methods

`shop.wallet.localPayments` defaults to false. Production enables it so Stripe Checkout can
offer cards, BLIK, Bancontact, EPS, MB WAY and Satispay on new orders. Stripe filters that
list by the merchant's settings, buyer, currency and amount. Keep card support enabled. No bank
selection, account numbers or payment codes pass through the game.

[Adaptive Pricing](https://docs.stripe.com/payments/currencies/localize-prices/adaptive-pricing)
lets the payer choose a local total, including PLN for BLIK. Stripe handles conversion. Match
the Session, line, PaymentIntent and charge in EUR. The local amount never changes the number
of Shekels, the EUR ledger or the refund calculation.

The order records this switch before the first Stripe request. Retries reuse the original method
list and currency settings even after a timeout, restart or rollback. Treat each list and its order
as immutable. A future change needs a distinct stored version. Turn the switch off to return **new**
orders to cards. Keep the matching gateway and schema for earlier orders. The down migration refuses
to erase a local payment choice.

## Prices and retries

The public catalog uses integer quantities and EUR cents. Only top-ups have a euro price.

| Shekels | 50 | 125 | 350 | 1,000 | 3,000 |
|---|---:|---:|---:|---:|---:|
| EUR cents | 200 | 400 | 980 | 2,400 | 6,000 |
| Saving per Shekel vs. the 50 pack | 0% | 20% | 30% | 40% | 50% |

One week, month and year of flag time cost 125, 350 and 3,000 Shekels respectively.

For a requested product, Shop subtracts the current signed balance from its cost. A positive gap up to
3,000 rounds up to the nearest five with a minimum of 15, or more where the [floor](#never-at-a-loss) asks. Shop interpolates between the surrounding pack
points, starting at zero, and rounds the total **up once** to a whole cent. A 75-unit gap costs 267 cents.
A five-unit gap buys 15 for 60 cents, leaving ten after the purchase. Larger gaps require a separate pack.
There is no arbitrary quantity input. The smallest pack supplies a comparison for other packs only.

The buyer sends a UUID per decision, explicit consent and the expected amount. The same buyer and UUID
must refer to the same terms, even across a restart. Shop generates a different, globally unique order ID
for Stripe and grant recipients. Several tabs can share a pending page with the same quantity, price and SKU.
Each request key retains that association after settlement. An exact quote names its product, so it remains
distinct from an unscoped pack of the same size. Attribution stays with the first request.

Shop reserves before contacting Stripe, binds the session before publishing a URL and rechecks the shortfall
and cosmetic ownership before returning the URL. New and pending checkouts must match the current catalog
before Shop returns a link. An already issued page can still settle at its original price. A settled replay
returns the original receipt even after the pack or product leaves the catalog.
Each Stripe session has a fixed two-hour expiry. An uncertain creation can reuse its key until the final
31 minutes. Recovery expires an unpublished reservation only while it remains unbound. Bound orders require
provider verification. Closing Checkout or following a return link proves nothing about payment.

## A sale on the packs

**A sale is one percent off the euro price of every pack, from one moment until another** (`shop.wallet.sale`: a
`name`, `percentOff`, `from`, `until`). Item prices in Shekels never change. It starts and ends by the server's clock,
with no deploy. A sale given in part, or with a name outside the list, refuses the boot.

- **A pack's sale price is `list × (100 − percent) / 100`, rounded up once to a whole cent.** An exact shortfall
  interpolates between the sale's pack points, so a gap never costs more than the sale's next pack.
- **The catalog tells it as facts**: each pack's price now, its list price while on sale, and the sale's name, percent
  and end. The page does no money arithmetic on a pack: it shows the server's cents. The buyer still sends the
  expected amount; a tab that still shows the sale after its end is refused like a changed catalog.
- **Stripe charges the sale price as the session's amount.** No coupon: a coupon is a second number that could
  disagree with ours. The order keeps the list price and the percent (`list_cents`, `sale_percent_off`, and in the
  session's metadata). `cents` stays what was paid, so the refund share and the commerce report need no change. An
  order agreed on sale settles at its price after the sale ends, like any issued page.
- **The name only picks the page's title** (`sale`, `black_friday`, `christmas`, `new_year`, `season_start`), so the
  title fits the date. A page shows a name it does not know as a plain sale.
- **No sale while `shop.wallet.xsolla.enabled`**: Xsolla sells at fixed item prices, and a buyer must pay the same euros
  whatever the method. The boot refuses both on.

### Never at a loss

**`margins.Rule` says what a tax-inclusive euro charge leaves once VAT and Stripe's fee are taken** (`shop.wallet.fees`).
Its defaults are a worst case from [Stripe's price list for an account in Bulgaria](https://stripe.com/en-bg/pricing)
and its [local methods page](https://stripe.com/en-bg/pricing/local-payment-methods):

| Input | Default | Why |
|---|---:|---|
| `fixedCents` | 26 | BLIK and MB WAY take €0.26; a card €0.25 |
| `percentBasisPoints` | 565 | an international card 3.15%, + 2% conversion, + 0.5% Stripe Tax |
| `vatPercent` | 27 | the highest VAT in the EU (Hungary) |
| `minimumCents` | 50 | [Stripe's smallest EUR charge](https://docs.stripe.com/currencies#minimum-and-maximum-charge-amounts) |

They are a ceiling, not a measure: check them against real settled receipts before a sale. Nothing in the shop's
tables holds a top-up's Stripe fee: Stripe's balance transaction has it, and the operator enters a month's signed net
by hand ([commerce](../../backoffice/docs/commerce.md)).

- **No charge the catalog can produce may leave zero or less.** The boot refuses a list or a sale under which a pack,
  or the smallest shortfall, fails the rule. Under the worst case a charge must be at least 36 cents.
- **A floor on every charge**: Stripe's minimum and the rule's. A shortfall under it buys more Shekels, five at a time,
  until its price reaches the floor; it never charges more for the same Shekels. With the list, the smallest shortfall
  stays 15 Shekels for €0.60. At 30% off it is 20 for €0.56, at 50% off 25 for €0.50. The catalog sends that smallest
  quantity (`smallest_top_up`).

| Pack | List | 30% off | 50% off | Left at list, worst / typical | Left at 50% off, worst / typical |
|---:|---:|---:|---:|---:|---:|
| 50 | €2.00 | €1.40 | €1.00 | €1.20 / €1.38 | €0.47 / €0.56 |
| 125 | €4.00 | €2.80 | €2.00 | €2.66 / €3.00 | €1.20 / €1.38 |
| 350 | €9.80 | €6.86 | €4.90 | €6.90 / €7.72 | €3.32 / €3.74 |
| 1,000 | €24.00 | €16.80 | €12.00 | €17.28 / €19.27 | €8.51 / €9.51 |
| 3,000 | €60.00 | €42.00 | €30.00 | €43.59 / €48.55 | €21.67 / €24.15 |

"Typical" is 20% VAT and a European card with Stripe Tax: 2% + €0.25.

### Running a sale

1. Check the fee defaults against the last settled top-ups (Stripe's balance transactions).
2. **Start no sale within 30 days of the end of the last one.** EU price rules make the struck price the lowest of the
   30 days before the sale; the packs' list price is that price only when no sale ran in those days. Nothing in code
   checks this.
3. Keep `shop.wallet.xsolla.enabled: false`.
4. In `backend.yaml`, under `shop.wallet`:

   ```yaml
   sale:
     name: christmas
     percentOff: 30
     from: 2026-12-20T09:00:00Z
     until: 2026-12-27T23:00:00Z
   ```

5. Deploy before `from`. The boot names the pack or the shortfall that would leave no money. Remove the block after
   `until`, before the next sale's config.

## Card-free top-ups through Xsolla

**Cards stay on Stripe. Xsolla sells only the card-free methods**: paysafecard vouchers, phone credit and Turkey's
E-PIN, at the same euro prices, with no surcharge. Xsolla is the merchant of record: it collects, charges the tax,
sends the receipt, refunds and pays out. The 3,000 pack and exact shortfalls stay card-only (`wallet_card_free`
refuses them in the database too).

- **One switch, off by default**: `shop.wallet.xsolla.enabled`, apart from `pauseTopUps`. Off: the catalog lists no
  method, `CreateTopUp` refuses one, and new orders pay by card. With the credentials still set, notices and recovery
  of earlier orders go on. Without credentials the webhook is not mounted at all.
- **Live and sandbox follow `shop.wallet.liveMode`.** A sandbox notice on a live server, or the reverse, is refused,
  and the page opens only the Pay Station of its mode. Sandbox and live number their orders and transactions apart, so
  the same number can come from both: a sandbox order is `xs_test_order_N` (live `xs_order_N`), and a payment row is
  known by its mode and transaction, never the transaction alone.
- **The country is Cloudflare's** (`Cf-Ipcountry`), kept on the order and sent to Xsolla locked
  (`allow_modify: false`). An unknown country sees cards only. The buyer never names a method id: the config maps a
  method to Xsolla's id, its countries and its packs, and the catalog lists the methods of the buyer's country only.
- **Credit exactly once, through the wallet's own paths.** A paid notice, the buyer's return and recovery all end in
  the same `Apply`; a second one changes nothing. A refund, a partial refund, a cancellation and a chargeback all
  arrive as refund notices and go through the Stripe reversal path: revoked Shekels only grow, and a partial refund
  counts its share of the euro price. A refund before the payment is answered 500, so Xsolla sends it again later.
- **A partial refund has no id of its own.** It is known by the transaction and a digest of every field Xsolla documents
  for it: `refund_details.date`, `transaction.date`, the code, the author and the amount in `purchase.total`. Two
  equal refunds on different dates are two refunds; a notice sent again is one. Xsolla has already paid the buyer
  back, so one without `refund_details.date` is still taken, by its other fields, with a warning: an equal undated
  refund later would count as the same one. Its share is of what the buyer paid: the euro price, or else the payment
  row's amount, or else the notice's `payment_details.payment` (equal to the refund is a full reversal). A share
  rounds up to the cent and the total stops at the pack, so refunds that add up to the payment always reverse the
  whole order and rounding never refuses one.
- **Each notice is checked**: the SHA-1 signature over body and secret, in constant time, first; then the project, the
  order (`user.id` is our order UUID, bound to Xsolla's order id before the page opens), the item and the euro amount,
  and the mode. Free and bonus items (`is_free`, `is_bonus`, or a price of zero) are ignored: the one paid item must be
  the pack, once, at its euro price. `user_validation` answers Xsolla's codes: `INVALID_USER` for an order we do not
  know or that is closed.
- **A refused money notice is never silent.** When a paid, canceled, refund or partial refund notice fails a check
  for good, the server answers 400 and journald logs it at error level with the order, the session and the
  transaction. Xsolla never retries a 4xx. A refused payment says `Xsolla took a payment the shop refused`: with
  Xsolla's automatic refund on (runbook, step 2) the buyer is refunded at once, else the operator refunds the buyer in
  Xsolla or credits the order by hand. A refused refund says `Xsolla gave money back that the shop did not take
  back`: the operator takes the order's Shekels back by hand. A 500 would be retried for days and then dropped. A fault on our side (database,
  timeout) still answers 500, so Xsolla retries it. A refund for a payment we never saw logs `an Xsolla refund names no
  payment the shop knows` and answers 500 for Xsolla's 48 hours of retries.
- **A missed notice heals**: the buyer's return and recovery search Xsolla's orders and check what a paid notice
  checks (our UUID as the user, one paid item, neither free nor a bonus, the pack's euros). An open order is checked
  again every 30 minutes after two hours, and closes after 26 hours (a voucher can be paid late). An open order the
  search finds and refuses (another price, item or mode) closes at once, with one `wallet recovery failed` error that
  names it, so it never takes the Xsolla budget again. Paid orders are
  checked daily for 180 days after payment, then never: a `canceled` status counts as a full refund. A reversed one is
  not checked again. The search states no fees, so a healed order has no payment row until its late notice comes; its
  refunds find it by the order id Xsolla signs.
- **Xsolla never delays Stripe.** Recovery handles every card and delivery order first, then the Xsolla orders in one
  40-second budget per run, each search in 20 seconds. What does not fit waits for the next run.
- **The method actually paid is Xsolla's**: Pay Station can let a buyer switch, and no token setting locks the method
  or hides the list (`is_payment_methods_list_mode` only chooses the first screen). So the payment row keeps the method
  id and name Xsolla reports, and the backoffice shows them as "Paid with". Cards stay on Stripe only if the project
  offers no card method (runbook, step 1).
- **The figures are kept**: `wallet_xsolla_payments` holds Xsolla's transaction, the method's id and name, what the
  buyer paid in their currency, Xsolla's fee, the method's fee and the payout in euros. The revenue view splits payouts
  by method, the monthly break-even counts the payouts as receipts ([commerce](../../backoffice/docs/commerce.md)),
  and the journey funnel counts checkouts by method.

**What the sandbox showed** (December 2026): the order is always in euros; the fees come in the buyer's currency.
PLN was converted at 4.755 per euro and showed 20% VAT, not Poland's 23%: check the live rate and tax. Phone credit
paid out the least, then E-PIN, then paysafecard, and all three pay out less than a card. E-PIN Gpay (3058) shows the
price in lira and needs no code typed on Xsolla's page, so Turkey gets it rather than MTCEPIN (2991). Pay Station asks
the buyer to confirm their legal age under Xsolla's terms, loads ads scripts and a chat, and after a payment showed a
"choose a bonus" picker of demo items.

**What Xsolla's agreement asks of us** (the Licensing Agreement the owner accepts in the Publisher Account):

- **No Xsolla figure in this repository or in a pull request.** The repository is public, and the agreement keeps
  Xsolla's fees, our payouts and its reports out of public text. They are in the backoffice revenue view and in
  Xsolla's account. Naming Xsolla as the seller is allowed, and the terms pages must do it.
- **Shekels are never exchanged for money, and never resold between players.** A feature that does either needs
  Xsolla's written consent first.
- **Tell Xsolla before a declared fact of the game changes**: the age rating (13+), paid random rewards, paid
  tournaments, pre-orders. Today the boxes are free and no purchase gives a random reward, so none is declared.
- **The price on Xsolla's page is Xsolla's.** We give a euro price; Xsolla may add costs and convert at its own rate.
  So the terms pages promise the quantity, not the total.
- **The tax interview comes before the first sale**, or Xsolla withholds tax on the payout.
- **A monthly report is final 90 days after we get it.** Compare it with `wallet_xsolla_payments` before then.
- **An incident that touches card-free buyers' data**: write to `security.incident@xsolla.com` within 24 hours.
- **The way out is the switch.** Only Xsolla can end the agreement at will; we stop selling with `enabled: false`,
  and there is no fee while nothing sells.

### Runbook

**Switch on** (the owner signs Xsolla's agreement and tax forms first):

1. In Xsolla's Publisher Account, project settings: **webhooks** to `https://api.clickplanet.lol/xsolla/webhook`, with
   its secret key. **Items**: one per card-free pack, SKUs as in `items`, each priced in EUR as the pack, enabled and
   shown in the store (a hidden item gives error 1455). Turn off rewards and bonus pickers, and promotions on these
   items.
   **Mandatory: switch on only the payment methods `methods` lists, and no card method.** Nothing in our code can stop
   a buyer from picking another method Xsolla offers on its page. The method's id is in Pay Station's settings.
2. **Mandatory: ask Xsolla (the account manager, or csm@xsolla.com) to turn on automatic refunds** for a payment
   notice we refuse. Without it, a refused paid notice leaves the money charged until the operator acts on the log.
3. An **API key** for the project. Set the Actions secrets `XSOLLA_API_KEY` and `XSOLLA_WEBHOOK_SECRET`.
4. In `backend.yaml`, under `shop.wallet`, the `xsolla` block of `cmd/api/example.yaml`, with
   `apiKey: env://XSOLLA_API_KEY`, `webhookSecret: env://XSOLLA_WEBHOOK_SECRET` and `enabled: true`. Remove a line of
   `methods` to hide that method; remove a country from its list to hide it there.
5. Deploy. Check: a German address sees Card, paysafecard and Phone credit on the 50 pack; Xsolla's "send test
   webhook" answers 204 or `INVALID_USER`; journald shows `Xsolla notification heard`.

**Pause**: `pauseTopUps` stops all top-ups, card or not. `enabled: false` stops only new Xsolla orders and keeps the
rest. **Never remove the credentials while an Xsolla order can still change**: refunds can come months later.

**Test locally**: a test database and Redis ([local stack](../../../docs/local-stack.md)), a sandbox project, the
block above with `liveMode: false`, and a `cloudflared` quick tunnel to the admin listener for the webhook. Send
`Cf-Ipcountry` yourself, since no Cloudflare stands in front. Sandbox methods finish with a Continue button.

## Posting and reversing funds

`wallet_orders` preserves the quote and consent. The balance sums append-only `wallet_entries`,
`wallet_direct_returns` and `wallet_gifts` for the buyer in the current environment.
Every posting holds the same transaction-scoped buyer lock as [permanent cosmetics](cosmetics.md).
Payment and reversal also take the intent lock first. An early reversal leaves a digest of the unknown
intent so a later verification can post the credit and compensation in one commit.

Only a matching session, price, buyer, PaymentIntent and successful captured charge from an allowed
method can credit an order. A redirect can start the charge before the buyer approves it. For these
payments, use the Stripe balance transaction to date the receipt. Keep checking while that evidence
is missing. Confirmation, a buyer's status check and recovery can race. Only the first successful verification
adds funds. A refund notice triggers a check of the actual refunds for that charge. Shop records each
refund by a digest of its ID and checks that its amount and payment match. Only successful refunds count.

Stripe can [report a failure after an initial success](https://docs.stripe.com/testing#refunds).
A failed or canceled refund overrides earlier evidence for that same ID. Shop restores the affected
units with a new ledger entry. A duplicate notice or an older successful read cannot remove them again.
A lost dispute still reverses the full pack. Earlier test orders can have a cumulative reversal without
any refund IDs. The recorded amount is a minimum because a later read cannot establish which refund
or dispute produced it.

For each top-up the revoked units are `floor(original units × cumulative refunded cents / original cents)`.
Shop records each change in refunded cents, including a posting of zero units when rounding leaves the
balance unchanged. The signed `refund_delta_cents` is positive for money returned to the buyer and
negative for a correction. Live reports use the UTC date when the database records the adjustment.
A late notice cannot move a refund into a previous month.
A 140-cent refund on 350 units for 980 cents revokes 50 units. The receipt keeps the original 350 and
980 alongside the adjustment. The latest 50 activity rows show net changes and net prices.
A reversal can put a buyer in debt. Existing purchases stay delivered and spending requires enough funds again.

## Delivery and compensation

A permanent item or bundle commits with its debit. Each piece belongs to exactly one direct order, gift
or wallet spend on that account. Any overlapping reservation or grant blocks the whole purchase. A spend
never creates a cash receipt.

Flag durations are one-time grants. [Flags](flags.md) checks eligibility, and Shop checks aliases, pending
orders and renewals. A streak freeze goes to [Progression](progression.md). Both receive a stable grant ID
derived from the spend. Shop commits the debit and a processing receipt before asking for the grant.
An ambiguous result stays processing. A permanent refusal restores the debit once.

A submission rejection persists its cutoff and queues revocation of every affected grant in the same
transaction, including already delivered time. An earlier preflight cannot slip a debit past that cutoff.
An appeal can accept a later purchase. Shop retries `TakeBackTime` until acknowledged before restoring
funds. Flags remembers cancellation even before the grant arrives. Late grant replies cannot overwrite
revocation, and recovery continues after the event subscriber stops retrying.

## Complimentary Shekels

An authorized operator can credit a verified account directly in `wallet_gifts` after the matching
server is deployed. In one transaction, first take the wallet's buyer lock with
`pg_advisory_xact_lock(hashtextextended(account_id::text, 0))`. In a subsequent statement check the
balance, then insert a positive `delta`, the account, `livemode`, a stable `gift_key` and a reason.
Retry with the same account and key using `ON CONFLICT (account_id, gift_key) DO NOTHING`.
Verify the existing row on a conflict. The down migration refuses to discard gifts.

The buyer sees a gift in recent activity under `wallet.gift`. It has no checkout, sales receipt,
refund or effect on the streak repair deadline. The buyer still confirms each purchase.

## Streak repair

The public catalog sets the repair price at 15 Shekels. The private `GetMyStreakRepair` read asks
[Progression](progression.md#repairing-a-broken-streak) for the buyer's most recent broken streak of at least
two days. The offer lasts until the end of the first UTC day the streak reads zero. Dismissing the loss,
playing again or leaving for checkout preserves the offer. The loss date identifies the target on both
the shortfall order and the separate, buyer-confirmed spend.

A top-up reserved during that UTC day can extend the deadline to 30 minutes after Shop first verifies and
credits it, capped at the end of the following UTC day. This includes a regular pack. Neither an unverified
redirect nor another notification for the same payment changes the deadline. The extra time is for spending.
A checkout started during the extension cannot extend it again. A late payment still credits the wallet.

Shop checks the target before returning a checkout URL. Under the buyer lock, a processing or delivered
repair blocks another targeted top-up or debit for that loss. The spend records its deadline and consent
time for retries. Progression rechecks the loss under the same lock as a take. A refusal restores the
Shekels once. A missing reply leaves the spend processing until the recorded decision is known.

## Withdrawn flag approvals

Shop matches the grant ids in `FlagApprovalWithdrawn` to purchases for the submission or flag. Before opening,
a rejection that withdraws approval identifies held grants for the submission alone.

- A wallet spend gets its actual debit back, even if the successful grant response was lost. The buyer lock
  and a unique index shared with ordinary returns prevent two credits for one spend.
- A direct Stripe receipt still paid gets the catalog cost of that duration in Shekels. There is no currency
  conversion. The payment id keys a separate posting because direct purchases have no wallet order. The
  original cash receipt stays paid. Its live or test mode must be known and match the running environment.
  Leave unclassified receipts or products without a catalog price to support. Test receipts cannot fund a live wallet.
- Flags replaces spent time credits itself. No provider refund follows from this event.

The first automatic return reserves its method in `payment_returns`, keyed by payment id. The provider path
commits the reservation before contacting Stripe, since a lost reply can still mean money moved. The wallet
path commits it together with the posting. A later support refund leaves the Shekels in place.

The consumer retries failed writes, unknown grants and missing prices. It processes the other grants even
when one fails. Each committed payment survives and a replay skips it.
If retries run out, inspect `events:dead` before replaying the fact. Older game pages see the existing returned
amount and receipt state. The new reason is internal to the ledger.

## Recovery limits

The worker wakes once a minute and handles two independent quotas. It claims the oldest due orders with
`FOR UPDATE SKIP LOCKED`, commits the claim, then makes calls sequentially outside the transaction.

| Work | Maximum per tick | Next attempt |
|---|---:|---|
| Outstanding checkouts, grants and revocations | 32 combined | Two minutes after claim |
| Paid and reversed orders checked for refund changes and lost disputes | 8 | 24 hours after claim |
| Of which Xsolla orders: after the rest, in 40 seconds per run | in the quotas above | 24 hours paid, 180 days at most |

New deliveries first become due after one minute and bound checkouts after two. The first paid recheck is
due 24 hours after payment. A fully refunded payment still needs checks in case a refund fails later.
The paid quota allows at most 11,520 scheduled
checks per day. Larger histories or slow providers extend the interval. Each bound checkout check retrieves
one expanded session and may also query refunds and disputes. Provider retries, webhooks and buyer requests are additional
traffic. Each Stripe HTTP request has a 15-second timeout and each delivery RPC has ten seconds. These
are per-call limits. A batch can take longer than a minute. Look for `wallet recovery failed` in the logs
and check the oldest due `check_at` alongside the state and `revoking` flag before investigating a backlog.
