# The map's last 24 hours (`GetRecentMapHistory`)

**The public GET offers the last finished day of the world's map.** All players use the same half-hour steps
(:00 and :30 UTC) to make [their videos](../../frontend/docs/player-videos.md). Matches share two cores with
postgres and have a tick every 33 ms. A page load must never wait for a ledger read or start a burst of them.

## Which day is safe to show

- **Each call checks one postgres snapshot** of the [forgetting count](revert-erasure.md), the resets and the
  world's latest board and era start. These survive a restart, unlike the live map epoch. The era start matters
  even if the world switches back to a board it played before. Counting resets also catches a late reset.
- **Serve the current or previous half hour immediately.** Older rows help rebuild, but the page could mistake
  an old loss for today's. The browser keeps a current answer until the next step and the previous one for at
  most two minutes, up to that boundary. A revert, reset or switch rules out every older revision, including
  the saved row. Without a safe answer the call returns an empty history with `no-store`, so building a video
  never counts as a lost connection. A copy already in a browser can last to the end of its cache lifetime.
- **Only demand starts work.** A miss or an old step signals one worker. Further calls during the build queue
  nothing. A caller leaving cannot stop the worker. Shutdown can, before the pool closes. A failed build leaves
  the last answer in place until another call asks for a build.
- **The worker checks the revision again before saving.** One upsert replaces the gzip response and the erasure it
  was built with together. Boot restores that row once, so a burst of reloads shares the same read. A missing or
  unreadable row leaves the cache cold. The Connect codec and gzip writer reuse bytes only for the selected
  response, preserving the interceptors, JSON and uncompressed calls.

## A bounded read

- **Start at the later of the world's last reset and board switch.** Both clear [the erasure](revert-erasure.md).
  Before the day, only paint hidden by a revert matters. While none remains, a primary-key range needs only the
  position of its first forgotten event. From there the reader must see kept events too, since they cover paint.
- **Keep the erasure just before the day**, at the position found with the ledger's one-minute allowance for
  out-of-order times. Save the hidden tiles before the rewind consumes them. At the next step only half an hour
  needs advancing, even after a restart. Another revision starts afresh. This checkpoint is separate from the
  operator's at the ledger head, so a sleeping worker holds no operator lock.
- **Snapshot the map before finding the ledger's end.** A change between those reads can then be rewound. When an
  arena plays, read the stored world in pages. The rewind uses only the world on its current board. The fixed end
  prevents a slow build chasing live clicks. A change after the final frame still matters for the opening map.
- **Close each page before resting** so a build holds no connection between ranges. The pace charges elapsed work,
  including database time, and rests nine times as long to leave room for postgres and garbage collection.
  The opening map is walked in batches, changes encoded one frame at a time and gzip written in chunks. A
  database wait can extend a slice without using a core. The opt-in `CP_RECENT_HISTORY_SCALE=1` test measures
  elapsed time, Go process CPU and Connect GETs on 3.75 million synthetic rows.

## What the answer contains

- **Up to 49 frames.** A reset or switch starts the day at the first step at or after it. One after the day's end
  leaves no frames. The first is a whole map, two bytes per tile between the first and last held, indexing sorted
  flag codes after the empty code. The size budget is 1 MiB gzipped on every world board.
- **A tile opens on what its first change took it from**, seeing through forgotten paint. Unchanged tiles open
  as they are now. Each later frame lists only changed owners and the seconds into the step of their last change.
  Changing back within a step leaves no change in that frame. Hits count takes and shield strikes. No account
  is sent.
- **Rewind cannot reconstruct an unrecorded change** such as the tiles restored by a revert, or a change in the
  last second that the ledger has yet to flush.
