# The board the page draws, and the reload when it changes

**The game page draws the board `GetMap` names as it loads, and reloads when the server plays another** (the owner's
choice: a reload, not a rebuild in place). Every tile id the page reads, clicks or hears is a tile of the board it drew,
so a page on the wrong board paints every take on other ground. The reload is the same move as a server restart's
([A server restart reloads the page](../../../docs/reload-on-restart.md)): the new page loads the board, and the bundle
that carries it.

## At the boot

- **The board is read with a `GetMap` of the first tile alone**, which every board has, so the read is never off the
  map for the antibot's `scraper`.
- **An answer that names no board is `earth-1`**: a server from before boards were named.
- **The stream's opening is trusted over the read.** Its first heartbeat names the board, and a stream is never cached.

## Later answers

- **The stream opens on another board: the page reloads at once**, and tells the globe nothing of the new board. A
  change of board cuts every stream, which opens again 500 ms later, so the page reloads within a second: inside an
  arena's 8-second freeze.
- **A `GetMap` batch names another board**: the globe drops it and reads the range again past the browser's cache. If
  that read still names another board, the page reloads.

## No loop

**`GetMap` is a GET the browser keeps 5 s**, so a page that reloads for a new board can read the old one from the cache.
A reload leaves its board and its time in the tab's `sessionStorage` (`clickplanet-board-reload`):

- **After a reload for a board**, a boot that reads another reads `GetMap` again every second, for 6 s at most. Past
  that it takes what the server says, and does not reload again.
- **A board this bundle does not carry is a stale bundle**: the page reloads once for a newer build. If the reloaded
  page reads it again, `StaleBundleError` shows the globe's load failure instead of a reload.
- **The memory lasts a minute**, and is forgotten once a board is drawn. With no storage, a page reloads at most once
  per load.

## The world grew

**A player who saw the world before its switch of board sees "The world grew" once**, on the first page it draws on
the new board (`domain/worldGrew.ts`).

- **It plays on the world's new board alone** (`WORLD_GROWN`), never on an arena's board, never on a first visit (that
  browser never saw the world smaller), and never twice: the board is a `worldGrew` [guide](guides.md) mark when the player closes it. It waits for the
  marks and the front guide's decision.
- **The page needs no word from the server**: the switch cuts every stream, and the page reloads onto the board the
  stream names.
- **To see it in fake mode**: `/play?fakeBoard=earth-2` on a browser that has visited before, after removing the
  `worldGrew` marks from `clickplanet-guides`.
