# A territory, from orbit

**In orbit the pointer asks about a territory, not a tile.** From that far a tile is a pixel or two: nobody aims at
one, and a card on who holds it said nothing anyone could use. So a rest of the mouse, or a long press, opens a card on
the territory under it (`TerritoryCard`) and lights it up; a click flies down to it. A territory is a landmass, or, zoomed
in past the provinces' line (see [The zoomed-out view](zoomed-out-view.md)), a province.

- **Orbit is a zoom, not the map view**: a tile of 5 px or less (`inOrbit`), where the painted flags have the frame to
  themselves. It starts at the same zoom with the flags Off. Past it the pointer asks about tiles again (see
  [Who holds a tile](tile-holder.md)).
- **A click in orbit flies to the territory and takes no tile** (`territoryShotOf`): centred on its extent, north up,
  as big as fits in 60% of the screen, never further out than where the tiles have the frame, never closer than tiles of
  28 px. The player taking the globe ends the flight where it is (`Pilot.cancel`); until then it overrides the controls
  each tick.
- **A name is never cut**: a long one goes on a second line. **A share is never 0% for a few tiles, nor 100% one tile
  short of all** (`sharePercent`).
- **The card's foot is about fortifying the province under the pointer**, since fortify plays on provinces: on a
  landmass's card, the province of the last tile the pointer rested on, followed as the pointer moves.
- **The flags are already on the page**: `Holdings` keeps each flag's tiles of each landmass and province as the server
  counts them (see [The counts are the server's](counts.md)), so the card asks no server for them and works before the
  tiles are read.
- **The players are the server's, and only a landmass's card names its top ones**: the planet counts the holders by
  landmass, so a province's card names none. They are read when the card opens (`GetLandmass`, `GetProvince`, then the
  public cards), and kept in `useTerritoryPlayers` with the territory they were read for, so a card never shows
  another one's players.
- **"Fortified by" shows only when the fortify's flag is the lock's**: a lock settled with no fortify names nobody.
- **A pixel picks the tile whose cell holds it** (see
  [The tile under the pointer](tile-positions.md#the-tile-under-the-pointer)), so the ground between two discs is the
  territory too. Picked by its disc alone, a moving mouse fell in a gap every few moves, and the card closed and opened
  again.
- **The gestures and the card are the tile card's**: a second `TilePeek`, keyed by landmass so a mouse moving inside one
  territory keeps its rest, and the same `PointerCard`. Both peeks see every pointer event; the orbit decides which one
  gets a spot.
- **It follows the territory while it is open**, read again every 500 ms, and renders only when something on it changed
  (`sameTerritory`).
