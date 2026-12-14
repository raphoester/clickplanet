# Commerce

**Ops → Commerce** opens the last finished UTC month. A link such as `#/commerce/2026-11` keeps the selected month.
Only the backoffice operator session can open the report or save figures. The shop supplies [the charge counts and
their limits](../../backend/docs/shop.md#monthly-commerce). Revenue is always separate by currency.

**Only verified live payments count toward gross, payers and repeat purchases.** Both reports show how many
direct test payments and unclassified receipts they excluded. Older charges lack Stripe mode evidence and can
include real purchases. A zero live count does not establish that nobody paid. Older purchases can also be missing
from the history used to identify repeats and renewals. Keep tests in a separate database. A server unable to
separate receipts cannot supply live figures.

**A payer counts once across direct sales, live Shekel funding and currencies.** A repeat buyer in the monthly
report made a strictly earlier live payment, possibly before the selected month. In the recent funnel, a repeat
payer made at least two matching live payments within the selected window. Tied payment times meet only the
second definition. Open **How counts work** for the treatment of renewals and reversals.

## Recent funnel

**Show recent funnel** opens a separate view of today or the last 7 or 14 UTC days. The selected complete month
stays open underneath. Apply filters to read another segment. Refresh keeps the applied filters. The first observed
report helps identify partial coverage. Demo mode simulates only the unfiltered 7-day window. Its sample
includes unclassified payments to show why the two active-account ratios can be unavailable. An experiment filter without
observations cannot establish whether the arm was assigned or what its conversion rate was.

Each browser step counts its own distinct accounts and received reports. Sign-in returns can cross accounts in a
short-lived journey. The direct checkout section shows current outcomes for flag and cosmetic pages opened in the window.
Page openings and eligible accounts can include testers. A test or unclassified payment appears under
unknown checkout outcome. Only live receipts count as paid, reversed or refused. Conversion and gross per
active account are unavailable when a payment has unknown mode. Charges count by payment time, including
renewals and live top-ups. Both ratios use payments from the same eligible accounts. A charge cannot be
attributed to an individual browser visit. Unsupported sales breakdowns are unavailable. See
[Shop journeys](../../backend/docs/shop.md#shop-journeys) for eligibility, retention and the active-account ratios.

## Shekel funding and spending

The monthly report and recent funnel keep wallet history available when checkout is paused. The **Live wallet**
panel breaks out payments already included in EUR gross, one-offs and payer counts. A hosted top-up counts by
agreement date in the wallet panel alone. Only a verified payment counts toward gross, on its payment date.
Even when a shortfall names an item, funding leaves the buyer free to spend the balance elsewhere.

**Reversals posted** and **Shekels revoked** show the net live wallet adjustments recorded in the UTC period.
Refunds and lost disputes add to these totals. If a €1 refund fails the next month, the first month still shows
€1 and the next shows −€1 returned to the shop. A negative Shekel count means the wallet restored units to
buyers. A replacement refund counts when posted, even for the same amount. Rounding applies per top-up, so
euro adjustments can cancel out while Shekels still change. Either adjustment keeps the panel visible.

**A card-free top-up is Xsolla's sale, not ours.** Xsolla is the merchant of record, so its top-ups stay out of EUR
gross, charges and payers in the monthly report; the funnels still count them as purchases. Once one is paid, the
wallet panel splits paid top-ups by method, with Xsolla's payout and fees as its notices stated them, each in its own
currency and never converted. The payout is what reaches the shop. **Reversals posted** still include Xsolla's
refunds, at the euro price. The browser report adds checkouts by method.

The original charge stays in gross once. Direct reversal counts and values cover only full refunds and lost
disputes on direct sales and follow the original charge month. Direct partial refunds are unknown.

The **Test wallet** panel keeps sandbox reversals with the original payment. Sandbox wallet transactions never
enter direct checkout counts, verified live or excluded receipts, payer counts, conversion or break-even.

Choose **Shekel top-ups** to see funding activity or a game product to see its purchases. Purchases count by
agreement date and current state. Only delivered purchases contribute buyers and Shekels spent. A refund returns
Shekels to the wallet. Neither spending nor returning Shekels creates another cash transaction. Source filters
apply to funding and its reversals only. A mail tag on a top-up cannot identify which purchase it funded.
Device, entry point and other browser-only filters hide wallet records. Browser actions never prove payment
or delivery.

## Recording a month

Choose **Edit costs and net** or add a three-letter currency even if it had no charges. Enter the recurring operating
costs for that month. When the month has no entry, the latest saved costs in that currency appear in the editor for
review. Check **All costs included** only after reviewing every line. Editing a line clears that check. To confirm
no costs, enter a named zero cost. Use short expense labels, since the normal admin log includes the request.

Enter the actual net settlement for this shop from Stripe's live statement for that calendar month after deductions, in the
settlement currency. Settlement timing can differ from charge timing. A negative amount or zero is valid. An empty
field means unknown and clears a previous entry on confirmation. The page never derives settlement from gross or
reversals. Enter the statement value once, including any wallet refunds already deducted. Confirming replaces
that month's figures for that currency only. After a conflict, reload to review the newer entry. Previously
entered statements stay unchanged. Review their source before relying on them.

Choosing a different month pauses editing and cancels any open confirmation. Restore the original month to
continue editing or select **Show month** to open the new report. A save already submitted stays with its
original month and currency.

## Break-even

Only a saved, confirmed cost list and a known settlement in the same month and currency allow a comparison.
Coverage is net divided by costs, shown as a percentage truncated to one decimal place. Zero costs have no ratio.
A shortfall is costs less net. A positive remainder is shown as a surplus. All amounts use integer minor units with
the currency's decimal precision. A cost or settlement entered in another currency stays separate.

**Xsolla's payouts are receipts too.** The owner's rule is break-even on actual receipts, and Xsolla, not Stripe, sells
the card-free top-ups. So each currency shows **Xsolla payouts**: the payouts Xsolla recorded for live top-ups paid
that month, summed in their payout currency and rounded to its minor units. Net for break-even is the Stripe
settlement entered plus these payouts; gross never counts. A currency with payouts and no Stripe charges gets its own
section, and still needs a Stripe net (zero is valid) before break-even shows. A payout is counted when it is
recorded, not when Xsolla transfers it. Xsolla takes back the payout of what it refunds, so a refunded order counts
only the share not refunded: nothing after a full reversal.
