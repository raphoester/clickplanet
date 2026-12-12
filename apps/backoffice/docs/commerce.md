# Commerce

**Ops → Commerce** opens the last finished UTC month. A link such as `#/commerce/2026-11` keeps the selected month.
Only the backoffice operator session can open the report or save figures. The shop supplies [the charge counts and
their limits](../../backend/docs/shop.md#monthly-commerce). Revenue is always separate by currency.

**The totals include all recorded payments in this database, including any test charges.** Cosmetic checkout
currently accepts test payments only. Gross and one-offs show the cosmetic share separately. Keep test activity
in a separate database. Use the actual statement for settlement and break-even.

## Recording a month

Choose **Edit costs and net** or add a three-letter currency even if it had no charges. Enter the recurring operating
costs for that month. When the month has no entry, the latest saved costs in that currency appear in the editor for
review. Check **All costs included** only after reviewing every line. Editing a line clears that check. To confirm
no costs, enter a named zero cost. Use short expense labels, since the normal admin log includes the request.

Enter the actual net settlement for this shop from the statement for that calendar month after deductions, in the
settlement currency. Settlement timing can differ from charge timing. A negative amount or zero is valid. An empty
field means unknown and clears a previous entry on confirmation. The page never derives settlement from gross or
reversals. Confirming replaces that month's figures for that currency only. After a conflict, reload to review the
newer entry.

## Break-even

Only a saved, confirmed cost list and a known settlement in the same month and currency allow a comparison.
Coverage is net divided by costs, shown as a percentage truncated to one decimal place. Zero costs have no ratio.
A shortfall is costs less net. A positive remainder is shown as a surplus. All amounts use integer minor units with
the currency's decimal precision. A cost or settlement entered in another currency stays separate.
