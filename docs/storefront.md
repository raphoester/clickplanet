# ClickPlanet storefront

## What we are selling

Let a player put a place they love on the globe, recognize their friends and collect a record of playing together.
First cover recurring costs from **settled receipts**, then measure the surplus. No euro purchase changes reach,
clicks, charges, XP, ranks or eligibility. Coins stay earned. No manufactured deadlines or default consent.

- **Confirmed**. Keep the current flag lifecycle, coin credits, approval, appeals, renewals and reversals. Present the
  real map and a capital first. The configured week is €4 once, month €10 recurring and year €60 recurring. Always
  display the server's actual prices, first payment, renewal and duration, including genuine promotions.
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
- **Proposed permanent collection**. Animated nameplates €2.99, themed country sets €4.99, emote packs €1.99,
  frames €2.99, season supporter set €5.99. Only the supporter sale window ends with the season. Its dated badge and
  cosmetic stay. Keep earned titles, official roles and season ranks visually distinct. Prices await approval.

## Delivery board

Work on `feat/planet-storefront` based on `60884afcb`. Keep unrelated local files and other worktrees intact.
Owners work in separate checkouts or on explicitly disjoint files. The lead integrates, coordinates localization
and commissions a separate review before each release.

| Slice | Owner and state | Acceptance gate and dependency |
|---|---|---|
| Baseline and direction | Lead, experience, insights. Direction approved | Both prototypes checked at 370 and 728 pixels. No current production totals available. |
| Verified flag returns | Commerce and experience, local changes committed | Buyer-only confirmation, reservations, stale-page guards and opt-in checkout recovery. Delayed and reversed payments tested. Still needs provider testing. |
| Commercial reporting | Commerce integrated the ledger. Insights connecting events | Operator-only monthly report, costs and net settlement. Mount and exercise the unique-account funnel. Missing inputs remain unknown. |
| Free seasonal move | Territory owner, in progress | Server enforces timing and one move across purchases and tabs. A player can keep playing when ineligible. Surface the same facts in the shop. |
| Store and flag preview | Insights and experience, local QA passed | Name restored after simulated OAuth. Revised portrait 320 and landscape 568 display price and action. German and Arabic checked. Coin-spend lock survives a remount. |
| Permanent collection | Shop and artwork integrated. Client and collection wiring in progress | Server prices, bundle reservations, reversal and retry tests. Live keys rejected. Recheck conflicting notices, changed terms and recovery independently. |
| Wear and discover | Experience integrating the collection. Separate chat and profile owners | First nameplate on own identity and other players' real tags. Preserve hit areas, crowd speed, fade and idle. Verify moderated chat and seasonal recognition. |
| Release review | Independent engineering and design reviewers, pending | Local database and app suites, localization including RTL, desktop, portrait and landscape, reduced motion and failure cases. Review payment terms and rollout. |

## How we will judge it

Count eligible active accounts separately from visits and impressions. Follow detail, preview, intent, sign-in,
checkout creation, failure or expiry, payment, refund and equip. Distinguish repeat buyers and renewals.
Report device, product, entry, tenure, campaign, experiment and known acquisition where supported. Never infer
abandonment from a closed tab or source from a missing tag. Measure unique payers among eligible players and
revenue per active player on the same population and interval.

Start with absolute counts and comparable weekdays. Check whether a preview leads to more completed flag creations
without hurting play. Do not promise significance on sparse purchases. Compute monthly coverage only with complete
cost and settlement inputs in one currency. No verified current sales, costs or conversion baseline yet.

## Decisions and release

Replace the old blocking offer and special allegiance path inside Planet. Stick to a single availability rule
beside the actual transfer so a separate service never needs to reconcile a second allowance. Gamemaster supplies
expiring phase boundaries in the existing direction. The client can read availability. A purchase can only prompt.
Require a generated context-map comparison and dependency tests. Check concurrent pledges, schedule edits, stale
resets, partial transfer recovery and no new tiles on retry. Scoring reads the map as before.

Use provisional pricing for development. Defer pricing decisions until tangible products are ready. Cost and
settlement inputs remain unknown. No production changes, publication, paid services or live activation authorized.
Keep test orders isolated from live reporting. Review webhook expiry delivery, provider compatibility and payment
terms before activation. Local development only. No configured test events or sample revenue represent sales.
Run full checks centrally after integration. The initial local lint hook exceeded ten minutes under concurrent load.
