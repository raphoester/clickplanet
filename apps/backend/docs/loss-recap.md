# What a flag lost while its player was away (`GetLossRecap`)

**`ClickService/GetLossRecap(since_unix_ms, country_id)` answers the tiles the flag held at `since` that another flag
holds now, by that flag.** The page asks it once when a player comes back (see the page's
[loss recap](../../frontend/docs/loss-recap.md)). It is a read: no rule reads it, so it is a query
(`get_loss_recap_handler/loss_recap_query`), not a domain package and not a projection.

## What it answers

`LossRecap{tiles, takers, board}`, or nothing:

- **`tiles`**: every tile the flag held at `since` that another flag holds now. A tile taken back since, a tile a bomb,
  a knock-out or a cut-off left blank, and a tile its holder moved to a flag it paid for (`Moving`, see [The move
  offer](move-offer.md)) are no loss. The flag's level, not the player's own tiles.
- **`takers`**: the flags that hold them, the most tiles first, ties by code, 3 at most. Each with its `tile_id`: the
  tile nearest the mean point of its largest group of touching tiles (`clicks.Played`'s neighbours and positions), where
  the page flies the camera.
- **`board`**: the world's board, which the tile ids are of.

**Nothing** when:

- the caller has no account, plays another flag now, or changed its flag after `since` (`allegiances.changed_at`);
- an arena plays now, or one opened or closed after `since`; a reset (`map_resets`) or a switch of the world's board
  (its latest era) came after `since`: the map now is not the one the player left;
- the loss is under the floor: `cpboards`' `Tiles(10)` (10 tiles on `earth-1`, 39 on `earth-2`: a click or two, which
  every flag loses all the time) and 2% of the land the flag held at `since` (a big flag loses that much each hour, and
  the quit measured on 2026-11-10 follows a loss of 20% or more).

`since` is the page's own: the last time it was seen open. The server reads no more than the last **72 hours** (the
ledger's window in memory, which the operator's tools read too), and nothing after now.

## How it is read

The map in memory (`StateBatchDense`), then the `ledger_events` rows from the first position at `since`
(`postgres_ledger_positions.From`, by the primary key), in position order. A tile's owner at `since` is the `previous`
of its first change after it (`Event.Replay`, every kind), as in [The map's last 24 hours](recent-map-history.md); a
tile no event changed holds what it holds now. A take a revert forgot is seen through (`ledger.Erasure`), but only from
the rows read: a drawing forgotten before `since` and painted over after it counts its paint as the owner then.

**At most 2 reads at once**: a third waits for one to end, or for its caller to leave.

## Cost (measured 2026-12-04, laptop)

A synthetic ledger of 1.47 M takes, 157,000 a day (production's rate) on a map of `earth-2`'s 1,004,682 tiles, a take
in 20 from the flag. Warm (the rows of the last 72 hours are the ones `GetRecentMapHistory` reads each half hour):

| away | 1 h | 8 h | 24 h | 72 h |
| --- | --- | --- | --- | --- |
| one read | 17 ms | 55 ms | 150 ms | 450 ms |

## Tests

`loss_recap_query`'s postgres suite: the counts, the takers' order and the cut at 3, the middle of the largest group, a
tile taken back, cleared, lost before or won since, a move, the floor in tiles and in share, the 72 hours, a `since` in
the future, the caller's flag and its change, a reset, a switch of board, an arena now, closed or opened since.
