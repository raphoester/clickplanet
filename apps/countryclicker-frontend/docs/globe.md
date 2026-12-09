# The globe

`src/app/viewer/globe.ts` makes the globe from ClickPlanet's parts, in the shared package `@clickplanet/globe`
([shared packages](../../../docs/packages.md)). It puts this game's own pieces over them: your capital's outline, the
boxes, the bomb's aim, the bomb going off, the spread and the enclosure, and the names of the seats that click.

## ClickPlanet's parts

- **The tiles** (`TileField`): a neutral tile shows its terrain, an owned tile its nation's flag. Zoomed out, the flags
  are painted over the land, as ClickPlanet's Split map: each landmass wears its leader's flag, and every other flag
  sits over its own ground (`FlagSlots`, `BorderField`). Zoomed in, from 5 to 8 px a tile, each tile wears its own
  flag (`flagPaint`), so two nations' colours never smear across one tile.
- **A landmass's leader** (`src/domain/landmassLeaders.ts`): the nation that holds the most of its tiles, the lower
  flag code on a tie. Each paint counts again, and only a landmass whose leader moved is drawn again.
- **No provinces**: this game's boards have none. The landmasses stand in for them, so no province line is drawn.
- **The hover**: the tile under the mouse lights up, picked once a frame. None while a bomb is armed.
- **The click glints** (`createClickGlints`): your click plays at once (`strike`), a hit when it strikes another
  nation's tile with shields. Another seat's take plays as the stream tells it (`played`).
  A shield placed glints steel (`shielded`, ClickPlanet's `playShielded`): yours as you tap, another seat's as the
  stream tells it.
- **The shields**: any tile with shields, a capital or a tile a seat shielded, wears ClickPlanet's badge with its count. The badge counts to 10, and grows by
  tens past it. Zoomed out, it fades with the tiles under the painted flags.
- **The virus**: an infected tile wears ClickPlanet's virus look.
- **The border lines** (`createBorderLines`): ClickPlanet's lines from the board's `borderLines-*.bin`, with their
  coarse sets zoomed out.
- **The bridges** (`createBridgeArcs`): the board's sea lanes, drawn as ClickPlanet's dots, always on, since every
  match here crosses them, as ClickPlanet's reach rule does. They lie on the sea (`ON_THE_SEA`), not in ClickPlanet's
  arch: the boards keep ClickPlanet's long lanes (the longest 14,272 km), and an arch rises with its length, up to 12%
  of the radius, so from far out the lanes over the oceans looped past the globe's edge. Zoomed out, a lane's dots run
  together into a thin line, as ClickPlanet's do.
- **The zoom**: ClickPlanet's range, from `MIN_ZOOM` (0.5) to `maxZoomOf` the board's scale. A match starts at 1.2.
- **The scene**: ClickPlanet's scene at its sharp graphics (`?graphics=` works as on ClickPlanet), with its pixel ratio
  cap. No stars. The frame loop draws each frame.

## Your capital

Its tile wears ClickPlanet's gold (`--gold`) under the shield badge, so the count stays readable:

- **Zoomed in**, a ring on the tile's rim, where ClickPlanet draws a mission's ring: 3 CSS px with a 1 px ink line
  inside it, drawn by the tiles' shader before the shield badge (`setOutlineMarks`, the tile's eighth mark). At least
  6% of the tile, at most 20%, so a small tile keeps its flag. The territory's band alone was mostly hidden under the
  tile's flag, about 1 px of it seen.
- **Zoomed out**, while the painted flags cover the tiles, a band inside the cell's edge, 3 px with a 1 px ink edge,
  drawn by the territory shader (`outlinedCell`, `cellOf` gives the cell, `NO_CELL` none). The two cross-fade with
  the painted flags.

`yours(capital)` sets both. The page sets it from the room on, and drops it on the result.

## Your click, painted at once

ClickPlanet's, moved to `packages/globe` and used by both games: nothing here is written again.

- **The claim** (`TileOwnership` in the package's `domain/tileOwnership.ts`): `strike` paints your flag on the tile
  (`applyOptimistic`) and gives the claim back, `rollback` undoes it unless the server spoke of the tile since. The
  globe keeps two layers: `served`, what the server said, and `owners`, what shows, your clicks in flight included.
  Each paint from the stream (`paint`) sets the tiles whose owner the server changed, and `told` names the tiles a
  take or a claim spoke of with its version: once the truth reaches that version, the tile shows the server's owner,
  whatever click is in flight on it. `toldAll`, on a state, does it for every click in flight.
- **What the page reads first** (`read`): ClickPlanet's `outcomeOf` (`domain/clickOutcome.ts`: taken, shielded,
  unchanged), and "far" for a tile that touches none of your flag's in what shows. A click on a shield paints nothing.
- **The juice** (`createClickJuice`, `clickJuice.css`): the flag's colours puff off the tile and the streak counts by
  the finger, in DOM over the canvas, with ClickPlanet's settings. The colours are read from the flag's region of the
  atlas (`pictureColours` of the package, `FLAG_REGIONS`). A refusal breaks the streak (`refuse`). No setting turns it
  off here: the page has none. Under `prefers-reduced-motion` it does nothing, as on ClickPlanet.
- **The buzz** (`createClickBuzz`): 9 ms a take on a phone, the shatter's pattern on a last shield.
- **The sounds** (`src/app/useSound.ts`, the package's `synths.ts`): ClickPlanet's `click`, a semitone higher each
  take of a streak (`streakPitch` of `domain/clickStreak.ts`), `bonusCaught` in its place on a box, `shatter` on a
  last shield, `refused` on a refusal. The gaps are ClickPlanet's: 35 ms, 0, 60 ms, 250 ms.

## The seats' names

When another seat takes a tile, its name shows over the tile (`seatPlates.ts`, on `@clickplanet/globe/clickPlates.ts`, the part ClickPlanet's player
tags use too): 1.6 s, then it fades in 0.6 s. A
bot's name is in the muted text (`--text-muted`), a player's in the text, so the two are told apart at a glance. Your
own clicks show none. The name comes from `TileTaken.seat`, and from the clicked tile of a spread or an enclosure.

- **One name a seat**: its next click moves it to the new tile.
- **No name covers another** (`shownPlates`): the names keep the order they came in, and a name that would come within
  2 px of one already shown stays hidden until that one fades. So at a match's start, when the bots click side by
  side, the first names hold their place. ClickPlanet's player tags follow the same rule; its rally pins may overlap.
- **A name behind the globe is hidden.** Names show at every zoom.

## The bomb's aim

`arm(aim)` arms the globe with the blast's radius in arc (`bomb_radius` on the state), the bomb's range in steps
(`loot.bomb_range`), your nation and the owners; `arm(undefined)` puts it away. Armed, the canvas has `globe-armed` (a
crosshair), a click takes no tile, and the aim ring follows the tile under the pointer: gold when the tile is within
range of your land, red (ClickPlanet's target red) when not, as the server counts it. The ring is ClickPlanet's own, the
one inside the package's `blasts.ts` (`setAim`, `setCharge`); `setInRange` is this game's one addition to it. A hold of 0.7 s on a tile, moving
less than 6 px, fills the ring and drops the bomb there (`onBombDropped`), as on ClickPlanet; the click that ends that
press is swallowed (`swallowClick`), as on ClickPlanet. As on ClickPlanet, a tap drops nothing, only a trusted primary press starts the hold, and a `pointercancel`
(iOS taking the finger) ends it like a release.

## A finger iOS never ended

`createGlobe` calls ClickPlanet's `endStrayFingers` (`packages/globe`, [its doc](../../frontend/docs/stray-fingers.md))
on the canvas. iOS takes a finger for its own gesture (the swipe back, the swipe home that puts the page away) and
never tells the page it ended; the controls then follow a finger that is gone, and the next drag is read as a pinch:
the view zooms out to the whole earth and stays wrong. The fingers past the count the touch events give are ended
with the `pointercancel` iOS owed, and all of them when the page is hidden. It is called as ClickPlanet calls it:
once the scene is made, before the controls listen, on the `AbortController` of the globe's life, which `dispose`
aborts with every other listener.

The range walks the page's tile graph (`src/domain/tileGraph.ts`): the lattice's neighbours of each tile's points,
joined into tiles, plus the board's bridges, the same touches as the backend's `ground.Touching` (96,452 on `d100`,
checked by its test).

## A bomb going off

Every seat's bomb, bots' and other players' too, goes off as ClickPlanet's does ([ClickPlanet's
bombs](../../frontend/docs/bombs.md)). The stream's `BombDropped` calls `bomb(blast, radius, own)` before the match is
painted with it: `radius` is the state's `bomb_radius`, `own` is the bomber's seat being yours. `src/app/viewer/bombs.ts`
puts ClickPlanet's pieces together:

- **The drawing**: the package's `createBlasts` on the bomb's tile: the red ring closing in while the bomb falls
  (`IMPACT_DELAY`, 0.8 s), then the flash, the 140 debris points and, in the tiles' shader, the shock that throws the
  tiles out and the scorch. Under `prefers-reduced-motion` no debris and no tile moves.
- **The sound**: ClickPlanet's bomb (`bomb` in the package's `synths.ts`): the whistle of the fall, then the blast at
  the impact. Your own bomb at full volume, another seat's at 0.45, as on ClickPlanet. ClickPlanet's player plays it
  (`src/app/useSound.ts`): silent until the first press or key, nothing in a hidden tab, none again within 150 ms. The
  page has no sound setting, so it always plays.
- **The clear waits for the explosion** (`src/domain/heldChanges.ts`): each tile the bomb cleared or struck shows what it
  showed until the impact, its owner, its shields and its virus. The match's state is the bomb's at once (the scores,
  your charges); only the globe waits. A tile the stream changes after the bomb wins it at once: a paint at a version
  from before the bomb updates what the tile shows meanwhile, one from after it where the tile is not as the bomb left
  it lets the tile go. At the impact the tiles show the match, and each struck tile plays ClickPlanet's hit. A hidden
  tab holds nothing: it draws no frames.
- **The shake**: your own screen shakes for 0.5 s from the impact, nobody else's; none under reduced motion.
- **The warm-up**: at load the globe compiles the scene (`renderer.compileAsync`), then draws every flash, debris and
  ring once at zero opacity (`prime`), so the first bomb does not freeze the page.

**No bomb at sea.** A bomb here is held on a tile and `DropBomb` takes a tile; the boards have no tile on the sea. So no
bomb falls at sea, and ClickPlanet's splash and tsunami never play: they would need new rules (an aim at a point, the
water's rule in the backend). **No edge pointer**: ClickPlanet's red arrow to a blast off the screen is left out; a bomb
falls within 5 steps of the bomber's land, near the fronts.

## A spread and an enclosure

Every seat's spread click and enclosure, bots' and other players' too, plays as ClickPlanet's does
([ClickPlanet's viewer](../../frontend/docs/viewer.md)). The stream's `TilesClaimed` of kind spread or enclose calls
`claim(claim, own)` before the match is painted with it. `src/app/viewer/claims.ts` puts ClickPlanet's pieces together,
from the shared package:

- **A spread** (`spreadEffect.ts`): a green burst on the tile clicked, a spark thrown onto each tile the spread
  reached, one after the other (the last lands 0.54 s in at most), and two green rings; 1.2 s in all.
- **An enclosure** (`enclosureEffect.ts`): the wall lights up in gold and meets at the closing tile (0.5 s), the inside
  pours in, nearest the closing tile first (0.5 to 0.95 s), and two gold rings run out; 2.6 s in all.
- **The wall is read off the map** (`src/domain/enclosureWall.ts`): the stream tells the tile clicked and the tiles
  filled, in the order they fill, and no wall. The wall is the closing tile and every tile of the claimer's nation that
  touches a filled tile, on the tile graph with no bridge. So the wire did not change.
- **Each tile changes when the animation reaches it** (`HeldChanges`, as a bomb's clear): a tile a spark flies to
  shows what it showed until the spark lands, a filled tile until its mark pops. The match's state is the claim's at
  once (the scores, the charges); only the globe waits, half a second for a spread, a second at most for an enclosure.
  A tile the stream changes again meanwhile shows that change at once. A tile a shield kept plays ClickPlanet's hit
  when its turn comes. The land the claim cut off goes blank at once, as a bomb's does. A hidden tab holds nothing and
  plays nothing.
- **The sound**: ClickPlanet's `spread` and `enclose` (the package's `synths.ts`), for your own claim only, as on
  ClickPlanet: with many bots a sound for each would never stop. None again within 60 ms and 200 ms.
- **Reduced motion**: ClickPlanet's calm look: no flash, no flight and no ring; the marks only.
- **Measured** (2026-12-09, headless Chrome, 390 x 844 at 3x, CPU slowed 4 times, 12 seats with hard bots and boxes
  every 0.5 s): 212 claims in 60 s, up to 24 playing at once, and the frame stayed at 16.7 ms (median and 99th
  percentile), the same as with none playing. ClickPlanet's caps hold here too: 32 spreads and 12 enclosures drawn at
  once, the oldest dropped.

**A virus is ClickPlanet's goo**, for every seat's (`virusSlime.ts`, in the package since 2026-12-09; [its
doc](../../frontend/docs/virus.md#the-goo)). `claim` takes a claim of kind `virus` with every tile the virus infects
and whether it ended. A tendril oozes from the virus's nearest tile onto each tile it takes, a bubble boils up out of
the tile it is used on, a tendril recoils from a shield, and each tile turns when the goo lands, `SLIME_IMPACT` (0.4 s)
after the event, held by `HeldChanges` as a spread's tiles are. A tile cured bursts its goo, whatever cured it (a
take, a bomb, the virus's end): `redraw` tells the goo each tile whose infected mark goes. A virus plays no sound here:
ClickPlanet's is not in the package.

## Drawing only when something changed

The loop is ClickPlanet's (`FrameLoop` and `frameRules.ts` in the package, [its
doc](../../frontend/docs/render-on-demand.md)): `drawsFrame` and `ticksOn` decide each tick, the loop sleeps and
ticks every 200 ms with nothing to draw, and an input anywhere on the page, the controls' `start` and `change`, and
`invalidate()` wake it. `invalidate()` is called by everything that touches the scene from outside the loop: `paint`,
`nations`, `marks`, `yours`, `arm`, `bomb`, `claim`, the glints, a flag's picture loaded, a resize, the hover.

- **What keeps it drawing**: the camera turning or flying (`lookAt`), a blast, the aim ring while a bomb is armed, a
  spread, an enclosure, the goo, the dropper's shake, a glint.
- **A box in sight turns for as long as it is there**: it is paced like a glint, 60 frames a second at most on a page
  in use and 20 a minute after the last input. A box behind the globe asks for nothing.
- **An infected tile is a pulse**, as on ClickPlanet: 20 frames a second, and none a minute after the last input.
- **A seat's name fades by the clock**: the loop ticks on for it and draws no frame of the globe.
- **Not taken**: the idle spin (this globe never turned by itself) and `data-unwatched` on `<html>` (the page's CSS
  has no rule for it yet).
- **Measured** 2026-12-09, headless Chrome at 390 × 844, 10 s each, counting the frames with a WebGL draw call: the
  lobby drew 60 frames a second before and 0 after; a match with two guests, no bot and no box in sight, 60 before and
  0 after. The loop's ticks fell from 60 a second to about 5.

**The pixel ratio** is ClickPlanet's `Sharpness`, read again on each resize (`renderer.setPixelRatio`), so a window
moved to another screen is sharp there.

**A click is the browser's `click` event**, as on ClickPlanet: trusted only, never the end of a drag (`ClickOrDrag`,
now in the package's `domain/`), at the place the press lifted. It was `pointerup`.

## The stream opened again

`resumed()` is for a match's stream that opens again after a gap (the page back from the background): the tiles a bomb
or a claim still held are let go (`HeldChanges.clear`), and the boxes absent from the marks told next go with no
burst (`tileBoxes.ts`'s `renew`). A box that leaves the map in a hidden tab goes at once too: a hidden tab draws no
frame, so every burst waited for the page to come back and played together, a pile of boxes nobody seemed to have taken.

## The globe did not load

`useGlobe` returns the globe and its status (`loading`, `ready`, `failed`), as ClickPlanet's. On `failed` the page
shows `GlobeFailed` ("The globe could not be loaded", Reload) in place of Play.

## Boxes

`marks(boxes, infected)` draws the boxes on the map (`tileBoxes.ts`) and marks the infected tiles.

**A box is ClickPlanet's bonus box**, from the shared package's `bonusBox.ts`, set on its tile: the cube with its six
faces (blue, green, two gold, two red, each with ClickPlanet's question mark and rivets), the halo that cycles gold,
red, blue and green (the package's `shaders/atmosphere`), the tumble, and the burst when the box leaves the map.
ClickPlanet flies its box round the globe and addresses it to one player; here a box lies on a tile and the nation
that takes the tile opens it, so the orbit, the flight's fade and the offer are left out.

- **Its size** (`boxTiles`): 0.7 of a tile, so it fits its tile; never under 14 CSS px, so it stays seen and tapped
  zoomed out; never over 44 px, as ClickPlanet caps its box on screen.
- **Drawn over the ground with no depth test**, the halo first and the cube over it, centred on its tile, and hidden
  behind the globe by `isBehindGlobe` (ClickPlanet's): a cube on the surface would sink half into the ground.
- **A tap on a box takes its tile** (`tileAt`): a press within the box (half its diagonal) or, by a finger, within
  22 px of it (a 44 px target) clicks the box's tile, the nearest box first; else the tile under the press. The server
  opens the box with the take, or with no take on your own land
  ([matches](../../countryclicker-backend/docs/matches.md#loot)).

## The camera

A press that moves less than 6 px (mouse) or 12 px (touch) is a click; `TilePicker` gives its tile. `lookAt` turns the
camera to a tile: on the home screen to the chosen flag's capital, in a match to yours.
