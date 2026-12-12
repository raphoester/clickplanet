# Store disclosures · DRAFT for owner review

These notes describe the [cosmetic checkout](../../backend/docs/cosmetics.md) and its buyer-facing text.
The server controls which offers are on sale, their terms and whether payment is real.

## What the collection does

- **Purchase and ownership.** Each item or set costs a single payment. The server
  reserves all pieces together and blocks overlapping purchases. Only a verified payment grants them to
  the signed-in account that started checkout.
  They have no scheduled expiry and survive map resets, season changes and removal of the offer. They give no
  flag time, extra seasonal moves, gameplay advantage, earned rank or official role.
- **Equipping and visibility.** One frame appears on the map tag, profile, chat author and Active Players list.
  The player can choose an emote pack, a capture effect and a badge independently. Changing a selection
  leaves the item in the collection. The [public appearance
  lookup](../../../proto/shop/v1/cosmetics.proto) returns account ids and worn item ids with their slots.
  The full collection and order status are private to the buyer. The [game](cosmetics.md#in-the-game) reads
  public selections to render a player's appearance and let others discover the same design.
- **Returning from checkout.** A payment can still be pending on either return link. Check the buyer's order
  on the server for the outcome. Confirmed failure or expiry releases the reservation. A full refund or a dispute
  lost by the seller removes that order's items, including worn ones. A partial refund leaves the items in place.
  Players can contact ClickPlanet by email or ask Link for payment support.
- **Season deadline.** The server accepts new checkouts from the configured start up to, but excluding, the end.
  A payment already in progress can finish later. The season label alone sets no deadline. Verify the supporter
  offer's end against the season schedule and the date shown to buyers. Its pin and other pieces remain usable
  after the sale ends.

## What players can read

- The [collection checkout](../src/app/cosmetics/collection/Purchase.tsx) asks the buyer to request immediate
  delivery after payment confirmation. It requires a fresh check for live purchases and labels simulated
  payments separately. The cosmetic sections of [sale](../sale.html#cosmetics), [refunds](../refunds.html#cosmetics)
  and [terms](../terms.html#cosmetics) describe single purchases. The regional flag cancellation language
  applies only to flag time. Cosmetic checkout asks for no waiver.
- The [privacy page](../privacy.html#cosmetics) covers cosmetic orders, collection and public appearance. The shop
  stores the buyer, offer and items, price, currency, sale window, source tag, consent time, payment references,
  order status and worn selections. Stripe receives the order, account, product and price references, consent
  time and any source tag. A mail source on an order can include the email id. Shop activity reports omit it.
  Permanent account deletion ends access to the collection. Shop records survive under the old account id.
  The public appearance lookup can still return equipped items for that id.
- The [shop reports](../../backend/docs/shop.md#shop-journeys) can count an accepted tile take with a flag
  plan available even if the player never opens the shop. They also cover visible offers, previews, sign-in,
  checkout and confirmed equips. The tab's 30-minute id, the server's 14 UTC days of reports and the separate
  order records have different lifetimes. Test payments never count as live purchases or revenue.

## Owner review

- Check the live prices, sale windows, translated consent and buyer-facing policy. Review cancellation,
  refunds and support, account deletion, and closure of the game.
- Confirm retention and deletion for cosmetic records and unfinished flag checkouts. Review the public
  disclosures and provider setup again before changing any live settings.
- Review the [flag checkout consent](../src/app/shop/PayTerms.tsx) in every language. The
  [new flag form](../src/app/flags/FlagPaywall.tsx) uses the same approval wording even when the flag has
  already been approved and still awaits payment.
