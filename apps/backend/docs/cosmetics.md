# Permanent cosmetics

The [shop](shop.md) owns the sale, collection and appearance together. Cosmetics give no time, credits, coins,
tiles, abilities or other gameplay benefits. They add no dependency between modules. An account keeps its items
through a season change, a map reset, a price change and the removal of an offer.

## Enabling and pausing sales

Cosmetic sales default to off. To sell, set `shop.cosmetics.enabled` to true, supply the reviewed
`shop.cosmetics.offers` and configure the shop's existing Stripe key, webhook secret and return URL.
The server chooses the environment with `shop.cosmetics.liveMode`.

- **Sandbox** is the default. Use a test key and a separate database. The example and local configs keep sales off.
- **Live** requires `liveMode: true`, a live Stripe key and live one-time prices for direct sales. The production
  config test checks the seven direct products and the wallet-only Void set. For direct sales the client must echo the offer's `live_mode`,
  `amount` and `currency` when creating a live checkout. An older client or a changed price fails before
  reservation. The server still chooses every order term from the catalog.
- **Pause** by setting only `enabled: false`. Keep the current mode, key and webhook secret. Removing the
  offers is safe. Recovery, refunds, existing orders and the collection stay available.

The `20261212194503_cosmetic_checkout_mode` migration records `checkout_live` at reservation, even
before a session ID exists. Earlier orders were sandbox only. The separate `livemode` column remains
evidence from the paid invoice. The server refuses to start if a database contains orders from another
mode or contrary receipt evidence. Restore its original mode and corresponding Stripe configuration.
Use a fresh database for the other environment. The down migration refuses to discard a live order's mode.
Keep the migration and a compatible server when rolling back a catalog change.

Each offer has a stable `productID`, an `amount` in minor units, lowercase `currency` and nonempty `items`.
Direct offers require a Stripe `priceID` matching the tax-inclusive amount. Wallet-only offers omit it.
Each item names its stable `itemID` and `slot` (`frame`, `emote_pack`,
`effect` or `badge`). Bundles can share items with other offers. Never reuse an item ID for another design. A slot change
requires migrating ownership and reservations. Country and season identify the theme. Optional `startsAt`
and `endsAt` bound the time to start checkout, including the start and excluding the end, by the server's clock.
An existing payment can finish after the sale ends.

Collection, order and appearance RPCs are always mounted. Only a signed-in buyer can read their
collection and order, or change a slot. The public batch returns only worn items for at most 100 accounts.

## One frame per player

The map, profile, chat and active player list share the public `frame` slot.
The standalone frames keep their product and item IDs
(`nameplate.solar`, `nameplate.aurora`, `nameplate.tidal` and `frame.orbit`) at €2.99 each.
Rivals (`emotes.rivals`, €1.99) stays independent.
Older clients can set and clear the frame through the `nameplate` slot. Their `nameplate.pl` selects `frame.pl`.

The collection reads granted pieces from `cosmetic_items`. Order status and pending orders always show the
original checkout snapshot, including the former slots and price. The migration converts unpaid reservations
so a delayed payment grants the current items. It keeps a worn frame in a conflict. A worn plate alone
becomes the frame. Only a Poland plate paired with `frame.pl` on the same order is folded into that item.
The existing reservation still blocks a new checkout until the old payment settles or safely expires.

Stop the old writer before migrating. Deploy the matching client and catalog with verified €5.00 Stripe
prices for both packs. Retain the old prices on existing orders for recovery. To pause, keep the migration and
disable sales. The frame down migration restores the original slots of surviving grants and reservations from
their orders. It cannot recover a second worn choice or make new purchases compatible with an old client.

## Country packs and capture effects

The €5.00 Poland and Palau packs have no season or sale window. Each grants a frame, emotes and a capture
effect, in that order. The player chooses each slot independently. Only the client draws the effect. Equipping
one needs no call to Planet and changes no game rules.

| Product | Country | Frame | Emote pack | Effect |
|---|---|---|---|---|
| `pack.pl` | `pl` | `frame.pl` | `emotes.pl` | `effect.pl` |
| `pack.pw` | `pw` | `frame.pw` | `emotes.pw` | `effect.pw` |

With the old writer stopped, the effects migration adds an unworn `effect.pl` to each surviving Poland
pack grant or reservation at no charge. The original order still owns all three items. A delayed payment
unlocks the effect, a failure releases it and a refund revokes it with the other items. The checkout snapshot,
receipt and existing worn choices stay intact. An earlier €4.00 or €4.99 order still awaiting payment
blocks a new checkout. Keep the migration and a compatible server when pausing sales.
The down migration refuses to run once any checkout snapshot includes an effect, even after a reversal,
because an older server cannot read that order.

## Void set

The Void is independent of countries, seasons and the live Void event. Production offers the permanent set
for 125 Shekels. It grants the frame, four emotes and the capture effect together.

To try it in the [Shop sandbox](shop.md#shekels), enable both the wallet and cosmetics and add this entry
to `shop.cosmetics.offers`. The amount and currency are reference fields for the cosmetic catalog.
The wallet supplies the price. Disabling the wallet hides this offer and direct checkout always rejects it.

```yaml
- productID: pack.void
  walletOnly: true
  amount: 500
  currency: eur
  items:
    - {itemID: frame.void, slot: frame}
    - {itemID: emotes.void, slot: emote_pack}
    - {itemID: effect.void, slot: effect}
```

## Complimentary sets

The shop records a gift in `cosmetic_gifts` with its account, product, time and reason. Each piece in
`cosmetic_items` belongs to exactly one order or one gift on the same account. A gift grants its pieces
immediately. A paid checkout grants them on confirmation. Both share the same inventory, slot rules and
duplicate protection. Only orders enter checkout recovery, refunds and sales reports.

Gifts are a database operation for an authorized operator. Verify the account ID and the exact item and
slot pairs in the deployed catalog. In one transaction take the same buyer lock as checkout
(`pg_advisory_xact_lock(hashtextextended(account_id::text, 0))`), insert the gift, and insert all its
pieces with `gift_product_id` and no order ID. Leave them unworn. Abort on any overlap with an owned
or reserved item. After a lost reply, check the gift and its full set of pieces before retrying.
Never replace an existing reservation or write a payment to issue a gift.

Deploy the compatible server before issuing gifts. The down migration refuses to remove existing gifts.

## What makes a purchase unique

A checkout reserves every item in Postgres **before** calling Stripe. A short lock per buyer serializes
intersecting bundles and slot changes. The primary key of `cosmetic_items` permits one reservation or grant per
account and item. Each pending order retains the exact product, items, price, sale terms, consent time and source
from its first attempt. Only the server chooses those terms. A retry of the same product can reuse its order and
original Stripe idempotency key only if the price ID, amount, currency, included item and slot pairs, country,
season and sale window still match. Reordering the same set of items is harmless. An incompatible catalog entry
cannot redirect the buyer to the old offer. The existing reservation remains in force. A different offer sharing
any reserved or owned item is refused in full.

A Checkout URL reaches the browser only after the session ID commits. A lost creation response can be retried
under the same key with the original two-hour Stripe expiry. If that response was lost but Stripe created a session,
the unpublished URL cannot reach the player. During the final 31 minutes before expiry the shop no longer attempts
creation. Until recovery releases the unbound reservation the caller receives a failed precondition. Do not retry
automatically. Read the player's collection to find any outstanding order. A successful response with no URL directs
the caller to read the identified order for its current outcome.

Recovery reads a reservation again at expiry. It only releases an unbound reservation if it still has no session at
the instant of the update. A late binding that wins the race keeps the reservation for verification. A binding that
loses cannot publish a URL. Once bound, only the matching Stripe session determines the outcome. The paid and cancelled
redirects carry an opaque order ID for the buyer's status read. Closing a page or returning from it proves nothing
about payment.

## Confirmation, recovery and reversals

Managed Payments rejects attempts to disable [Adaptive Pricing][adaptive]. The shop leaves that setting to
Stripe. When the buyer pays in local currency, Stripe reports the conversion in `presentment_details`. The
shop verifies the session, line item, PaymentIntent and InvoicePayment against the original catalog amount
and currency saved on the order.

[adaptive]: https://docs.stripe.com/payments/currencies/localize-prices/adaptive-pricing?payment-ui=stripe-hosted

The existing signed webhook needs `checkout.session.completed`, `checkout.session.async_payment_succeeded`,
`checkout.session.async_payment_failed`, `checkout.session.expired`, `charge.refunded` and
`charge.dispute.closed`. Use the shop's existing API version. The Stripe key needs permission to create and
retrieve Checkout Sessions with expanded line items and PaymentIntent, and to list Invoice Payments by
PaymentIntent. A cosmetic session is marked with `cosmetic_order_id` and carries no flag plan.

The signed event and its object must both state the configured mode for cosmetic sessions, full refunds
and lost disputes. Reversal hashes are isolated by mode. A notification triggers a fresh Stripe read.
The session, expanded price, any PaymentIntent and the InvoicePayment must each confirm that same mode.
One line at quantity one must match the order's price ID, currency
and total, and the session must match the order and buyer. Granting requires a complete paid session and a
succeeded PaymentIntent for the same amount received. A completed unpaid checkout stays reserved while the
payment processes, even if an expiry or failure notice arrives. An unpaid expired session without an intent
can release only an order that never recorded one. Once an intent is known, a failure or expiry must match
that intent, with zero received and status `canceled` or `requires_payment_method`. Missing, conflicting or
ambiguous evidence keeps the reservation for another check. The recovery worker checks outstanding sessions
in bounded batches, including payments whose webhook was missed. It never creates a new session or holds a
database transaction during a Stripe call.

**The charge month follows payment success in UTC.** Managed Payments issues an invoice for a one-off.
The shop reads `status_transitions.paid_at` on the [Invoice Payment](https://docs.stripe.com/api/invoice-payment/object).
Exactly one paid invoice payment must match the PaymentIntent, currency, full amount and the session's invoice
ID when supplied. Recovery retries until Stripe supplies this evidence. Intent creation, webhook delivery,
reversal and recovery can all happen in different months and never determine the charge date. A late
confirmation can change a past month's gross and the repeat-buyer count in a later month. Payouts and net
settlement remain separate. Verify this lookup for immediate and delayed payments before enabling sales.

The matching InvoicePayment supplies the receipt mode alongside the payment time. A test payment can grant
the test collection and still contributes nothing to live gross or paying accounts. A reversal alone proves
neither mode nor payment date. See [monthly commerce](shop.md#monthly-commerce) for coverage and rollout.

The paid state grants the complete collection in one commit. A full refund or lost dispute removes only
the affected order's items, including worn ones, in the same commit as the reversal. A partial refund leaves
the collection alone. A reversal can arrive before the first event naming the PaymentIntent, so the shop keeps
a hash of each reversed intent and serializes both paths by intent. This avoids storing unrelated raw intent
IDs and prevents a late confirmation from restoring an item. A matching reversal ends access immediately,
even when it races expiry. An order reversed before payment confirmation has no `paid_at` and contributes
nothing to the ledger yet. Both recovery and later notices can still verify the original charge. Once verified,
the order stays reversed and the charge and reversal count together in the payment month. A later purchase
keeps its items. Duplicate deliveries converge on the same order state. Cosmetic grants do not emit
the shop's flag payment events.
