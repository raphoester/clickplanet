# The Shekels wallet

**Funding and spending are separate decisions.** A verified top-up adds integer Shekels to one linked account.
Only a separate confirmation spends them. Even an exact shortfall leaves the buyer free to choose a different
item later. The balance has no expiry, transfer, cash-out or automatic refill. Earned [Coins](coins.md), flag
credits and existing direct purchases retain their own rules.

## Operating the sandbox

Use the [Shop sandbox configuration](shop.md#shekels-sandbox) with isolated test data, Redis and Stripe.
`shop.wallet.enabled` defaults to false. Enabling it replaces direct checkout creation and resumption for
cosmetics and flag time together. Earlier hosted pages can still settle. Keep the original credentials, webhook
and prices needed to verify them. Keep one Shop writer because choices between flag credits, cash and Shekels
share an in-process guard.

To pause wallet purchases, restore the direct **test** configuration and disable the wallet switch. Keep the
same test key and webhook. A database with orders still runs delivery, rejection handling and reconciliation
and serves private receipts. Removing the key interrupts provider verification. Live keys and recorded live
receipts block the sandbox. An old receipt with no recorded mode cannot establish that a database is safe.
Use a fresh database for a different environment.

After the first deployment, any rollback image must include both Shop migration
`20261212232016_shekels` and Progression migration `20261212232408_paid_freeze_decisions`. The server
checks each recorded version at startup, even when the wallet is off. Retain the freeze decisions so a
retried delivery cannot grant a second freeze. The Shop down migration refuses to discard wallet orders
or reversal evidence. A direct-only server checks for wallet history once at startup and skips the
additional workers when there is none.

## Prices and retries

The public catalog uses integer quantities and EUR cents. Only top-ups have a euro price.

| Shekels | 50 | 250 | 500 | 1,000 | 1,875 |
|---|---:|---:|---:|---:|---:|
| EUR cents | 200 | 950 | 1,800 | 3,400 | 6,000 |

For a requested product, Shop subtracts the current signed balance from its cost. A positive gap up to
1,875 rounds up to the nearest five with a minimum of 15. Shop interpolates between the surrounding pack
points, starting at zero, and rounds the total **up once** to a whole cent. A 75-unit gap costs 294 cents.
A five-unit gap buys 15 for 60 cents, leaving ten after the purchase. Larger gaps require a separate pack.
There is no arbitrary quantity input. The smallest pack supplies a comparison for other packs only.

The buyer sends a UUID per decision, explicit consent and the expected amount. The same buyer and UUID
must refer to the same terms, even across a restart. Shop generates a different, globally unique order ID
for Stripe and grant recipients. Several tabs can share a pending page with the same quantity, price and SKU.
Each request key retains that association after settlement. An exact quote names its product, so it remains
distinct from an unscoped pack of the same size. Attribution stays with the first request.

Shop reserves before contacting Stripe, binds the session before publishing a URL and rechecks the shortfall
and cosmetic ownership before returning the URL. A settled replay can return the receipt after a product leaves
the catalog. Each session has a fixed two-hour expiry. An uncertain creation can reuse its key until the final
31 minutes. Recovery expires an unpublished reservation only while it remains unbound. Bound orders require
provider verification. Closing Checkout or following a return link proves nothing about payment.

## Posting and reversing funds

`wallet_orders` preserves the quote and consent. The balance is the sum of append-only `wallet_entries`.
Every posting holds the same transaction-scoped buyer lock as [permanent cosmetics](cosmetics.md).
Payment and reversal also take the intent lock first. An early reversal leaves a digest of the unknown
intent so a later verification can post the credit and compensation in one commit.

Only a matching test session, price, buyer, PaymentIntent and successful captured card charge can credit an
order. Confirmation, a buyer's status check and recovery can race. Only the first successful verification
adds funds. Subsequent evidence can increase the cumulative refund. A lost dispute reverses the full pack.

For each top-up the revoked units are `floor(original units × cumulative refunded cents / original cents)`.
Shop posts only increases. A small refund can change the cents before it revokes any units. Repeated or
older notices cannot reduce the total. A 190-cent refund on 250 units for 950 cents revokes 50 units. The receipt keeps
the original 250 and 950 alongside the adjustment. The latest 50 activity rows show net changes and net prices.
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

## Recovery limits

The worker wakes once a minute and handles two independent quotas. It claims the oldest due orders with
`FOR UPDATE SKIP LOCKED`, commits the claim, then makes calls sequentially outside the transaction.

| Work | Maximum per tick | Next attempt |
|---|---:|---|
| Outstanding checkouts, grants and revocations | 32 combined | Two minutes after claim |
| Paid orders checked for missed refunds and lost disputes | 8 | 24 hours after claim |

New deliveries first become due after one minute and bound checkouts after two. The first paid recheck is
due 24 hours after payment. Full reversal ends the checks. The paid quota allows at most 11,520 scheduled
checks per day. Larger histories or slow providers extend the interval. Each bound checkout check retrieves
one expanded session and may also query disputes. Provider retries, webhooks and buyer requests are additional
traffic. Each Stripe HTTP request has a 15-second timeout and each delivery RPC has ten seconds. These
are per-call limits. A batch can take longer than a minute. Look for `wallet recovery failed` in the logs
and check the oldest due `check_at` alongside the state and `revoking` flag before investigating a backlog.
