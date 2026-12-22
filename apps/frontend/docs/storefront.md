# Storefront

The game menu and the phone shop button open **Your flag**. The coin chip opens **Bonuses**. Both use the same
`ShopPlace` in the play screen, so the shop works before the dock or a coin balance is available. The coin chip
still requires a balance. The panel store remembers visibility, category and the entry point when known.

The shop keeps the same frame and header across tabs. The active tab scrolls below the header, starting at
the top on each switch. Check the frame, tab row and close button against the same screen coordinates when
switching between a short inventory, a long offer and the flag preview.

**In the header the pills win and the title gives way** (`TITLE_STEPS` in `ShopPanel.tsx`, on the shared
`useFitSteps`). A long title (Russian "Магазин" at 360 px) first drops its logo, then takes a smaller size; it keeps
at least 8 px from the coin pill. The fit measures, because CSS knows the column's width but not the word's. **Under
340 px of panel the two balances take a row of their own under the title**, and the three tabs size to the panel's
width: the title was hidden there, and the tabs went two and one.
**The tabs take a row of their own when they would cover the title** (`HEAD_FIT`): they sit end-aligned in a
column that can be narrower than they are, so they spill over the title without overflowing themselves (Turkish
"MAĞAZA" read "MAĞA" at 1440 px). The fit compares the two boxes.

## Testing Shekels

With the [fake backend](commands.md), `/play` sells through the wallet; `/play?directShop=1` exercises direct
purchases. Use the same signed-in account across all tabs. The Shekel balance opens the five packs and
recent activity. The gold coin chip still opens Bonuses. See the [funding and item prices](../../../docs/storefront.md#shekels).

**The store is a grid of pack cards and one hero.** The biggest pack gets a thin gold frame and turning rays.
Each discount appears in dark ink on a gold burst. The hero is the last pack of the catalog, whatever it is, so
a catalog with a new top tier moves the hero with it. The Shekel amounts and their bursts are the game's only italic
text: they are an offer. The euro sign on a price is set in the text face, as the display face's euro reads as a "c".

The pack list comes from the public catalog. Show it as soon as the player opens the wallet, even
when the private balance read is slow or fails. Wait for a verified balance before accepting a linked
player's purchase. A transient balance failure gets one retry with the same account. This retry never
creates a checkout or spends Shekels.

Close the panel during checkout creation or receipt verification and press **+** again. The pending
status must reopen without another request. Closing the original panel also cancels permission to
redirect to Stripe when a delayed checkout reply arrives.

### Card-free methods

**A choice appears only when the server lists the card and one more method for that pack.** The server decides by
the buyer's country; the page never guesses. A pack with no list, or with one method, is paid by card as before, so
a country without a card-free method sees the wallet as it was. A method this tab does not know is dropped, never the
pack: an old tab keeps working when the server adds one.

- **The method belongs to the confirmation.** A method change unchecks consent; the order's echo must match it;
  recovery and the sign-in return keep it. An order read later with a method this tab does not know reads as
  `unknown`: the order and its receipt still show, and its own id still matches it.
- **A card-free order opens only Xsolla's Pay Station**: `sandbox-secure.xsolla.com` for a test order,
  `secure.xsolla.com` for a live one, path `/paystation4/`, one `token` parameter. Anything else is refused.
- **Xsolla is named as the seller** above the consent: it sells that payment and refunds it.
- **The return URL carries Xsolla's own `user_id`, `status` and `invoice_id`.** The page reads only `order`, strips
  them all, and trusts only the buyer's read of the order.
- **The checkout journey event carries the method**, for the funnel.

To try it, open `/play?xsollaDemo=1` for Germany's choice (paysafecard up to 1000 Shekels, phone
credit up to 125), or `xsollaDemo=tr` for Turkey's E-PIN. The real flow needs the local API and Xsolla's sandbox: see the
[backend's runbook](../../backend/docs/wallet.md#card-free-top-ups-through-xsolla).

Check the turquoise portrait at the smallest balance size (18 px) and on all five packs. The portrait
stays still on hover and keyboard focus. The price button shows the response. The amount and currency
remain in the accessible label, so players do not need to recognize the portrait.

Compare the rate on each pack with the 50-pack's €0.04 per Shekel. Keep the third decimal where
needed. Rounding €0.032 and €0.028 to cents would make the two offers look identical. The percentage
compares unit prices. The player sees the full euro charge on the button and confirms that amount once.
The checkout page names the comparison pack, as does each button's accessible description.

Start at zero, add the largest pack and check the balance before spending it on one year of flag time.
Verify that the purchase uses all 3,000 Shekels and creates no renewal. Change accounts while a request
is pending. The next player must see only their own activity. After a payment redirect, trust the order
read for the signed-in buyer. A successful top-up still needs a separate item confirmation.

The client checks the complete set of pack sizes for new offers because a missing tier changes the
shortfall quote. Test the 75-Shekel frame from zero (€2.67) and a single freeze from zero (€0.60 for
15 Shekels, with 10 left after spending). A custom top-up uses the interpolated whole-cent charge.
Keep earlier receipts and refunds at their original amounts when the catalog changes.

Keep the payment method attached to the confirmation and the returned receipt. A test screen cannot
authorize a live debit. During a funding pause, check that the player can read earlier receipts and
spend their balance. A shortage must not open another payment page.

For a [lost streak](streak-moment.md#restoring-a-streak), both the exact top-up and the spend identify the UTC
day of the loss. Check the returned day on each receipt, including a retry after a reload. After a verified
top-up, a fresh read of the buyer's offer gives the deadline to show in local time on the receipt alone.
This also works for an ordinary pack or a return without tab storage. The extra time after midnight allows
spending the balance. A new exact repair checkout can only start on the original UTC day.

## The flag on the globe

- `FlagWorld` layers an original animated flag, capital and optional name over the board image from the home page.
  This is a preview. The player supplies their actual artwork and places their capital in the [flag form](flag-submissions.md).
- Show the weekly offer first if the server sells it. Use the same price, active sale and renewal rules as the
  [checkout page](shop.md). A sale on a subscription applies to its first period. With no cash plans the coin shop
  can still offer flag time.
- **Make my flag** carries the place and displayed plan into a fresh draft. **Plans** reveals all terms. A chosen
  term stays selected on the payment page if still sold. A returning player choosing a term without entering a place
  can go straight to their only payable flag. **Your flags** opens their existing flags and credits.
- The hero never sends a submission, spends coins or starts checkout. The payment page still requires the player's
  consent. Only [earned coins](coins.md) buy bonus charges. Both stores retain the earned-coin freeze option.
- A guest can browse cash offers without a coin read. A signed-in player's coin prices and day gate load separately
  from cash plans. The coin list can be retried if the read fails.
- `ShopMove` shows the current territory move allowance next to the flag preview and before paying for a new flag.
  The country picker and shop share the same server status. A move to any playable flag is free once per season.
  A purchase neither grants a move nor reserves one through approval. Show the count and seasonal limit only
  while eligible. Opening the disclosure explains the rules and recurring pauses without starting a move.
  Keep the next flag change time visible during a cooldown. Hide the disclosure for an unknown or expired round.

## Leaving for sign-in

The flag form handles sign-in by email in place. For a provider redirect the tab keeps the trimmed name, chosen plan
and known entry point for at most 15 minutes. The picker can also keep a claimable flag code instead of a name.
On the way back, wait for the account and open the draft or claim once for a signed-in player. A mail link, explicit
payment return or already-open form takes precedence. A checkout remembered from a previous visit is still verified
and protected against duplicate payment while the new draft is restored. Closing sign-in or visiting normally clears
the intent. Without browser storage a full redirect can lose the draft. Pictures, payment details and consents never
travel through this mechanism.

## Measuring the flag flow

- Count a door exposure, shop visit, offer impression, detail or sign-in prompt only when the page is visible and
  at least 10% of the relevant element intersects the viewport. A browser without an intersection observer leaves
  these sightings unknown. A hidden price list contributes nothing until the player sees it.
- Both menu layouts use the menu entry. The device dimension distinguishes phones. A sale nudge is a flag entry
  with a promotion. The country picker and mail link name their own entries. The coin chip has no dedicated
  entry in this vocabulary, so its entry is unset. A promotion is recorded where it is actually displayed.
- A personalized preview is the first nonempty hometown edit or a visible map image while making a flag. The
  report includes no typed text, image, coordinates, target, URL, payment reference or identity-provider details.
  Count a completed sign-in on an in-place transition or when a provider restores a valid draft, claim or mail visit.
  A mail link keeps its own destination and a separate 15-minute guest marker. A new link clears the marker.
  A return that cannot be linked to one of these actions stays unknown.
- Intent means pressing Pay with consent. Checkout means a successful handoff to Stripe, including an explicit
  resume. Use the server ledger for newly created checkouts and payments. A cancellation is a direct cancel
  return with a matching pending checkout confirmed by the server. A reload, Back, a guard review, a closed tab
  or a later payment must never be treated as evidence of abandonment.

## Adding a collection

Pass a localized label and real rendered content as `collection` to `ShopPlace`. Only then does the category appear
and respond to `useShopPanel.getState().show("collection")`. Keep ownership, checkout and equipping in the feature
that supplies it. Do not list placeholders or a payment button for unavailable items.

## Checks

Run the shop panel, shop panel store and flag time tab tests. With the fake backend, check the guest and signed-in
paths on desktop, 320 px portrait and a short landscape phone. Verify that price and cadence stay readable, the name
survives a tab change, arrows move focus between tabs in both reading directions and Escape closes the shop. Check
that reduced motion stops the silk, stars and capital ring, and that a slow coin read leaves the cash options usable.
