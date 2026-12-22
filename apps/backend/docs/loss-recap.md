# What a flag lost while its player was away (`GetLossRecap`)

`GetLossRecap(since, country)` answers the tiles the flag held at `since` that another flag holds now, by taker. The
page asks it once when a player comes back (see the page's [loss recap](../../frontend/docs/loss-recap.md)).

- **The query reads the current map and replays changes in ledger order.** A tile's owner at `since` is the previous
  owner of its first change at or after that time. The query locates the start by primary key, allowing one minute
  for out-of-order timestamps. It checks the exact time during replay.
- **The saved events still in memory are read from a snapshot.** The ledger releases its lock before replay.
  A flush advances the snapshot's end and publishes new revert marks only after commit. A restart restores each
  row's `forgotten` bit, including takes whose account has since been anonymized. The reader receives no caller IDs.
- **Only the older part of the window can require a streamed PostgreSQL read.** When retention or the event cap
  evicted rows, the query reads them up to the snapshot's first retained position, excluded. The same erasure
  and ownership tracker continue across that boundary.
- **A loss is the flag's, not the player's own tiles.** A tile taken back since, left blank (a bomb, a knock-out, a
  cut-off) or moved by its holder to a flag it paid for is no loss. Nor is a clash's bet given to the winner: every
  transfer's tiles are moves, and the player chose that fight.
- **It answers nothing across a change of map**: an arena now or opened or closed since, a reset, or a switch of the
  world's board. The map now is not the one the player left. Nor when the caller plays another flag now, or changed its
  flag since.
- **It answers nothing under a floor**: `Tiles(10)` of the board (a click or two, which every flag loses all the time)
  and 2% of the flag's land (a big flag loses that much each hour). The quit measured follows a loss of 20% or more.
- **It reads at most the last 72 hours**: the ledger's window in memory, which the operator's tools read too.
- **A revert's erasure is seen only from the rows read**: a drawing forgotten before `since` and painted over after it
  counts its paint as the owner then.
- **At most two replays run at once.** Each builds a map of changed tiles. A canceled request stops waiting or
  reading so a burst of returning players cannot keep stale work running.
