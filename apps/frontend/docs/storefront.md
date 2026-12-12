# Storefront

The game menu and the phone shop button open **Your flag**. The coin chip opens **Bonuses**. Both use the same
`ShopPlace` in the play screen, so the shop works before the dock or a coin balance is available. The coin chip
still requires a balance. The store for the panel owns just visibility and category.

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
  consent. Charges and streak freezes are only available for [earned coins](coins.md). There is no cash purchase
  of coins or gameplay bonuses.
- A guest can browse cash offers without a coin read. A signed-in player's coin prices and day gate load separately
  from cash plans. The coin list can be retried if the read fails.

## Leaving for sign-in

The flag form handles sign-in by email in place. If a guest leaves for a provider, only the trimmed name and plan
are kept in this tab for at most 15 minutes. On the way back, wait for the account and open that draft once for a
signed-in player. A mail link, payment return or already-open form takes precedence. Closing the sign-in form or
visiting normally clears the intent. The form still works without browser storage, but a full redirect can lose the
draft. Pictures, payment details and consents never travel through this mechanism.

## Adding a collection

Pass a localized label and real rendered content as `collection` to `ShopPlace`. Only then does the category appear
and respond to `useShopPanel.getState().show("collection")`. Keep ownership, checkout and equipping in the feature
that supplies it. Do not list placeholders or a payment button for unavailable items.

## Checks

Run the shop panel, shop panel store and flag time tab tests. With the fake backend, check the guest and signed-in
paths on desktop, 320 px portrait and a short landscape phone. Verify that price and cadence stay readable, the name
survives a tab change, arrows move focus between tabs in both reading directions and Escape closes the shop. Check
that reduced motion stops the silk, stars and capital ring, and that a slow coin read leaves the cash options usable.
