# A claim is one lock

**A tile's owner, shields and holder are one aggregate, `clicks.Tile`, and a player's claim changes them in one step.**
`Tile.Claimed(flag, by)` is the rule: a tile that wears the flag is unchanged; a tile with a shield loses one shield and
keeps its flag and holder; any other tile is taken, with the flag, no shield, and held by `by`.

- **Read, decide and write under one lock.** `TileStorage.Claim` (a click, a spread's neighbour) and `Enclose` (every
  tile inside) hold the tiles' write lock for all of it: read the tile, ask `Claimed`, write the answer, and after a
  take ask `Fortify`. Each write publishes under that lock, so the streams still get the versions in order (see
  [The map's version](map-version.md)).
- **What it rules out.** Two clicks for one flag on one tile: the second reads the tile taken and is unchanged, so the
  ledger keeps one take and the relay tells one `TilesTaken`. A shield placed while a claim decides waits for the write;
  then the claim has struck it, or the placement is refused. A take never wipes a shield it did not see. The `previous`
  the ledger keeps is the owner the write replaced.
- **The adapter decides nothing.** `inmemory_tile_storage` reads a snapshot of the tile and writes the one it is given.
  A write equal to the tile is no write: nothing published, no version counted. A bomb's `Clear` and the operator's
  `Restore` are one lock each too, with their own rule: the shields go home and nobody holds the tile.
- **A locked tile does not change** ([Tile locks](tile-locks.md)): `Clicked` refuses it, and `Claimed` leaves it as it
  is. It is one more field of the same aggregate, read under the same lock.
- **A lock, not a version per tile.** Every write already takes the lock alone, to publish in version order, and the
  read and the rule add well under a microsecond to that hold (a claim is about 0.4 µs). A compare-and-set on a version
  per tile still needs the lock to write and publish, and adds a retry loop and 4 bytes a tile. It wins only when the
  decision is slow or several processes share the map, and the map lives in one process (see
  [Durability](durability.md)). Production peaks at about 46 takes a second on the whole map.
