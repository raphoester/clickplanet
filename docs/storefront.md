# ClickPlanet storefront

## What we are selling

Let a player put a place they love on the globe, recognize their friends and collect a record of playing together.
First cover recurring costs from **settled receipts**, then measure the surplus. No euro purchase changes reach,
clicks, charges, XP, ranks or eligibility. Coins stay earned. No manufactured deadlines or default consent.

- **Confirmed**. Keep the current flag lifecycle, coin credits, approval, appeals, renewals and reversals. Present the
  real map and a capital first. [Shekel purchases](#shekels) never renew. Keep existing subscriptions. Always
  display the server's actual prices, first payment, renewal and duration, including genuine promotions. With no
  prior choice, open on the one-time week if available. Reserve percentage badges for real promotions.
- **Confirmed**. Keep and promote carrying territory. One optional move of currently held tiles with shields per
  player per season to any playable flag, equally available for free. Normal allegiance timer applies. No move in
  battle or in the last hour before scoring. A purchase never refreshes it. Show availability before purchase.
  Show the tile count and the free seasonal allowance at a glance. Explain the daily pause on request.
  A daily cutoff must never look like the end of the offer. Preserve past plays and existing flag rights.
  No new take, XP or mission credit.
- **Confirmed**. Use the World stage globe and oversized flag as the storefront, with the Collector’s case enamel
  craftsmanship for each item. Use ClickPlanet's type, outlines and interaction colors. Show the real scale of a
  worn item as well as a close-up. The map preview uses the same ornaments and text clearance as a tag on
  the globe. When space runs out, protect other players' names and the original tap areas. Keep the product
  choices and purchase action still when comparing pieces. No purchase should be needed to preview them.
- **Journey**. Guests browse and preview with their own identity. Sign in at intent. Restore the item after login
  or Stripe, never resubmit a payment automatically. Confirm money from the server and distinguish review from access.
  Let the buyer equip immediately and return to the same spot. Clicking a worn item offers a personal try-on.
- **Approved catalog**. A single purchase grants a permanent item or set on the buyer's account. Sunwing,
  Polar ice, Tidal and Orbit are standalone frames. One frame decorates the map tag, profile, chat name
  and Active Players entry. Equipping or removing it changes all four together. The Poland, Palau and Void sets
  each contain a frame, four emotes and a capture effect. Rivals contains four emotes. Existing Poland
  orders receive the effect at no extra charge and keep their original receipts. A full refund of a direct
  purchase revokes its pieces. A [top-up reversal](../apps/backend/docs/wallet.md#posting-and-reversing-funds)
  adjusts the balance and leaves delivered items in place.
  The numbered supporter edition remains a local demo. Its pin and frame would remain after a season ends.
  No season, sales window or price has been approved for that edition.

## Shekels

[Production](../deploy/vps/README.md#the-shop) enables live top-ups. A buyer accepts a quote in euros,
then confirms each item in Shekels. There is no automatic spend, recurring top-up, conversion to Coins,
cash withdrawal, transfer or expiry. The two balances have separate icons and histories. The five funding
offers use the smallest pack's unit price as the basis for quantity savings.

Stripe Checkout presents the available ways to pay. When local payments are enabled, a buyer can
choose an eligible bank or wallet method there. The hosted page displays any conversion before
payment. The shop keeps the original EUR quote and credits exactly the agreed quantity. A redirect
from a bank cannot establish payment.

**Card-free methods are sold by Xsolla, not by us** (off until the owner signs Xsolla's agreement). Players without a
card, often teenagers, pay with a paysafecard voucher, phone credit or, in Turkey, an E-PIN, at the same euro price and
quantity. Xsolla is the merchant of record: it sells, taxes, refunds and pays out, so its fees are the price of not
holding those methods ourselves: a card-free sale pays out much less than a card sale. The figures stay out of this
public repository ([wallet](../apps/backend/docs/wallet.md)). The decisions:

- **Cards stay on Stripe**, which keeps more of the price. A method appears only where the operator lists it for the
  buyer's country; a country with none sees the wallet unchanged. paysafecard goes to every country Xsolla lists for it
  but Turkey; phone credit to Germany only, at 50 and 125 Shekels; Turkey gets E-PIN Gpay.
- **The €60 pack stays card-only**: the big spend keeps the method that can be refunded and disputed by the payer.
- **The review screen names Xsolla as the seller.** The terms pages (`/sale`, `/refunds`, `/privacy`) say so only
  when the methods are switched on: their paragraphs wait in their own pull request, merged with the switch. The
  guardian rule of the terms stays as it is.
- **No method is ever shown as a button that cannot work**, no surcharge, no urgency.

The engineering and the runbook are in the backend's [wallet doc](../apps/backend/docs/wallet.md#card-free-top-ups-through-xsolla).

| Shekels | One payment | Saving per Shekel |
|---:|---:|---:|
| 50 | €2.00 | 0% |
| 125 | €4.00 | 20% |
| 350 | €9.80 | 30% |
| 1,000 | €24.00 | 40% |
| 3,000 | €60.00 | 50% |

| Purchase | Shekels |
|---|---:|
| One streak freeze | 5 |
| Restore a broken streak | 15 |
| Rivals emotes | 50 |
| Any standalone frame | 75 |
| Poland, Palau or Void set | 125 |
| Flag week | 125 |
| Flag month | 350 |
| Flag year | 3,000 |

Each flag duration matches a pack so buyers can start from zero without having to buy extra units.
The €60 pack costs two cents per Shekel. The comparison uses the four-cent rate of the 50 pack.
Show the pack price, the unit price and the basis of comparison. Only show a pack deadline for a
[real sale on the packs](../apps/backend/docs/wallet.md#a-sale-on-the-packs). One percentage applies to every
pack's euro price until the displayed end. No fake countdown, no sale that restarts, no item
price cut. A sale never sells a charge at a loss after VAT and Stripe's fee, and the struck price is the list price
only when no sale ran in the 30 days before.
If a buyer is short, offer a single top-up for the
gap, rounded up to the next five units with a minimum of 15. Interpolate between adjacent packs and round
the total up once to a whole cent. Show the actual euro charge and resulting balance before payment.
Show the item cost and balance after spending before committing a purchase. Funding can complete without
the buyer ever confirming that item.

The [streak repair](../apps/backend/docs/wallet.md#streak-repair) prompt appears once per loss. It shows the
streak length and the price without a countdown. Closing the prompt leaves the repair available in Bonuses
and the Shekel wallet until the server deadline. A top-up started on the day of the loss can extend that deadline.
Show the updated local deadline and the option to confirm the repair on the verified payment receipt.

Shop owns the balance and permanent grants. Flags still owns time and approval. A rejected flag returns
the Shekels once. If an approval is withdrawn after opening, Shop returns the initial purchase and added
time once each. Wallet spends get their original Shekels back. Eligible direct payments get the matching
duration's catalog price in Shekels. Flags replaces spent flag credits. Only support can decide to refund
real money for a withdrawn approval. A removal also stops renewals and closes outstanding checkout pages.
Progression decides whether it can accept a freeze or restore a streak. Refusal restores the debit.
Bonuses remain available for earned Coins only. No new subscription or direct item checkout can start in
wallet mode. Existing flag rights, credits, receipts, pending grants and cancellation remain valid.

Use the [local test store](../apps/frontend/docs/storefront.md#testing-shekels) or an isolated database
with test keys. For live changes, follow the [wallet runbook](../apps/backend/docs/wallet.md#operating-the-wallet).

- **Seller.** Standard Checkout makes the game operator responsible for the sale. The
  [Managed Payments terms, section 7(f)](https://stripe.com/en-bg/legal/ssa-service-terms) exclude virtual
  currency. Disable Managed Payments on the individual top-up session only. The
  [Stripe restrictions](https://stripe.com/en-bg/legal/restricted-businesses) exempt game operators
  from the in-game currency resale restriction. Check any separate limits on stored credits. Seek
  [written approval](https://stripe.com/en-bg/legal/ssa) if Stripe classifies the use as restricted.
- **VAT.** Confirm the operator's registrations and the tax treatment of the top-up. In
  [case C-472/24](https://eur-lex.europa.eu/legal-content/EN/TXT/?uri=CELEX%3A62024CJ0472), the EU Court
  rejected automatic treatment of the game currency in that case as exempt money or a voucher.
  Add applicable [registrations](https://docs.stripe.com/tax/supported-countries/european-union)
  and verify the [product tax code](https://docs.stripe.com/tax/tax-codes) before enabling real funding.
  Each price is tax-inclusive, so tax does not increase the approved total.
- **Player terms.** Confirm the refund process for unused balances, seller disclosures, prices
  and regional price presentation. Review the
  [CPC guidance on virtual currencies](https://commission.europa.eu/document/download/8af13e88-6540-436c-b137-9853e7fe866a_en?filename=Key+principles+on+in-game+virtual+currencies.pdf)
  on showing the undiscounted real-money price alongside an item. Item screens show costs in Shekels.

Report test funding separately from live receipts. A debit for an item never creates another cash sale.

## Season winners

Each winning country gets one permanent set. Palau won Season 0 and Poland won Season 1. For a new season,
use the ended season's book from `GetTurn` and check every rank 1 country in `GetScores`, as the Hall of Fame
does. Include ties and keep season zero. Reuse an existing country's set for a repeat win.

For each new winner, register its designs in [cosmeticSets](../apps/frontend/src/app/cosmetics/cosmeticSets.ts).
Give the set one frame, a pack of four reactions and a capture effect. Each can be equipped independently.
Use the same art in previews and in play. The effect changes local capture feedback only. It must leave the
shield response, score, click budget and target unchanged. Respect the player's motion and effects settings.
Check the translations, fake catalog, reporting filters and [server catalog](../apps/backend/docs/cosmetics.md).
Test all three grants, retries and refunds before activating an approved price. A season result never creates
a live product automatically.

## Delivery board

The lead coordinates releases, localization and independent review. Shop owns the catalog and receipts.
Experience owns the collection and purchase terms. Insights owns the reports. Territory owns the free move.

| Slice | Owner and state | Acceptance gate and dependency |
|---|---|---|
| Baseline and direction | Lead, experience, insights. Direction approved | Both prototypes checked at 370 and 728 pixels. No current production totals available. |
| Verified flag returns | Commerce and experience, deployed | Buyer-only confirmation, reservations, stale-page guards and opt-in checkout recovery. Delayed and reversed payments tested. Sandbox sessions opened, replayed and expired on all three plans. |
| Commercial reporting | Commerce and insights, reviewed | Operator demo, revisions, incomplete settlement and UTC rollover tested. Live-only receipts exclude test and unclassified amounts. Earlier real receipts can be missing. |
| Free seasonal move | Territory owner, independently reviewed | Tested competing moves, rollback, restart, stalled commits, in-flight clicks, stale windows, edited schedules and cutoff boundaries. Single writer required. |
| Store and flag preview | Insights and experience | Verified guest return, mixed holdings, ocean and land, German, Arabic, portrait and landscape. Cash and credit share one check, including expiry and older orders. |
| Permanent collection | Shop and client integrated | Seven approved offers and one demo-only edition. Covered overlapping reservations, missing receipt mode, stale notices, changed terms and early reversals. Verified simulated return, equipment and removal. Require a matching Stripe mode throughout checkout. |
| Wear and discover | Experience, chat and profile owners | Verified player-card try-on, full worn profile, moderated chat fallback, active-tag glint and 50-tag desktop hit bounds. No physical phone performance measurement. |
| Release review | Lead and independent engineering and design reviewers | Local candidate verified. Delayed identity, two outstanding orders, guest recovery and account changes covered. An older client cannot start live checkout. |

### Verification of the first release

The full game suite passed 5,003 tests, the operator suite passed 723 and the API suite passed 1,384 packages.
Builds and lint passed. The generated API bindings and context map match the sources. The migration ordering,
dead-code and cycle checks passed. The shared UI changes also passed Country Clicker’s frontend and backend
checks. All 18 translations are current with English. The integrated checks were run separately after local
commit hooks timed out under concurrent load. These checks used local databases and simulated provider responses. A separate Stripe sandbox check verified
creation, idempotent retry, lookup and expiry on each flag plan. It made no charges and did not verify fulfillment.

The design review covered desktop, portrait down to 320 × 568, landscape, Arabic and reduced-motion styles.
The map check compared plain and decorated tags at the same positions and camera motion. All 50 hit boxes and
fade states matched. The test did not simulate a slow phone CPU. Treat the results as desktop evidence only.

## How we will judge it

Count eligible active accounts separately from visits and impressions. Follow detail, preview, intent, sign-in,
checkout creation, failure or expiry, payment, refund and equip. Distinguish repeat buyers and renewals.
Report device, product, entry, tenure, campaign, experiment and known acquisition where supported. Never infer
abandonment from a closed tab or source from a missing tag. Measure unique payers among eligible players and
revenue per active player on the same population and interval.

Start with absolute counts and comparable weekdays. The first proposed experiment compares leading with the
editable hometown sign against the same page with the name field in the flag form. Keep artwork, terms and price
fixed. Assign once per account. Compare distinct flag visitors who start checkout, then verified payers among
active accounts. Watch guest sign-in returns and return-to-play. Review two full weeks of raw counts before
rotating a variant. A low count is inconclusive. The event schema accepts arms, but no experiment is running.

Compute monthly coverage only with complete cost and settlement inputs in one currency. A positive gap is uncovered
cost. To translate it into sales needed, divide by observed receipts per comparable sale and round up. Never use
the list price for that denominator. No verified current sales, costs or conversion baseline yet.

## Local walkthrough

Run `VITE_FAKE_BACKEND=1 npm run dev` in [the game](../apps/frontend/docs/commands.md) and open `/play`.
Start with a guest. Enter a town, compare durations, open the form and return from sign-in. From the collection,
try a frame at map size and on the profile. Use the [simulation controls](../apps/frontend/docs/cosmetics.md#playing-locally)
to verify pending, confirmation and reversal. Equip all three pieces of a country set. Remove the frame and check
that it disappears from the map tag, profile, chat and Active Players. Check that the emotes still work in chat
and that a successful capture still plays the effect.
Run `npm run demo` in [backoffice](../apps/backoffice/docs/running-locally.md) to review Ops → Commerce. Both
previews use simulated data and are independent of each other.

## Decisions and release

The [territory policy](../apps/backend/docs/move-offer.md) replaces the old blocking offer and special allegiance
path. Keeping its allowance in Planet, beside the tiles, means no second service reconciles a spend. Gamemaster owns the
calendar. A purchase can only prompt. Shop coordinates cash, credit and Shekel purchases. Flags owns redemption and flag
time. On the [generated map](../apps/backend/docs/context-map-arrows.md), Shop calls Progression to grant
freezes, check losses and restore streaks. Cosmetics and the Shekel ledger remain entirely in Shop.

1. **Local candidate.** Test the [store](../apps/frontend/docs/storefront.md) and [collection](../apps/frontend/docs/cosmetics.md)
   using simulated orders. Check the [operator report](../apps/backoffice/docs/commerce.md) against known fixtures.
   The [art guide](../apps/frontend/docs/cosmetic-art.md) and [catalog](../apps/backend/docs/cosmetics.md)
   define the item names and sale configuration. Test two unfinished orders on the same account. Return from
   the first, cancel the second, reload before the profile arrives and confirm the first cannot be paid twice.
2. **First deployment, completed with cosmetics off.** Verify current webhook subscriptions, privacy,
   consent, payment recovery and checkout expiry in an isolated provider test environment first. Pause new writes
   and [drain outstanding flag grants](../apps/backend/docs/shop.md#resuming-a-flag-checkout), including failed
   deliveries. Older receipts have no grant acknowledgement. Do not mark them delivered until reconciled.
   Flush and stop the single writer, preserve a database backup and deploy matching routes, backend and client
   in one release window. Start the new writer only after the migrations.
   Refresh operator and player tabs. Old binaries cannot safely process the new moves or credit command.
   Follow the [move rollout](../apps/backend/docs/move-offer.md#rollout) if recovery is needed.
3. **Direct cosmetic checkout, approved for seven offers.** Stripe sandbox checks for the first catalog covered a
   hosted card payment, delivery, public equipment, partial and full refunds, expired sessions, card decline
   and duplicate events.
   Tests with simulated provider responses also cover delayed payments and mismatched environments. No live
   purchase was used for these tests. The [checkout disclosures](../apps/frontend/docs/store-disclosures.md)
   cover single payments and immediate delivery. Verify the game and sign-in return use the same release,
   the seven prices match Stripe, the flag plans are unchanged and the server reports live mode.
   Keep the checkout mode migration. To pause cosmetic sales, turn off only `shop.cosmetics.enabled`.
   Confirmations, recovery, refunds and equipping remain available. Never infer payment from a redirect.
4. **Shared frames and effects.** Check delivery of all three items in a new country set.
   Verify that an earlier order retains its original price and that players who wore two designs keep both
   in their collection with the profile frame equipped.

The next commercial review needs completed periods with confirmed operating costs and settlement figures.
Check the first actual receipts against delivery and the monthly report. New paid services, price changes
and the supporter edition require separate approval.
