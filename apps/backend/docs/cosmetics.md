# Permanent cosmetics

The [shop](shop.md) owns the sale, collection and appearance together. Cosmetics give no time, credits, coins,
tiles, abilities or other gameplay benefits. They add no dependency between modules. An account keeps its items
through a season change, a map reset, a price change and the removal of an offer.

## Sales are off

All shipped configurations omit the catalog. Only a private test configuration can enable sales. It requires
`shop.cosmetics.enabled`, nonempty `shop.cosmetics.offers` and the existing shop's complete Stripe test setup,
including webhook signing. The backend rejects enabling with a live key and rejects live Checkout Sessions.
Live activation would require explicit approval, a code change and separately reviewed offers and Stripe prices.

Each offer has a stable `productID`, one Stripe `priceID`, tax-inclusive `amount` in minor units, lowercase
`currency` and nonempty `items`. Each item names its stable `itemID` and `slot` (`nameplate`, `frame`,
`emote_pack` or `badge`). Bundles can share items with other offers. Never reuse an item ID for another design
or change its slot. Country and season identify the theme. Optional `startsAt` and `endsAt` bound the time to
start checkout, including the start and excluding the end, by the server's clock. An existing payment can
finish after the sale ends. The illustrative catalog and prices live only in tests.

The sales switch hides the catalog and refuses checkout. Keeping the Stripe test setup in place lets the
webhook and recovery finish existing orders while sales are off. Collection, order and appearance RPCs
are always mounted. Only a signed-in buyer can read their collection and order, or change a slot. The public
batch returns only worn items for at most 100 accounts.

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

The existing signed webhook needs `checkout.session.completed`, `checkout.session.async_payment_succeeded`,
`checkout.session.async_payment_failed`, `checkout.session.expired`, `charge.refunded` and
`charge.dispute.closed`. Use the shop's existing API version. The test key needs permission to create and
retrieve Checkout Sessions with expanded line items and PaymentIntent. A cosmetic session is marked with
`cosmetic_order_id` and carries no flag plan.

A notification triggers a fresh Stripe read. One line at quantity one must match the order's price ID, currency
and total, and the session must match the order and buyer. Granting requires a complete paid session and a
succeeded PaymentIntent for the same amount received. A completed unpaid checkout stays reserved while the
payment processes. An asynchronous failure event only prompts a fresh read. If Stripe still reports processing,
the reservation remains in force through a later success. Confirmed failure or expiry releases its items. A mismatch fails closed for investigation
and retry. The recovery worker checks outstanding sessions in bounded batches, including payments whose
webhook was missed. It never creates a new session or holds a database transaction during a Stripe call.

The paid state grants the complete collection in one commit. A full refund or lost dispute removes only
the affected order's items, including worn ones, in the same commit as the reversal. A partial refund leaves
the collection alone. A reversal can arrive before the first event naming the PaymentIntent, so the shop keeps
a hash of each reversed intent and serializes both paths by intent. This avoids storing unrelated raw intent
IDs and prevents a late confirmation from restoring an item. Duplicate deliveries converge on the same
order state. Cosmetic grants do not emit the shop's flag payment events.
