# Commerce

**Ops → Commerce** opens the last finished UTC month. A link such as `#/commerce/2026-11` keeps the selected month.
Only the backoffice operator session can open the report or save figures. The shop supplies [the charge counts and
their limits](../../backend/docs/shop.md#monthly-commerce). Revenue is always separate by currency.

**Only verified live payments count toward gross, payers and repeat purchases.** Both reports show how many
test payments and unclassified receipts they excluded. Older charges lack Stripe mode evidence and can include
real purchases. A zero live count does not establish that nobody paid. Older purchases can also be missing
from the history used to identify repeats and renewals. Cosmetic checkout currently accepts test payments
only. Keep tests in a separate database. A server unable to separate receipts cannot supply live figures.
Open **How counts work** for the treatment of renewals, repeat buyers and reversals.

## Recent funnel

**Show recent funnel** opens a separate view of today or the last 7 or 14 UTC days. The selected complete month
stays open underneath. Apply filters to read another segment. Refresh keeps the applied filters. The first observed
report helps identify partial coverage. Demo mode simulates only the unfiltered 7-day window. Its sample
includes unclassified payments to show why the two active-account ratios can be unavailable. An experiment filter without
observations cannot establish whether the arm was assigned or what its conversion rate was.

Each browser step counts its own distinct accounts and received reports. Sign-in returns can cross accounts in a
short-lived journey. The section on recorded checkouts shows current outcomes for pages opened in the window.
Page openings and eligible accounts can include testers. A test or unclassified payment appears under
unknown checkout outcome. Only live receipts count as paid, reversed or refused. Conversion and gross per
active account are unavailable when a payment has unknown mode. Charges count by payment time, including
renewals. A charge cannot be attributed to an individual browser
visit. Unsupported sales breakdowns are unavailable. See [Shop journeys](../../backend/docs/shop.md#shop-journeys)
for eligibility, retention and the active-account ratios.

## Test wallet

The monthly report and recent funnel show Shekel activity separately, even after the test wallet is paused.
Sandbox transactions never enter direct checkout counts, verified live or excluded receipts, payer counts,
conversion or break-even.
Hosted top-up sessions count by agreement date. Paid top-ups count by payment date, even if a later partial or
full reversal changes the amounts reversed and Shekels revoked. A top-up for a shortfall only adds funds.

Choose **Shekel top-ups** to see funding activity or a game product to see its purchases. Purchases count by
agreement date and current state. Only delivered purchases contribute buyers and Shekels spent. A refund returns
Shekels to the wallet. It has no euro value in the report. Source filters apply to funding only. Device, entry
point and other browser-only filters hide wallet records. Browser actions never prove payment or delivery.

## Recording a month

Choose **Edit costs and net** or add a three-letter currency even if it had no charges. Enter the recurring operating
costs for that month. When the month has no entry, the latest saved costs in that currency appear in the editor for
review. Check **All costs included** only after reviewing every line. Editing a line clears that check. To confirm
no costs, enter a named zero cost. Use short expense labels, since the normal admin log includes the request.

Enter the actual net settlement for this shop from the live statement for that calendar month after deductions, in the
settlement currency. Settlement timing can differ from charge timing. A negative amount or zero is valid. An empty
field means unknown and clears a previous entry on confirmation. The page never derives settlement from gross or
reversals. Confirming replaces that month's figures for that currency only. After a conflict, reload to review the
newer entry. Previously entered statements stay unchanged. Review their source before relying on them.

Choosing a different month pauses editing and cancels any open confirmation. Restore the original month to
continue editing or select **Show month** to open the new report. A save already submitted stays with its
original month and currency.

## Break-even

Only a saved, confirmed cost list and a known settlement in the same month and currency allow a comparison.
Coverage is net divided by costs, shown as a percentage truncated to one decimal place. Zero costs have no ratio.
A shortfall is costs less net. A positive remainder is shown as a surplus. All amounts use integer minor units with
the currency's decimal precision. A cost or settlement entered in another currency stays separate.
