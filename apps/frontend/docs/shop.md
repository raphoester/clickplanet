# The shop

The game offers flag time through either the wallet or direct checkout. The backend sets the mode and the
[shop rules](../../backend/docs/shop.md). The hosted payment page shows the payment methods available
for this buyer and currency. The game never asks a player to choose a payment provider.

## Flag time with Shekels

- **On a phone (under 481 px) each plan is a full-width row**: its name at the start, its price at the end, the
  picked one on the picked plate with its check. Three columns under 100 px wide broke the names inside their words
  ("semain / e"); the owner accepted rows for the same fault before. A desktop keeps the columns. In both, the three
  names have one size.
- **Each term is a single purchase.** Only entries for `flag.week`, `flag.month` and `flag.year` in the wallet
  catalog can appear. A cached direct catalog can still contain a sale and subscriptions. While the wallet mode
  is unknown, unavailable or enabled, hide those offers, including badges and queued sale announcements.
  A catalog error keeps the shop door open for retry. Earned coin offers and held credits remain independent.
- **The preview carries the term through sign-in.** The player chooses or makes a flag before the review can
  open the wallet for that specific flag or submission. The wallet asks for confirmation. A top-up adds balance
  only. A paid submission still needs approval and rejection returns the Shekels.
- **One payment per target at a time.** Keep a pending direct checkout checkable after the switch, with no
  resume or replacement action. An unresolved wallet spend also blocks another purchase and use of a credit on
  that target, even after dismissal. A pending credit blocks spending Shekels. Existing renewals keep their
  stop control. After a confirmed extension, reopen the flag from Your flags to buy more time.

## Its doors

- **The menu and phone buttons open the [storefront](storefront.md) on Your flag.** Guests can browse the preview,
  type their hometown, see the price and compare plans before signing in. The [coin chip](coins.md#the-shop-page)
  opens Bonuses.
- **The preview shows the server's price and whether that term renews.** Plans shows each term, its payment
  schedule and any available coin price. The server catalog is read at load.
  With no cash plans the coin chip still opens the earned-coin shop.
- **Choose a term once.** The [flag form](flag-submissions.md#the-doors) carries the chosen plan to the payment page
  if still sold. A player can change it there before agreeing to the terms and paying. The preview never starts a
  checkout. A guest keeps the term through sign-in. Signing out or changing buyers clears it so the next buyer
  starts with their own choice.
- **The preview and payment pages share a default.** Keep the player's choice or the term of a resumable checkout
  while offered. Otherwise prefer the week paid once, then the lowest first charge. This avoids preselecting a
  subscription just because it costs less per day. The same sale percentage applies to every term, so a lower
  regular price always gives an equal or lower first charge.

## The direct offer

- In direct mode a server with no plans or no shop (`Unimplemented`) has no paid offer or shop door.
- **The plans, the consent and Pay are one piece** (`PlanOffer`), on a new flag's paywall and on a flag's pay page.
- **Compare durations by daily price.** Round each daily price up for display. Award Best value only for a unique
  lowest rate before daily rounding, using first charges after any sale. Only an active sale earns a percentage
  badge. A difference between the daily rates of two terms is easy to mistake for a discount on the bill.
- **Colors keep their jobs** ([`DESIGN.md`](../DESIGN.md)): the button's colour is the currency (red coins, blue
  euros, and a Shekel price is blue too: Shekels are bought with euros), yellow marks the plan picked and the best
  value, pink a discount. Nothing else in the shop is red or blue.
- **One unchecked consent box: the EU's waiver of the right of withdrawal for digital content**, worded for when what
  is bought starts. The server refuses a checkout without `starts_now`, so Pay stays off until the box is checked. A
  flag that closes while its page shows changes the line and unticks the box.
- **The page never retries a checkout.** Only a buyer's press can start or resume payment. Closing the offer,
  changing its target or changing accounts discards a late redirect. Closing the form leaves the request in the
  shop store. Until it answers the tab can launch no other redirect and the same target offers no credit. A late
  page can be checked or resumed with fresh consent. A failure releases the offer. Changing buyers clears both
  choices immediately, including a direct switch between two signed-in accounts.
- **The paywall reads the submissions again when a checkout is refused `unavailable`**: the server refuses a flag whose
  name another flag took, and the read says so.

## A sale

**In wallet mode the server tells the sale as facts and the page does no money arithmetic.** The catalog gives each
pack's price now, its list price while a sale runs, the sale's name, cut and end, and the smallest top-up
([the backend's wallet](../../backend/docs/wallet.md#a-sale-on-the-packs)). A card shows one cut, the sale's, never a
volume burst beside it. A price is struck only where the server sent a list price: never on a shortfall's top-up. At
the sale's end the store reads the catalog again; an order agreed on a stale page is refused and its review says the
price changed. The shop's door and the sale screen show the sale of the shop's mode.

In direct mode:

- **The page takes the cut off the prices itself, from the sale's raw facts** (`percent_off`, `ends_at`). A page of an
  older build ignores them, and Stripe's page lowers the price. The store drops the sale at its end by a timer, with no
  read.
- **A plan that renews says "Then €10 a month"**: the coupon is off the first payment only.
- **The struck line crosses the digits alone**: drawn through the euro sign's bars, "€4" read as "£4".

## A mail's visit

**Every checkout in the visit that a marketing mail's link started carries `source: "mail:<mail id>"`.**

- **The visit is the tab**: the mail's id is kept in the tab's session storage, so it lasts through a Google or Discord
  sign-in and a round trip to Stripe, and a new tab starts with none.
- **Any flag paid in that visit counts for the mail**, not only the one it was about.
- **The page never reads the funnel**: no line says where a player came from.

## Time for a flag held

- **While a renewal runs, a flag's pay page shows Stop renewal in place of the plans**: the server refuses a second
  plan, which would charge twice. A stopped renewal charges no more, so the plans show again.

## Back from Stripe

- **A return address is never a receipt.** On a flag return the page removes `shop=paid` or `shop=cancelled` and the
  `checkout` reference together, keeping other parameters and the hash. A return carrying `cosmeticOrder` belongs to
  the cosmetics flow. Neither the route nor the tab's storage can confirm a payment.
- **Only the buyer's `GetMyCheckout` answers what happened.** The same check runs on both routes. A checkout left
  behind can still be paid. A legacy link, a guest, an inaccessible checkout or a read that never succeeds gets no
  success or failure claim. The sale of time and the approval of a flag are separate decisions.
- **One status read at a time.** While the payment or its refund is pending, or the network is down, reads back off
  from 2 seconds to 15 seconds, for 2 minutes at most. In that window the reader waits for a guest to sign in.
  Once it has a buyer, changing accounts stops it. A replacement checkout also stops the previous reader, even
  for the same flag. Only the matching checkout ID can update the offer. No read can create a checkout.
- **Browser Back can skip both return addresses.** Before leaving, the tab records the checkout reference and
  deadline. A page restored from the browser cache checks the reference too. After automatic checks end, a refresh
  makes one read without reopening an old form. For a known target, Check payment reads again, including between
  automatic checks and when no cash plans are on sale. Both time out after 10 seconds. An unresolved reference
  stays in the tab until replaced or cleared.
- **The server names the plan and the target to restore on a cancellation.** Only a submission still payable by
  this account, a flag still held or a claim still open can be restored. A pending payment or refund blocks
  another purchase for that target, including spending a credit. A confirmed failure or expiry releases the offer.
- **Applying a credit also blocks cash checkout for that target** until the outcome is known. A
  [lost credit reply](flag-submissions.md#flag-time-held) keeps the choice blocked across reopening within the game.
  The player must give fresh consent before starting a cash checkout. If another tab has already opened a checkout,
  the [shop](../../backend/docs/shop.md#choosing-credit-or-cash) keeps the credit held and the page checks the existing
  payment.
- **Consent starts unchecked on return.** In direct mode a cancelled but still pending session offers Return to checkout for
  that exact session. Switching plans clears consent and requires a separate press. Both send the previous checkout
  ID so the server can verify the old session before resuming it or replacing it. An in-progress refusal from the
  server checks the named payment instead of retrying. A paid return awaiting confirmation offers no payment.
- **After payment, refresh the flags and renewals.** A new flag still awaiting delivery or its verdict is read every
  3 seconds within the same window. The flag stream tells time added. A legacy paid return keeps the old submission
  refresh, without claiming that the player paid.

## In fake mode

A checkout comes back in the page with no load (a load would forget the fakes), and the webhook's work lands 2 s later.
After `signIn()`, make a flag, press Next, pay on the paywall, then `approveSubmission()`. `shopOff()`,
`refuseCheckouts(code)`, `renewingElsewhere(code)` and `startSale(minutes, percentOff, name)` play the server's refusals
and a sale: the Shekel packs' sale, or with `?directShop=1` the flag plans'. `endSale()` ends it. To claim a flag: `endFlag("xb")`, then search "brit" in the flag picker.

## The legal pages

`/sale` and `/refunds` are plain pages. With the privacy policy's Payments section they still carry a
`<!-- DRAFT: the owner reviews this text before the merge. -->` marker: the owner has to review the text.

## Measuring the shop

`trackShop` in `app/shop/journey.ts` takes one step and only the applicable dimensions. Report an impression when a
product is shown, a redirect when departing, and an auth return after sign-in succeeds. A return from checkout
cannot say that a payment succeeded. The accepted-click listener reports eligibility on the first successful tile
take with plans available each UTC day. The server deduplicates across tabs and reloads.

- **A random id for 30 minutes per tab** survives a trip for sign-in even when the account changes. Session storage
  holds that id and expiry only. With storage blocked, only an in-page journey survives. Each report has a fresh
  random id. Repeated display effects in one turn count once. Distinct actions still count separately.
- **Only the channel leaves the page.** A valid mail source becomes `mail`, anything else `unknown`. Use a promotion
  flag only if known and an experiment arm only when assigned. Device is a coarse class. The server derives linked
  status and account age from the token.
- **Telemetry never mints, retries or updates connection health.** Only the real game installs the reporter. It uses
  a token the page already holds. A sign-in or cancel return can wait up to five seconds for the game's own resume.
  A missing token, storage or transport failure and a full set of 16 pending calls can all lose reports silently.

See [Shop journeys](../../backend/docs/shop.md#shop-journeys) for the limits and the meaning of the counts.
