# Ghosts, for a quiet first visit

**While few people play, a guided page sees the map fight back near it, with fake raids painted on that page only.**
31% of new players left within 2 minutes, two in three arrived when fewer than 7 played, and with 12 or more online
they stayed 5 times longer. A gamemaster army on the server would break the game's balance, so the fight is fake. The
newcomer must not notice it: every reading on the page agrees with it.

- **Who sees them**: a guided page (see [The front, for a first visit](front-guide.md)), once every tile is read, while
  the "Online" list holds fewer than 7 (`GHOSTS_BELOW`). No list yet means no raid. Never in orbit, never on a frozen
  map. When the room fills, the raids stop and the ghost tiles stay until they end.
- **Never during a battle**: a battle's rules are the game, and a raid would break them (Swiss ghosts taking French tiles
  next to Paris on a Capital Siege map, where Switzerland reaches nothing). When a battle starts, every ghost tile goes
  back to the server's flag at once, the ones a reload paints from storage too.
- **Never on a clash's province**: the end card's numbers must match the map. A ghost on the land a player just lost
  showed more loss than its −N, a ghost on the land just won put strangers on the prize, and a ghost on a staked tile
  read as a take the server forbids. So no raid lands in a clash's province while the page shows its pin, stages it
  (a room, a bet, a seat) or plays its payoff, nor for 1 hour after its pin leaves the map or its payoff plays
  (`QuietProvinces`, kept in `clickplanet-ghosts-quiet` across a reload). When a clash starts or ends, every ghost tile
  in its province goes back at once, the stored ones too. While the page stages a clash or plays its payoff, no raid
  starts anywhere, and no ghost takes a tile the page saw staked or paid off.
- **Never while a virus works**: a ghost on the land a virus spreads into hid its takes, and a ghost on an infected tile
  drew a fake flag over its beat. While a virus is aimed or any tile is infected, no raid starts and every ghost tile
  goes back at once.
- **Never on a mine or a trap**: a ghost's take of an armed tile would set off nothing, and look like a mine or a trap
  that failed. A raid that lands on one is dropped.
- **A raid** (`domain/ghostArmy.ts`) lands within what the screen shows, on the player's flag where it touches another
  flag or free land. It plays the flag next door, never the player's, taps a few tiles a fraction of a second apart,
  then pauses. It stops at once when the player takes one of its tiles back.
- **A ghost takes only a tile a flag holds, with no shield.** A tile a ghost leaves goes back to its holder, and a tile
  going back to free would look like a bomb. At most 40 ghost tiles, and a quarter of the player's flag.
- **Each take ends on its own, 1 to 3 minutes later**, so the tiles go back one by one with a click's glint, as
  retakes would. They are kept in `clickplanet-ghosts`, so a reload paints the same tiles until they end.
- **Paint only**: a ghost is in neither `MapTiles` nor `TileOwnership`, so no version, read or rollback mixes with it.
  Anything the server says about the tile wins: an update, a bomb, a fortify, the player's own click. A ghost on a tile
  the load reads as free is dropped.
- **The board reads them, the territory card does not.** The tiles drawn, the front's rings and the board (`publishBoard`
  moves each ghost tile to the ghost's flag) agree with the map: its "+1" and "-1", the share in "Your clicks", the
  under-attack moment. The territory card, the flags painted in orbit and the fortify targets read the server alone.
- **A tap on a ghost tile the player's flag holds on the server is answered on the page**: the tile is drawn as the
  player's again, with the click's sound and glint. Nothing is sent and no click is spent. A tap on a ghost tile of
  another flag is a real click: the ghost is dropped first.
- **No holder card on a ghost tile**: the server would name the real holder. No fake chat, name or "Online" line.

**In fake mode**: clear the page's storage, reload, and run `fakeBackend.takeLandmass(39, "bg", 120)`. French ghosts
take Bulgarian tiles at the edge of Romania a few seconds later.
