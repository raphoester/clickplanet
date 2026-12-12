# Permanent cosmetics

The server sells an offer and grants its individual pieces. The collection and public appearance still work with
sales off, after a season ends and when the current catalog no longer contains the offer. Only the server knows
which offers are for sale and how much they cost. Sale timestamps are milliseconds in the page, and amounts are
tax-inclusive minor units in the given currency. No piece confers a gameplay benefit.

## Collection integration

`PlayScreen` starts `useCosmeticsFeed` once. The UI reads `useCosmetics` from
[`cosmeticsStore.ts`](../src/app/cosmetics/cosmeticsStore.ts) with ordinary Zustand selectors. The typed snapshot
is `CosmeticsStore`. Read `catalog` and `collection` independently. Both can be loading, ready or in error.
A guest has `collection === "guest"` and can preview `offers` without coins, a profile or a session.

- [CollectionShop](../src/app/cosmetics/CollectionShop.tsx) supplies the collection tab to the ordinary shop.
  The tab appears for a current offer, an outstanding order, a return or an owned item. It shows the player's
  country, name and earned title through [the shared art](cosmetic-art.md). The actual-size view uses the
  positioned map pill. On a short landscape screen the price and action sit beside the preview.
- Use `offer.productId` for selection and checkout. Each entry in `offer.items` and `owned` carries its own
  `itemId` and `slot`. Look up `worn[item.slot] === item.itemId` to show the equipped piece.
- `select(productId, itemId)` can also pick a particular piece of a bundle. Before opening sign-in call
  `rememberForSignIn(productId)`.
  Call `forgetIntent()` if the player abandons the prompt. A tab keeps just the selection or order reference for
  up to 15 minutes. Email sign-in works in memory even if storage is unavailable.
- When `entry` appears, open the collection and call `consumeEntry()`. Observe `selectedProductId` for the
  restored selection. On a payment return the buyer's order supplies the product, possibly after the page opens.
- Only a fresh, explicit payment action calls `purchase({productId, startsNow: true})`. Start consent unchecked.
  The store sends the visit's mail source, suppresses simultaneous submissions and never retries checkout.
  Closing the shop, leaving the tab or changing products discards a late redirect. A lost answer triggers
  inventory and catalog reads. `busy` identifies the action in flight and `error` its
  refusal or transport failure. Use the page translator for all messages and prices.
- Use `equip(item.slot, item.itemId)` to wear an owned item and `equip(item.slot)` to clear that slot.
  The server must acknowledge the change first. The collection follows the linked account immediately, even
  while the profile id is loading. Account changes invalidate previous reads, writes, redirects and order checks.

## Returning and checking

Both `/play?shop=paid&cosmeticOrder=<uuid>` and the corresponding `shop=cancelled` route mean **check this
order**. The page consumes the query once, keeping unrelated parameters and the hash. Mixed flag and cosmetic
references, duplicates and malformed ids yield no receipt. A guest needs to sign in before any buyer lookup.

`pendingOrders` is the account's outstanding list. `order` is the latest verified lookup for `orderId`. Prefer
that snapshot over a duplicate in the list. Pending may still have a resumable payment page. Processing means
wait. Either reserves its pieces across bundles. An empty checkout URL starts a check in place. The server
alone confirms paid, failed, expired or reversed. Offer a paid item for equip once it also appears in `owned`.

Checks run one at a time for up to two minutes, backing off on delays or network failure. Show `checking` and
`orderError` separately. Use `check(orderId)` for a pending order or a manual status check after timeout.
`refresh()` rereads the catalog and inventory and rechecks the last order if idle, as on return to a visible tab.
`dismissOrder()` clears the current lookup while keeping the account's outstanding list.

## In the game

Use [discover.ts](../src/app/cosmetics/discover.ts) for a public item. `useDiscoverable(itemId)` tells a
profile, tag or chat whether there is an active offer or an owned piece to show. On a press, call
`discover(itemId, entry)` and close the original panel only when it returns true. The shop opens on that
piece, including inside the Poland set. When a seasonal offer ends only owners can open it in My items.
Neither discovery nor returning from sign-in starts a payment. Visible artwork and details report separately
through [the shop journey](shop.md#measuring-the-shop). Only server-confirmed equipment changes count as equips.

`useWornCosmetics(accountId)` from [`wornStore.ts`](../src/app/cosmetics/wornStore.ts) returns a stable map
with optional `nameplate`, `frame`, `emotes` and `badge` item ids. Missing ids and unread accounts draw the
ordinary player. The public feed follows [badges](badges.md), batching a frame of requests in groups of 100,
keeping even empty results for five minutes and waiting a minute after errors. Own changes win over older
batches. `useWorn.getState().expire(accountId)` requests a fresh appearance on opening a player card.

## Playing locally

In [fake mode](commands.md), run `signIn()` and wait for `cosmetics().collection === "ready"`. The console's
`cosmetics()` returns the current store snapshot. For example, try
`await cosmetics().purchase({productId: "pack.pl", startsNow: true})`. The fake returns in the same page
and confirms two seconds later. Then try `await cosmetics().equip("frame", "frame.pl")`.

- Before the next purchase use `fakeCosmetics.respond("cancelled")`, `"pending"`, `"processing"`, `"failed"` or
  `"expired"`. With `fakeCosmetics.respond("paid", 15000)` confirmation takes fifteen seconds.
- `fakeCosmetics.settle("paid", orderId)` settles an outstanding order. `fakeCosmetics.settle("reversed", orderId)`
  refunds a paid one. Omit the id for the newest order. Call `cosmetics().refresh()` to see a later refund.
- `fakeCosmetics.on = false` followed by `cosmetics().refresh()` hides offers while keeping owned pieces usable.
  The console can add a second product sharing a piece to `fakeCosmetics.offers` to exercise reservations.
  All fake orders and inventory live only until the page reloads.
