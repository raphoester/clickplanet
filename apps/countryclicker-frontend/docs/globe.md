# The globe

**The globe is ClickPlanet's, from `packages/globe`, never written again here** ([shared
packages](../../../docs/packages.md)). `src/app/viewer/globe.ts` puts this game's own pieces over it: your capital's
outline, the boxes on their tiles, the bomb's range, and the seats' names. A fix to a shared part reaches both games.

## ClickPlanet's parts

- **Zoomed in, each tile wears its own flag**, so two nations' colours never smear across one tile. Zoomed out, the
  flags are painted over the land, as ClickPlanet's Split map: each landmass wears its leader's flag (the most tiles,
  the lower flag code on a tie).
- **No provinces**: this game's boards have none, and the landmasses stand in for them.
- **The bridges lie on the sea, not in ClickPlanet's arch.** The boards keep ClickPlanet's long lanes (up to 14,272 km),
  and an arch rises with its length, so from far out the lanes over the oceans looped past the globe's edge. They are
  always drawn: every match crosses them.
- **The scene is ClickPlanet's at its sharp graphics**, with no stars and its pixel-ratio cap, read again on each
  resize.
- **A click is the browser's `click` event**, trusted only, never the end of a drag (`ClickOrDrag`), at the place the
  press lifted.
- **The frame loop is ClickPlanet's**: it draws only when something changed (see ClickPlanet's
  [Drawing only when something changed](../../frontend/docs/render-on-demand.md)). Everything that touches the scene
  from outside the loop calls `invalidate()`. A box in sight is paced like a glint, an infected tile is a pulse, a
  seat's name fades by the clock with no frame. Not taken: the idle spin.
- **The globe shares the match's immutable tile layers.** Only a pending blast or claim needs display copies.
  A claim takes precedence when both hold the same tile. A new version still confirms clicks in flight even when
  the owners have stayed the same.
- **`endStrayFingers` is called as ClickPlanet calls it** ([its doc](../../frontend/docs/stray-fingers.md)): iOS takes a
  finger for its swipe home and never ends it, and the next drag is read as a pinch that zooms out to the whole earth.

## Your capital

**Its tile wears ClickPlanet's gold under the shield badge**, so the count stays readable. Zoomed in it is a ring on the
tile's rim, where ClickPlanet draws a mission's ring, between 6% and 20% of the tile so a small tile keeps its flag: a
band inside the tile was mostly hidden under the flag. Zoomed out it is a band inside the cell's edge, drawn by the
territory shader. The two cross-fade with the painted flags.

## Your click, painted at once

Only a take creates a pending claim. A click on your own tile or on a shield plays its effects without holding
the tile. The next snapshot settles the pending tiles directly from `TileOwnership`.

**ClickPlanet's claim, from `packages/globe`, used by both games.** The globe keeps two layers: `served`, what the
server said, and `owners`, what shows, your clicks in flight included. `strike` paints, `rollback` undoes unless the
server spoke of the tile since, and once the truth reaches the version a take named, the tile shows the server's owner
whatever click is in flight. ClickPlanet's juice, buzz and sounds go with it. No setting turns the juice off: the page
has no settings. A local page plays no sound: see
[A local page is silent](../../frontend/docs/sound.md#a-local-page-is-silent).

## The seats' names

**Another seat's take shows its name over the tile**, on the plates ClickPlanet's player tags use (`clickPlates`). A
bot's name is in the muted text, so bots and players are told apart at a glance. Your own clicks show none. One name a
seat; no name covers another, so at a match's start, when the bots click side by side, the first names hold their
place.

## The bomb

- **The aim ring is ClickPlanet's**, gold within range of your land and red beyond, as the server counts it. The range
  walks the page's tile graph (`src/domain/tileGraph.ts`): the lattice's neighbours plus the board's bridges, the same
  touches as the backend's `ground.Touching`, checked by its test.
- **A hold of 0.7 s drops the bomb, never a tap**, as on ClickPlanet.
- **The clear waits for the explosion** (`src/domain/heldChanges.ts`): each tile the bomb cleared or struck shows what it
  showed until the impact. The match's state is the bomb's at once; only the globe waits. A tile the stream changes
  meanwhile wins at once. A hidden tab holds nothing: it draws no frames.
- **Every seat's bomb goes off**, with ClickPlanet's fall, flash, debris and sound; your own at full volume, another's
  at 0.45, and only your screen shakes.
- **The warm-up**: at load the globe compiles the scene and draws every flash, debris and ring once at zero opacity
  (`prime`), so the first bomb does not freeze the page.
- **No bomb at sea, and no edge pointer.** A bomb takes a tile and the boards have none on the sea, so ClickPlanet's
  splash and tsunami would need new rules. A bomb falls within 5 steps of the bomber's land, near the fronts, so the
  arrow to a blast off the screen is left out.

## A spread, an enclosure and a virus

- **Every seat's claim plays ClickPlanet's animation**, bots' too. Its sound plays for your own claim only: with many
  bots a sound for each would never stop.
- **The enclosure's wall is read off the map** (`src/domain/enclosureWall.ts`): the stream tells the tile clicked and
  the tiles filled, and no wall. So the wire did not change.
- **Each tile changes when the animation reaches it** (`HeldChanges`, as a bomb's clear). The match's state is the
  claim's at once; only the globe waits. Land the claim cut off goes blank at once.
- **The virus is ClickPlanet's goo**, held the same way. A tile cured bursts its goo, whatever cured it. A virus plays no
  sound: ClickPlanet's is not in the package.

## Boxes

**A box is ClickPlanet's bonus box, set on its tile.** ClickPlanet flies its box round the globe to one player; here a
box lies on a tile and the nation that takes the tile opens it, so the orbit and the offer are left out.

- **0.7 of a tile, never under 14 CSS px, never over 44 px**, so it fits its tile and stays seen and tapped zoomed out.
- **Drawn with no depth test**, hidden behind the globe by `isBehindGlobe`: a cube on the surface would sink half into
  the ground.
- **A tap on a box takes its tile**: a finger within 22 px of it (a 44 px target) clicks the box's tile.

## The stream opened again

`resumed()` lets go the tiles a bomb or a claim still held, and the boxes absent from the next marks go with no burst.
**A box that leaves the map in a hidden tab goes at once too**: a hidden tab draws no frame, so every burst waited for
the page to come back and played together, a pile of boxes nobody seemed to have taken.
