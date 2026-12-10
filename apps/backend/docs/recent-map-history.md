# The map's last 24 hours (`GetRecentMapHistory`)

**`ClickService/GetRecentMapHistory` is the world's map over the 24 hours up to the last :00 or :30 UTC, a frame every
30 minutes.** It is public (no token, a GET) and takes no argument, so the window is the same for every caller. The
page makes a player's video of its flag's day from it.

## What it answers

- **49 frames. The first is whole**, written as `GetMap` writes the map: two bytes a tile into a table of flags. Each
  next frame is the tiles whose owner changed since the frame before, with the seconds into the step of each tile's last
  change. A tile changed back within a step is in no frame.
- **The answer must stay under 1 MiB gzipped** on every world board (`size_test.go`, a synthetic day as busy as
  production's). With one message a tile, the first frame alone was 1.9 MB gzipped on `earth-2`; as bytes it is about
  590 KB. The changes count clicks, so they do not grow with the board.
- **No account.** Each change once carried the account that made it, for the video's end card, which named the flag's
  top players. A viewer knew none of them, so the card names the maker alone, and nothing reads who made a change.

## Rewound from the map in memory

- **No replay from the season's reset.** The query reads the map planet holds in memory, then every `ledger_events`
  row from the ledger's head on, and rewinds: each tile opens on what it held before its first change at or after the
  window's start, and every other tile as it is now. The map is read before the rows, so a change made between the two
  reads is in the rows, and rewound.
- **It reads postgres, not the ledger in memory.** Memory holds the same 72 hours, but it is kept for the operator's
  tools and as the relay's outbox; only the map is meant to live in memory, so a public read adds no reader to it.
- **The rows start at the ledger's head**, a range of the primary key (`plan_test.go` pins the plan, with no sort).
  **`ledger.retention` must keep at least 24.5 hours**: the boot refuses less (`ErrShortRetention`).
- **A take a revert forgot is seen through**: it is in no frame, a tile painted over it opens on what was under it, and
  a take back to that is none. The rewind starts from the erasure of every row before the head, so a drawing forgotten
  long before the window and painted over inside it opens on what was under it. See
  [A revert erases the takes it forgot](revert-erasure.md).
- **A reset or a switch of the world's board in the window starts the history at the first step at or after it**: the
  map before it is gone, or on another board. One after the window leaves no frame at all.
- **It is the world's map, on the board it plays.** An act on an arena's map, or on another board, is left out; while
  an arena plays, the rewind starts from the world's map as postgres keeps it. See
  [Arena battles](arenas.md#the-ledgers-readers).

## What cannot be rewound

- **A change that wrote no event**, such as an operator's `RevertPlayer`: a tile it changed inside the window opens as it
  was after that change.
- **The last second, not flushed yet**: a tile changed only in it opens as it is now.

## Built once per step

- **One build per step for every caller** (`singleflight`; a caller that leaves does not stop it; 2 minutes at most).
  The last answer is kept with its step and what the reverts forgot, and built again at the first call after a new step
  or a revert. A failed build keeps nothing.
- **The answer is cached until the next step** (`max-age` = the seconds left), so a browser asks again only once the
  next frame exists.
- **The first build after a revert or a restart is slow**: it reads the erasure before the head from the reset, seconds
  over a season of millions of rows. Later builds move it on from the last head in milliseconds.
