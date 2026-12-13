# Who holds the tiles

**Each tile keeps the account whose take holds it, beside its owner and its shields** (`tileState.holder`, an index
into a table of accounts). It is a field of the tile, not a view of the ledger: it changes exactly when the owner does,
under the same lock, and is flushed in the same row (`planet.tiles.holder`). The ledger has the same fact, but reading it
for a whole landmass means every change of every tile, and the tiles a spread or an enclose took are only in JSON
payloads: thousands of index probes, or a scan of the whole ledger, for one card.

- **A player's take sets it**: `clicks.Tile.Claimed` holds a taken tile for the account in the context, so each tile a
  click, a spread or an enclose takes is held by the player who made it. A claim that changes no owner keeps the holder.
- **A [seasonal move](move-offer.md) preserves the holder and shields** while changing the flag.
- **The following writes clear the holder**: a bomb's clear, `Restore` (a revert), and a take with no account in its context.
  `GetTileHolder` has the same rule: an operator's write keeps no take.
- **A [stake's settlement](stakes.md) sets it**: each tile a loser staked is held by the receiver it goes to. A
  revert of that receiver clears the holder, like any `Restore`.
- **A switch of the world's board carries it**: each new tile is held by the account that held its parent, so the
  holder card names the same players on the new board.
- **A deleted account is forgotten** (`player.v1.PlayerForgotten`): after the ledger's rows are blanked, its tiles keep
  their flag and shields and lose their holder, on the map that plays and, by one update, on the maps that do not.
- **The holders of a landmass come from the tiles** (`GetLandmass`, `HoldingsOf` in memory), never from the ledger.
- **A province's last fortify comes from the ledger, its lock from the tiles.** `GetProvince` reads the last fortify of
  the map that plays, on its board and its provinces file, through a partial index on `ledger_events`. A lock settled at
  boot or by an operator has no fortify, so the page shows who fortified only when the fortify's flag is the lock's.
