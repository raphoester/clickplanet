# Collection tab

Import `Collection` and `CollectionProps` from [index.ts](index.ts). Mount in the shop's scrolling tab body, keyed
by account. The shell owns the dialog, focus trap, scroll area, reads and writes.

- Pass current server offers in order. Map each product to its `itemIds`, `liveMode`, integer `amount` in minor units, ISO
  `currency`, optional `season` and `endsAt` in epoch milliseconds. Refresh when sales change. The server decides
  availability. Keep supplying owned and equipped IDs even with no offers.
- Feed `onSelect` back into `selectedProductId`. Omit the selection for the first supported offer. Save the ID
  on sign-in or checkout and restore it on return. The preview mode, the piece within a set, My items and the
  unchecked consent step are local. Check `reviewOpen()` before redirecting, even if the same product is selected
  again. In direct mode, only `onBuy({productId, liveMode, amount, currency, startsNow: true}, reviewOpen)`
  requests checkout. Always echo the terms shown to the buyer. A different mode requires a fresh review.
- In Shekels mode the cosmetic catalog still supplies the pieces. Only the wallet catalog supplies prices,
  keyed by product ID. `SpendButton` opens the shared review. A missing quote, loading state or read error
  must never reveal the direct price or let a player resume an old cash checkout. Preserve the player's
  product and selected piece through sign-in without starting a purchase.
- Keep checking old orders and reserving their pieces. A pending wallet spend also reserves its pieces.
  An exact top-up can carry the same product ID and grants no items. Use `onDelivered` to refresh inventory
  after a verified spend. The collection feed also listens for later receipts after the review closes.
  Wait for every piece in the buyer's inventory before offering equipment or releasing the reservation.
- Use `state="guest"` for browsing or `"ready"` after an account read. Supply pending orders and the latest
  relevant return per product in `orders`, each with the server's offer snapshot. Map pending or processing to
  `awaiting-payment`, verified paid to `confirmed`, and reversed to `refunded`. Clear terminal notices after
  reconciliation. A return URL cannot establish payment. `onRetry` only refreshes reads.
- Set `busy` during writes. Equip and unequip receive one item ID. Resolve its slot in the parent and clear
  that slot on unequip. Supply the resulting inventory for feedback. Orders never grant ownership here.
- The three `nameplate.*` designs keep their original IDs for purchases and equipment in the `frame` slot.
  Country sets grant a shared frame, an emote pack and a capture effect independently. Supply the order's
  expected grants for previews, keeping its original terms for payment checks.
- `renderArt({itemId, size, player})` returns noninteractive art. Wrap the real flag, optional earned title and
  display name in the shared art, with a `bdi` around the name. Profile uses `showcase` and Map uses `tag`
  with the same `itemId`. For `tag`, return the actual positioned map pill with its original sizing.
  `mapBackdrop` can supply the map behind it. For `thumbnail`, use a flag inside the frame or one emote.
  Keep the view switch, reaction choices and Replay in the same control row so comparisons leave the tray in
  place. An effect plays once on mount in the showcase. Its thumbnail stays still.
