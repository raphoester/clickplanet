# The front, for a first visit

**A first visit opens on the player's own country and flies to its fight.** Before, a new player saw a slice of a
turning globe (often Asia on a phone), and a first tap from that far only flew down to a territory. Half of the
players who left in their first two minutes left after fewer than 30 clicks.

- **A first visit is an account that has taken fewer than 50 tiles** (`GUIDED_TAKES`), in a browser with no country
  stored (`app/frontGuide.ts`). `main.tsx` calls `enterFrontGuide` before the first render, before `useKeepCountry`
  stores a country: a browser with a country, or that refuses storage, is never guided. A fresh browser counts its
  own takes, and `decideFrontGuide` reads the account's (progression's `GetStats`, guests too); the higher count wins,
  so a second browser of a player who played is not guided. The read waits 4 s at most (`ACCOUNT_TAKES_WAIT_MS`);
  no answer, or a failed one, guides nothing. The globe and the page wait for that decision: nothing guided blinks on
  first. A page with no account yet has no takes to read and is guided. Sign-in has no reload, so a guided page
  reads the takes again for each account it comes to hold (`useFrontGuide`): a player who signs in to an account that
  played elsewhere loses the guide at once, and the browser's count is set done.
- **The camera opens on the whole globe and flies to the country** (`showFront`): the player saw a slice of land
  before, and not the planet to fight for. A touch ends the flight; a Discord ping's `?lat=&lon=&zoom=` wins over it;
  `prefers-reduced-motion` starts on the country.
- **Once every tile is read, it flies to the open front tile nearest the middle of the country.** Open is a tile one
  click takes: not the flag's, and no shield. A front of shields is a wall where no click changes anything: a reviewer
  once landed on Indonesia's, every tile a grey "1", and left after 2 clicks. When every front tile is shielded, it
  flies to the front nearest the middle. A flag that holds no tile flies to the open tile nearest the middle of its
  country. Not if the player took the globe first (`Pilot.cancel`).
- **A hand taps a tile there until the server accepts a first take** (`app/viewer/tapPointer.ts`). With no text: the
  owner allows no label that explains a rule. When the tile stops being open, the hand moves to the open tile nearest
  the middle of the screen.
  - **It is a DOM element, not the GPU layer**, placed each tick from the tile's projected point. The loop draws a frame
    only when something changed (see [Drawing only when something changed](render-on-demand.md)), and a press drawn on
    the GPU would draw one every frame for a minute. As CSS, the press runs on the compositor and
    `prefers-reduced-motion` stills it. It takes no pointer, so a press goes through it to the tile.
  - **The glove is a shape, never a ring.** On the globe red is a mission, white the front's ring, gold a fortify: a
    ring of any colour would name one of them.
- **The front is lit**: every tile the flag does not hold that touches one it holds (`domain/front.ts`), and while the
  reach plays the far end of each bridge from the flag's land (see [The reach](reach.md)). A white ring beats on each.
  It follows every change of owner, a ghost's included, and stays lit for the whole page, even once the 50 are taken.
- **The map fights back** while fewer than 7 play: see [Ghosts](ghosts.md).
- **Touching is a distance** (`domain/neighbours.ts`): the six around a tile are at most 0.0044 apart on the globe of
  radius 1, the next ring at least 0.0048, so two tiles touch within 0.0046. `neighbours.test.ts` checks the shipped
  map: no tile has more than six.
- **A guided visit prepares the index while the map loads.** `neighboursWorker.ts` takes a temporary copy of the
  positions and sends the index to the page as soon as it is ready. A bucket links tiles in ascending id order.
  The eight cells visited for a lookup have distinct buckets. The distance check rejects farther points sharing
  a bucket. Other visits build the index only on demand.
- **The first front is prepared one range at a time.** For each batch before the last, the page sends a byte
  per tile saying whether the player holds it. The worker returns that array and the candidate neighbours,
  including any in other ranges. `Front.follow` visits ranges in tile order, verifies membership against the
  current board and checks each candidate's owner. It computes late or stale ranges itself, including after a
  flag change or a live update. It never waits for the worker. Completing the load, needing the index early,
  putting the globe to sleep or disposing it stops the worker and releases its copies.
- **A live batch updates the front locally.** After a capture, every adjacent tile the player does not hold
  belongs to the front, including across a bridge. A loss can only remove an adjacent light. A second lookup
  is needed only for a previously lit neighbour with no known friendly tile in this batch. `front.test.ts`
  compares all combinations of holdings before and after a batch on a small map with a bridge.
- **The ring shares the fortify pulse's slot as bits**: 1 the gold ring, 2 the white one, 4 a mission's red ring, 8 a
  capital's crown (see [Missions](missions.md), [The capitals](capitals.md)). Only bits 1 and 2 beat, and they stop at
  their faintest a minute after the last input.

## Trying it in fake mode

Every tile starts French there, so a guided Bulgaria holds nothing. Clear the page's storage, reload, and run
`fakeBackend.takeLandmass(39, "bg", 120)` in the console: the front lights around most of Romania. To see the flight skip
shields, also run `for (const t of fakeBackend.fortresses.tilesOf(41)) fakeBackend.botShield(t, "fr")`, then switch HD
graphics in Settings: the globe is made again and flies to the open front in Dobruja.
