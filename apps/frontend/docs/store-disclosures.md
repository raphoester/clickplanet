# Store disclosures · DRAFT for owner review

These notes cover [direct cosmetic checkout](../../backend/docs/cosmetics.md) and
[Shekels](../../backend/docs/wallet.md).
The server controls which offers are on sale, their terms and whether payment is real.

## Direct cosmetic purchases

- **Purchase and ownership.** Each item or set costs a single payment. The server
  reserves all pieces together and blocks overlapping purchases. Only a verified payment grants them to
  the signed-in account that started checkout.
  They have no scheduled expiry and survive map resets, season changes and removal of the offer. They give no
  flag time, extra seasonal moves, gameplay advantage, earned rank or official role.
- **Equipping and visibility.** One frame appears on the map tag, profile, chat author and Active Players list.
  The player can choose a capture effect and a badge independently and can send emotes from every owned pack. Changing a selection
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
  about losing the right to cancel applies only to direct flag payments. Cosmetic checkout asks for no waiver.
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

## Shekels

The [sale](../sale.html#shekels), [refunds](../refunds.html#shekels), [terms](../terms.html#shekels) and
[privacy](../privacy.html#shekels) pages are static. They describe what happens **if offered** so the links
work before activation and for past buyers when top-ups pause. Direct orders keep their existing terms.

- A [top-up](../../backend/internal/shop/internal/stripe_gateway/topups.go) uses standard Stripe Checkout,
  with ClickPlanet’s operator as seller. The quote and order history use euros. If Stripe offers a
  [local currency](https://docs.stripe.com/payments/currencies/localize-prices/adaptive-pricing), the payer
  reviews the converted total at Checkout. Confirming an item spends the balance separately.
  A rejected flag or refused delivery returns Shekels. A reversal of the top-up
  reduces the balance and leaves delivered purchases in place, even if the balance becomes negative.
- The [tab](../src/app/wallet/walletReturn.ts) uses separate windows for sign-in or checkout returns
  and unfinished orders. Stripe gets the account and order ids, quantity, euro amount, consent time,
  any product code for a shortfall and any source tag. The server keeps orders and balance changes under
  the old account id after deletion. A private purchase can still result in a publicly worn item.

### Owner decisions for Shekels

- Check the seller and account setup against [Stripe’s service terms](https://stripe.com/en-bg/legal/ssa-service-terms)
  (Managed Payments, section 7(f)) and [stored value rules](https://stripe.com/en-bg/legal/restricted-businesses).
  Managed Payments excludes virtual currency. The game operator exception on the separate restricted
  businesses list does not establish approval for this account. Keep [Link support](https://docs.stripe.com/payments/managed-payments/how-it-works)
  with direct purchases. Confirm how the operator handles receipts, tax and refunds. An
  [inclusive price](https://docs.stripe.com/tax/products-prices-tax-codes-tax-behavior) fixes the total
  charged to the buyer. It does not establish the tax classification or registrations.
- Review the actual offers against the [CPC Network’s guidance on in-game currency](https://commission.europa.eu/document/download/8af13e88-6540-436c-b137-9853e7fe866a_en?filename=Key+principles+on+in-game+virtual+currencies.pdf)
  (principles 1, 3–6). Check the undiscounted euro price alongside each item and whether minimum top-ups
  or rounding force a buyer to pay for surplus Shekels.
- Decide how to process withdrawal requests for unused and partly spent balances, including after account
  deletion or game closure. Review retention and access to receipts. Check where the
  [online withdrawal function and confirmation](https://eur-lex.europa.eu/eli/dir/2023/2673/oj/eng)
  (Article 1, point 3) apply. The email link gives players a contact, and the delivery checkbox requests
  prompt delivery. Neither establishes that the withdrawal process is complete.

## Owner review

- Check the live prices, sale windows, translated consent and buyer-facing policy. Review cancellation,
  refunds and support, account deletion, and closure of the game.
- Confirm retention and deletion for cosmetic records and unfinished flag checkouts. Review the public
  disclosures and provider setup again before changing any live settings.
- Review the [flag checkout consent](../src/app/shop/PayTerms.tsx) in every language. The
  [new flag form](../src/app/flags/FlagPaywall.tsx) uses the same approval wording even when the flag has
  already been approved and still awaits payment.
