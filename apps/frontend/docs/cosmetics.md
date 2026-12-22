# Permanent cosmetics

The server sells an offer and grants its individual pieces. The collection and public appearance still work with
sales off, after a season ends and when the current catalog no longer contains the offer. Only the server knows
which offers are for sale and how much they cost. Sale timestamps are milliseconds in the page, and amounts are
tax-inclusive minor units in the given currency. No piece confers a gameplay benefit.

## Sets and shared frames

The map tag, profile, chat author and Active Players list share one `FRAME` slot (`frame` in the client).
Equip or clear it once for all four.
Use the slot supplied with the item. The standalone frames keep their product and item ids
`nameplate.solar`, `nameplate.aurora`, `nameplate.tidal` and `frame.orbit`, so a prefix cannot tell you the slot.

The Poland, Palau and Void sets (`pack.pl`, `pack.pw`, `pack.void`) each grant a frame, four chat reactions worn together and a
capture effect. The three slots are independent. [Cosmetic sets](../src/app/cosmetics/cosmeticSets.ts) register
the art and names. The offer or receipt supplies the actual pieces. The inventory includes any additional
grants, such as the capture effect for earlier Poland buyers.

Existing orders keep their original terms. Treat earlier references to `nameplate.pl` as `frame.pl` in the
collection. If a player wore different designs on the map and profile, keep the profile frame equipped and
leave the other design available in My items.

## Collection integration

`PlayScreen` starts `useCosmeticsFeed` once. The UI reads `useCosmetics` from
[`cosmeticsStore.ts`](../src/app/cosmetics/cosmeticsStore.ts) with ordinary Zustand selectors. The typed snapshot
is `CosmeticsStore`. Read `catalog` and `collection` independently. Both can be loading, ready or in error.
A guest has `collection === "guest"` and can preview `offers` without coins, a profile or a session.

- [CollectionShop](../src/app/cosmetics/CollectionShop.tsx) supplies the collection tab to the ordinary shop.
  The tab appears for a current offer, an outstanding order, a return or an owned item. It shows the player's
  country, name and earned title through [the shared art](cosmetic-art.md). The actual-size view uses the
  positioned map pill. On a short landscape screen the price and action sit beside the preview.
- The display case is the collection's one hero: the prism frame round the stage and its tray, rays behind the
  piece, a fat card per choice. The categories and the two sizes are segment rows. Buying is the
  currency's button (blue for euros), wearing is gold. The art keeps its own colours: only what holds it is styled.
- The display case takes its height from the available width and screen height. Controls get their own row.
  Only the selected artwork is mounted and it scales down if a wrapped name or a late title makes it too tall.
  Keep the changing stage out of scroll anchoring. Otherwise switching back from the map pill can move the
  whole shop even when the case stays the same height. On short phones the offer scrolls with the tray so it
  cannot cover a piece button.
- Sets share one tray. Switching sets keeps the same kind of piece in view when the new offer contains it.
  Two sets fit side by side. A longer list uses the device's picker so the display case stays in place.
  A country set shows its flag. A theme like Void uses its first emote and localized set name instead.
  Replay remounts only the effect inside the measured preview. This keeps focus and the original visibility
  report and never sends a capture. Only supporter offers show seasonal dates.
- Use `offer.productId` for selection and checkout. Each entry in `offer.items` and `owned` carries its own
  `itemId` and `slot`. Look up `worn[item.slot] === item.itemId` to show the equipped piece.
- `select(productId, itemId)` can also pick a particular piece of a bundle. For a purchase prompt call
  `rememberForSignIn(productId)`. From My items call `rememberForSignIn()` to reopen inventory after sign-in.
  The latter reports the sign-in steps without a product or purchase intent. Call `forgetIntent()` if the player
  abandons the prompt. Email sign-in works in memory even if storage is unavailable.
- When `entry` appears, open the collection and call `consumeEntry()`. Observe `selectedProductId` for the
  restored selection. On a payment return the buyer's order supplies the product, possibly after the page opens.
- Only a fresh, explicit payment action calls `purchase({productId, liveMode, amount, currency, startsNow: true})`.
  The offer supplies the payment mode. Show the real purchase agreement only for `liveMode: true` and the
  test notice otherwise. Changing the displayed offer clears consent, including on a resumed checkout.
  Echo the exact mode, amount and currency the buyer reviewed. Older clients omit these fields and the server
  refuses their live purchases. A return link or a sign-in never supplies consent.
  The store sends the visit's mail source, suppresses simultaneous submissions and never retries checkout.
  Closing the shop, leaving the tab or changing products discards a late redirect. A lost answer triggers
  inventory and catalog reads. `busy` identifies the action in flight and `error` its
  refusal or transport failure. Use the page translator for all messages and prices.
- Use `equip(item.slot, item.itemId)` to wear an owned item and `equip(item.slot)` to clear that slot.
  The server must acknowledge the change first. The collection follows the linked account immediately unless
  the tab has saved checks or a buyer-specific return. In that case wait for the profile ID and reconcile the
  matching buyer's orders before offering payment or resumption. If no profile arrives within eight seconds,
  Try again reloads the account. Guest browsing remains available after sign-out. Account changes invalidate
  previous reads, writes, redirects and order checks.

## Returning and checking

Both `/play?shop=paid&cosmeticOrder=<uuid>` and the corresponding `shop=cancelled` route mean **check this
order**. The page consumes the query once, keeping unrelated parameters and the hash. Mixed flag and cosmetic
references, duplicates and malformed ids yield no receipt. A guest needs to sign in before any buyer lookup.

Before redirecting, this tab saves the selected product and piece against the checkout ID and the buyer's
account ID when available. Only a matching return can restore the selection. The buyer's verified order supplies
the product and must contain the saved piece. That order also supplies the set for previews and equipment after
the sale ends. The tab stores no consent or proof of payment.

The sign-in destination is consumed once. Each paid return blocks resuming that order while confirmation
is outstanding. A later checkout or cancellation can change the destination without replacing earlier checks.
For a known buyer the tab keeps up to 16 order IDs and their individual deadlines, up to 15 minutes from each
return. Reloading does not renew them. The tab drops references on a change of buyer, an inaccessible or
unsuccessful order, a reversal or delivery of all pieces. With storage unavailable a fresh return URL still
starts a buyer-only check, but a subsequent reload loses the references and the original selection.

Only buyer reads populate the in-memory receipts in `checks`. A verified payment awaiting delivery stays
protected during this session even past the tab deadline. On reload, a saved order absent from the pending
list gets a buyer-only lookup before the collection offers checkout. No saved reference proves payment or
grants items. A different offer remains purchasable while another order is checked.

`pendingOrders` is the account's outstanding list. `order` is the latest verified lookup for `orderId`. Prefer
that snapshot over a retained receipt, and either over a duplicate in the list. Pending may still have a
resumable payment page. Processing means
wait. Either reserves its pieces across bundles. An empty checkout URL starts a check in place. The server
alone confirms paid, failed, expired or reversed. Check status keeps a paid order on screen until every piece
appears in `owned`. A paid foreground order waiting for delivery and a failed inventory read both use
`retryInventory()`. Checking a different order brings its receipt into the foreground.

Checks run one at a time for up to two minutes, backing off on delays or network failure. Show `checking` and
`orderError` separately. Use `check(orderId)` for a pending order or a manual status check after timeout.
`refresh()` rereads the catalog and inventory and rechecks the last order if idle, as on return to a visible tab.
`dismissOrder()` clears the current lookup while keeping the account's outstanding list.

## In the game

Use [discover.ts](../src/app/cosmetics/discover.ts) for a public item. `useDiscoverable(itemId)` tells a
profile, tag or chat whether there is an active offer or an owned piece to show. On a press, call
`discover(itemId, entry)` and close the original panel only when it returns true. The shop opens on that
piece, including inside a set. When a seasonal offer ends only owners can open it in My items.
Neither discovery nor returning from sign-in starts a payment. Visible artwork and details report separately
through [the shop journey](shop.md#measuring-the-shop). Only server-confirmed equipment changes count as equips.

`useWornCosmetics(accountId)` from [`wornStore.ts`](../src/app/cosmetics/wornStore.ts) returns a stable map
with optional `frame`, `emotes`, `effect` and `badge` item ids. Missing ids and unread accounts draw the
ordinary player. The public feed follows [badges](badges.md), batching a frame of requests in groups of 100,
keeping even empty results for five minutes and waiting a minute after errors. Own changes win over older
batches. `useWorn.getState().expire(accountId)` requests a fresh appearance on opening a player card.

## Playing locally

In [fake mode](commands.md), run `signIn()` and wait for `cosmetics().collection === "ready"`. The console's
`cosmetics()` returns the current store snapshot. For example, try
`await cosmetics().purchase({productId: "pack.pl", liveMode: false, amount: 500, currency: "eur", startsNow: true})`
for the €5.00 test offer.
The fake returns in the same page and confirms two seconds later. Try `await cosmetics().equip("frame", "frame.pl")`
and then `await cosmetics().equip("frame")`. Check the map tag and profile after each change.

- Before the next purchase use `fakeCosmetics.respond("cancelled")`, `"pending"`, `"processing"`, `"failed"` or
  `"expired"`. With `fakeCosmetics.respond("paid", 15000)` confirmation takes fifteen seconds.
- `fakeCosmetics.settle("paid", orderId)` settles an outstanding order. `fakeCosmetics.settle("reversed", orderId)`
  refunds a paid one. Omit the id for the newest order. Call `cosmetics().refresh()` to see a later refund.
- `fakeCosmetics.on = false` followed by `cosmetics().refresh()` hides offers while keeping owned pieces usable.
  The console can add a second product sharing a piece to `fakeCosmetics.offers` to exercise reservations.
  All fake orders and inventory live only until the page reloads.
