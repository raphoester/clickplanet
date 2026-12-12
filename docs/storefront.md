# ClickPlanet storefront

## What we are selling

Let a player put a place they love on the globe, recognize their friends and collect a record of playing together.
First cover recurring costs from **settled receipts**, then measure the surplus. No euro purchase changes reach,
clicks, charges, XP, ranks or eligibility. Coins stay earned. No manufactured deadlines or default consent.

- **Confirmed**. Keep the current flag lifecycle, coin credits, approval, appeals, renewals and reversals. Present the
  real map and a capital first. The configured week is €4 once, month €10 recurring and year €60 recurring. Always
  display the server's actual prices, first payment, renewal and duration, including genuine promotions. With no
  prior choice, open on the one-time week if available. Reserve percentage badges for real promotions.
- **Confirmed**. Keep and promote carrying territory. One optional move of currently held tiles with shields per
  player per season to any playable flag, equally available for free. Normal allegiance timer applies. No move in
  battle or in the last hour before scoring. A purchase never refreshes it. Show availability before purchase.
  Preserve past plays and existing flag rights. No new take, XP or mission credit.
- **Confirmed**. Use the World stage globe and oversized flag as the storefront, with the Collector’s case enamel
  craftsmanship for each item. Use ClickPlanet's type, outlines and interaction colors. Show the real scale of a
  worn item as well as a close-up. No purchase should be needed to see either.
- **Journey**. Guests browse and preview with their own identity. Sign in at intent. Restore the item after login
  or Stripe, never resubmit a payment automatically. Confirm money from the server and distinguish review from access.
  Let the buyer equip immediately and return to the same spot. Clicking a worn item offers a personal try-on.
- **Local catalog**. Try Sunwing, Polar ice and Tidal plates, the Poland set with its own plate, frame and four
  reactions, the Rivals reactions, the Orbit frame and a numbered supporter edition. The season closes the sale
  of that edition. Its pin and frame stay with the owner. Earned titles and official roles keep their meaning.
  The working one-time prices are €2.99 for plates or frames, €4.99 for the set, €1.99 for reactions and €5.99
  for the supporter edition. These are development hypotheses. The owner deferred pricing until after hands-on review.

## Delivery board

Work on `feat/planet-storefront` based on `60884afcb`. Keep unrelated local files and other worktrees intact.
Owners work in separate checkouts or on explicitly disjoint files. The lead integrates, coordinates localization
and commissions a separate review before each release.

| Slice | Owner and state | Acceptance gate and dependency |
|---|---|---|
| Baseline and direction | Lead, experience, insights. Direction approved | Both prototypes checked at 370 and 728 pixels. No current production totals available. |
| Verified flag returns | Commerce and experience, local changes committed | Buyer-only confirmation, reservations, stale-page guards and opt-in checkout recovery. Delayed and reversed payments tested. Sandbox sessions opened, replayed and expired on all three plans. |
| Commercial reporting | Commerce and insights, reviewed | Operator demo, revisions, incomplete settlement and UTC rollover tested. Live-only receipts exclude test and unclassified amounts. Earlier real receipts can be missing. |
| Free seasonal move | Territory owner, independently reviewed | Tested competing moves, rollback, restart, stalled commits, in-flight clicks, stale windows, edited schedules and cutoff boundaries. Single writer required. |
| Store and flag preview | Insights and experience | Verified guest return, mixed holdings, ocean and land, German, Arabic, portrait and landscape. Cash and credit share one check, including expiry and older orders. |
| Permanent collection | Shop and client integrated | Seven demo offers. Covered overlapping reservations, missing receipt mode, stale notices, changed terms and early reversals. Verified simulated return, equipment and removal. Live keys rejected. |
| Wear and discover | Experience, chat and profile owners | Verified player-card try-on, full worn profile, moderated chat fallback, active-tag glint and 50-tag desktop hit bounds. No physical phone performance measurement. |
| Release review | Lead and independent engineering and design reviewers | Local candidate verified. Delayed identity, two outstanding orders, guest recovery and account changes covered. Live cosmetic activation remains blocked. |

### Verification of the local candidate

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
try a plate at map size, then inspect the Poland frame and reactions. Use the [simulation controls](../apps/frontend/docs/cosmetics.md#playing-locally)
to verify pending, confirmation and reversal. Equip individual pieces and check You, the dock and chat.
Run `npm run demo` in [backoffice](../apps/backoffice/docs/running-locally.md) to review Ops → Commerce. Both
previews use simulated data and are independent of each other.

## Decisions and release

The [territory policy](../apps/backend/docs/move-offer.md) replaces the old blocking offer and special allegiance
path. Keeping its allowance with the tile write means no second service reconciles a spend. Gamemaster owns the
calendar. A purchase can only prompt. Shop owns the choice between cash and credit. Flags owns redemption and flag
time. The [generated map](../apps/backend/docs/context-map-arrows.md) preserves the existing module pairs. Only
Gamemaster → Planet and Shop → Flags gain calls. Cosmetics remain entirely in Shop.

1. **Local candidate.** Test the [store](../apps/frontend/docs/storefront.md) and [collection](../apps/frontend/docs/cosmetics.md)
   using simulated orders. Check the [operator report](../apps/backoffice/docs/commerce.md) against known fixtures.
   The [art guide](../apps/frontend/docs/cosmetic-art.md) and [catalog](../apps/backend/docs/cosmetics.md)
   define the item names and sale configuration. Test two unfinished orders on the same account. Return from
   the first, cancel the second, reload before the profile arrives and confirm the first cannot be paid twice.
2. **First deployment, approved for flags and the free move.** Keep paid cosmetics off. Verify current webhook subscriptions, privacy,
   consent, payment recovery and checkout expiry in an isolated provider test environment first. Pause new writes
   and [drain outstanding flag grants](../apps/backend/docs/shop.md#resuming-a-flag-checkout), including failed
   deliveries. Older receipts have no grant acknowledgement. Do not mark them delivered until reconciled.
   Flush and stop the single writer, preserve a database backup and deploy matching routes, backend and client
   in one release window. Start the new writer only after the migrations.
   Refresh operator and player tabs. Old binaries cannot safely process the new moves or credit command.
   Follow the [move rollout](../apps/backend/docs/move-offer.md#rollout) if recovery is needed.
   Monitor exclusive lock time and process restarts. An unresolved move commit or a two-second stall stops the
   writer before a flush can overwrite durable territory. Other recent unflushed play can be lost.
3. **Cosmetic sales, blocked.** Require verified provider delivery including delayed and reversed orders,
   [owner review of disclosures](../apps/frontend/docs/store-disclosures.md), agreed prices and season window,
   then an explicit activation change. Never rely on a return URL or test event to demonstrate a real payment.

Release 1 includes the updated storefront, existing regional flag plans, free seasonal moves, player journey
measurement and operator reports. Coordinate the [deployment hold](../deploy/vps/README.md) with both web builds,
then verify the running revision, plan amounts, empty cosmetic catalog and grant queues before reopening play.
New paid services, price changes and live cosmetic sales require separate approval. Monthly costs, settlement and
conversion are unknown until the operator supplies real inputs and an observation period closes.
