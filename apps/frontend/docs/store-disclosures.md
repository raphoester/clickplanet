# Store disclosures · DRAFT for owner review

These are implementation notes for the owner. Cosmetic sales are off. The
[cosmetic checkout](../../backend/docs/cosmetics.md) requires a test key and rejects live checkout sessions.
Live sales would require a code change, provider testing and owner review of the offers, prices and buyer-facing text.

## What the test collection does

- **Purchase and ownership.** A signed-in buyer pays once for the listed item or set. The server reserves all
  pieces together and blocks overlapping purchases. Only a verified payment grants them to that account.
  They have no scheduled expiry and survive map resets, season changes and removal of the offer. They give no
  flag time, gameplay advantage, earned rank or official role.
- **Equipping and visibility.** The player can wear or remove one nameplate, frame, emote pack and badge
  independently. Changing a selection leaves the item in the collection. The [public appearance
  lookup](../../../proto/shop/v1/cosmetics.proto) returns account ids and worn item ids with their slots.
  The full collection and order status are private to the buyer. Check which selections other players actually
  see on the map, in profiles and in chat before describing those screens.
- **Returning from checkout.** A payment can still be pending on either return link. Check the buyer's order
  on the server for the outcome. Confirmed failure or expiry releases the reservation. A full refund or a dispute
  lost by the seller removes that order's items, including worn ones. A partial refund leaves the items in place.
  The owner still needs to decide when to offer a refund and how players can request one.
- **Season deadline.** The server accepts new checkouts from the configured start up to, but excluding, the end.
  A payment already in progress can finish later. The season label alone sets no deadline. Verify the supporter
  offer's end against the season schedule and the date shown to buyers. Its pin and other pieces remain usable
  after the sale ends.

## Before publication

- The [collection checkout](../src/app/cosmetics/collection/Purchase.tsx) asks for immediate delivery and links
  to the [sale](../sale.html) and [refunds](../refunds.html) pages, which cover flag time only. Review the
  consent, cancellation, refund and support wording together with the [terms](../terms.html), including what
  happens on account deletion or closure of the game. No cosmetic refund policy is set here.
- Review the [privacy page](../privacy.html) for cosmetic orders, collection and public appearance. The shop
  stores the buyer, offer and items, price, currency, sale window, source tag, consent time, payment references,
  order status and worn selections. Stripe receives the order, account, product and price references, consent
  time and any source tag. Confirm retention and deletion for these records and for unfinished flag checkouts.
- Check the integrated shop reports against the privacy text. The game can report eligibility without a shop
  visit. Verify which other steps actually send reports. The tab's 30-minute id, the server's 14 UTC days of
  reports and the separate order records have different lifetimes.
- Review the [flag checkout consent](../src/app/shop/PayTerms.tsx) in every language. The
  [new flag form](../src/app/flags/FlagPaywall.tsx) uses the same approval wording even when the flag has
  already been approved and still awaits payment.
