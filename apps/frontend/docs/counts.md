# The counts are the server's, and every value has a version

**The browser counts no tile.** The leaderboard, each flag's share, the anthem, the share card's rank, each landmass's
painted flag, the territory card and the fortify target all read the server's counts (`GetHoldings`, then
`holdings_changed` on the stream). The map batches (`GetMap`) give the tiles a player clicks, and nothing is counted
from them. See the backend's [The map's version](../../backend/docs/map-version.md). Only on a guided page does the
board move each tile a ghost holds to the ghost's flag (see [Ghosts](ghosts.md)).

## One version rule

- **A count row keeps the version it was set at, and takes only a newer one** (`Holdings`). A row at 0 is kept with its
  version, so an older copy cannot bring it back.
- **A tile value is taken only when its version is newer than the tile's** (`MapTiles`): a map batch, a tile update, a
  bomb's clear and its strikes. That one rule is why an old batch never paints over what the stream said, why a later
  take wins over a clear held back for the bomb's impact, and why a value heard twice changes nothing. So no event
  changes a value by one, except the fortify.
- **A fortify adds a shield with no tile list.** It is taken at once on a tile whose range was read at the stream's
  opening or after; on an older range it waits for that range's next read, and applies if the read is older than it.
- **A new epoch means the server started again** (`MapClock`): every tile's version and every count row is forgotten
  (the tiles stay drawn), and both are read again. A read or an event of another epoch is not taken.

## The load

1. **Every listener is set before any read.** A listener that comes late hears at once the version the stream opened
   at, so a read from then on holds whatever it missed.
2. **`createGlobe` resolves on the counts and the fortresses**: the painted flags, the leaderboard, a flight in orbit
   and the territory card work from there.
3. **The map batches start with the counts, not after them** (measured on Fast 4G: tiles at 2.06 s against 2.27 s).
4. **A tile is clicked only once every batch is read** (`Globe.tilesRead`), and **the painted flags show whole**: no
   owner is sent to the GPU before the last batch, so the map is never seen filling up.
5. **A read older than the stream's opening may miss what happened in between**, which the stream never sends. So
   every range and the counts still older than the opening are read again 5 s later (the reads' `max-age`, so the
   browser does not hand back its copy). The server answers 304 when nothing moved.
6. **A stream that opens again had a gap**: what is older than its opening is read again at once, the fortresses too,
   then 5 s later while a read comes back older. A range stays current up to the last version the old stream told, so a
   reopen in which nothing was written reads nothing.

A tile load that fails after its retries is tried again 5 s later, so the loading card does not stay for good.

## The board renders samples

**The globe ranks on every count it takes in; only the render is sampled.** `useLeaderboardFeed` folds each board into
the badges in a ref, and publishes to React every `SAMPLE_MS`. Two hundred rows and their badge animations rendered on
every batch made a busy planet stutter, and a count nobody can follow is unreadable anyway.

- **A country that won three tiles in half a second pops its arrow once.** `takeInChanges` keeps one badge for a run,
  and drops it for a country that wins a tile and loses it again.
- **A read is told apart from live play exactly** (`live: false` for a read at load or after a gap): sampling the
  stream alone could not do it. A read goes into the ground the badges are measured from, never into the badges.
- **A tick with nothing to publish calls no setter**: handing React the state it holds still costs a render.
- **The cost**: up to a second and a half of staleness on the counts, your own click included. The tile itself paints
  at once, which is the feedback that matters.

## The fakes

`FakeBackend` plays the server: a version on every write, `FakeTally` counting each flag's land and sending
`holdings_changed`, a fortify of a whole province. `ReplayBackend` (clips, the archive) counts with the same `FakeTally`
over the board's landmasses and provinces, so a clip's gold pulse reads the provinces the game reads.
