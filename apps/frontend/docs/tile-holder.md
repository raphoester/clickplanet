# Who holds a tile

**A mouse resting on a tile, or a finger holding one still, for half a second opens a card on the player whose take
holds it** (`HolderCard`). A tap takes a tile, so a tap cannot ask: a hold is the one press a tap never is.

- **Only past orbit.** In orbit the same gestures ask about the territory: see [A territory, from
  orbit](territory-card.md).
- **It is drawn over the globe, outside the four zones**, because it is about the tile under the pointer: beside a
  mouse, above a finger, which covers what is under it, and kept on screen (`domain/cardPlacement.ts`).
- **It stays while the pointer is on the tile or on the card**, and goes 300 ms after it left both, so a mouse can reach
  the name. Touch cards stay open until dismissed. Tapping the effect replay can send a synthetic mouse leave
  from the globe, so the grace period applies only to hover. On short screens the body scrolls independently
  of the close button and the capture time.
- **A tap that closes it does nothing else** (`swallowNextClick`): closing the card never takes a tile. A mouse click
  goes through, so a painter's click still paints.
- **Three calls, and planet never learns a name**: `GetTileHolder`, then the public card (`GetPlayer` and
  `GetProgress`, side by side). None needs a token. A new peek aborts the last one.
- **A take with no account is a deleted account**: the ledger keeps a deleted account's takes with no account. So is a
  take whose account `GetPlayer` does not know: an account asked deleted is hidden for its 30 days of grace, while its
  takes keep its id.
- **The card names a player only while the tile wears the flag of its last take** (`holderShown`). The ledger is a
  second behind, and an operator's write keeps no take, so a tile that changed hands since names nobody rather than the
  wrong player. In an arena only the arena's takes count (the backend's
  [Arena battles](../../backend/docs/arenas.md#the-ledgers-readers)).
- **A card always opens; when it cannot name a player, it says why**: no take of the tile's flag holds it, or the read
  failed. A read the next peek aborted shows nothing.
- **"You took it" reads the account `AccountStore` holds**, which it holds for a signed-in player alone, so a guest sees
  its own tile under its guest name.
- **It names the missions the map draws on the tile** (`missionsOnTile`): a mission counts when the tile wears its ring
  or stands on its ground. See [Missions](missions.md).
