# Rolling back a refused click

**A click is painted before the server agrees, and taken off if it refuses.** The server refuses many clicks (a spent
bank, a VPN, a session it would not mint), and a throttled player must not keep tiles nobody gave them. The board never
counts the paint: the counts are the server's.

`TileOwnership` (`@clickplanet/globe/domain/tileOwnership.ts`) holds the rule: `applyOptimistic` paints and answers a
claim, and `rollback` takes the claim back. The repaint goes through `applyChanges`, the same path as a batch or a live
update.

- **A rollback only takes back what that click itself painted.**
  - **The server settled the tile first** (its echo, or another player's claim): the claim is dropped, and a late
    refusal changes nothing.
  - **A later click on the same tile is still in flight**: it owns the paint, and the earlier refusal leaves the map
    alone. Refuse them all, in any order, and the tile ends where it started.
  - **A batch landed while the click was in flight**: the rollback restores the batch's value, not the stale one from
    before the click, and only when it is newer than what the tile last took.
- **A click predicted to be shielded paints nothing**, so it has nothing to take back.
- **Any failure rolls back, a transport fault too.** If the click landed and only the answer was lost, the stream's
  echo paints it again; if the echo came first, the rollback is a no-op. A transport fault rolls back with no sound and
  no dialog: the [connection card](backends.md#connection-health) says why.
