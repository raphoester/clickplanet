# The globe

`src/app/viewer/globe.ts` makes the globe from ClickPlanet's parts, in the shared package `@clickplanet/globe`
([shared packages](../../../docs/packages.md)). It puts this game's own pieces over them: your capital's outline, the
boxes, the bomb's aim and the names of the seats that click.

## ClickPlanet's parts

- **The tiles** (`TileField`): a neutral tile shows its terrain, an owned tile its nation's flag. Zoomed out, the flags
  are painted over the land, as ClickPlanet's Split map: each landmass wears its leader's flag, and every other flag
  sits over its own ground (`FlagSlots`, `BorderField`). Zoomed in, from 5 to 8 px a tile, each tile wears its own
  flag (`flagPaint`), so two nations' colours never smear across one tile.
- **A landmass's leader** (`src/domain/landmassLeaders.ts`): the nation that holds the most of its tiles, the lower
  flag code on a tie. Each paint counts again, and only a landmass whose leader moved is drawn again.
- **No provinces**: this game's boards have none. The landmasses stand in for them, so no province line is drawn.
- **The hover**: the tile under the mouse lights up, picked once a frame. None while a bomb is armed.
- **The click glints** (`createClickGlints`): your click plays at once (`playOwnClick`), a hit when it strikes another
  nation's tile with shields (`strikes` in `match.ts`). Another seat's take plays as the stream tells it (`played`).
- **The shields**: a tile with shields wears ClickPlanet's badge with its count. The badge counts to 10, and grows by
  tens past it. Zoomed out, it fades with the tiles under the painted flags.
- **The virus**: an infected tile wears ClickPlanet's virus look.
- **The border lines** (`createBorderLines`): ClickPlanet's lines from the board's `borderLines-*.bin`, with their
  coarse sets zoomed out.
- **The bridges** (`createBridgeArcs`): the board's sea lanes, drawn as ClickPlanet's dotted arcs. They are always on,
  since every match here crosses them, as ClickPlanet's reach rule does.
- **The zoom**: ClickPlanet's range, from `MIN_ZOOM` (0.5) to `maxZoomOf` the board's scale. A match starts at 1.2.
- **The scene**: ClickPlanet's scene at its sharp graphics (`?graphics=` works as on ClickPlanet), with its pixel ratio
  cap. No stars. The frame loop draws each frame.

## Your capital

Its tile wears a gold outline, 3 px with a 1 px ink edge, drawn by the territory shader under the shield badge, so
the count stays readable: `yours(capital)` sets the `outlinedCell` uniform (`cellOf` gives the cell, `NO_CELL` none).
The page sets it from the room on, and drops it on the result.

## The seats' names

When another seat takes a tile, its name shows over the tile (`seatPlates.ts`): 1.6 s, then it fades in 0.6 s. A
bot's name has "bot" after it, in the muted colour, so a player and a bot are told apart. Each seat has one name on
the globe: its next click moves it. Your own clicks show none. The name comes from `TileTaken.seat`, and from the
clicked tile of a spread or an enclosure. A name behind the globe is hidden.

## The bomb's aim

`arm(aim)` arms the globe with the blast's radius in arc (`bomb_radius` on the state), the bomb's range in steps
(`loot.bomb_range`), your nation and the owners; `arm(undefined)` puts it away. Armed, the canvas has `globe-armed` (a
crosshair), a click takes no tile, and the aim ring follows the tile under the pointer: gold when the tile is within
range of your land, red (ClickPlanet's target red) when not, as the server counts it. A hold of 0.7 s on a tile, moving
less than 6 px, fills the ring and drops the bomb there (`onBombDropped`), as on ClickPlanet; the release after it is
no click. As on ClickPlanet, a tap drops nothing, only a trusted primary press starts the hold, and a `pointercancel`
(iOS taking the finger) ends it like a release.

The range walks the page's tile graph (`src/domain/tileGraph.ts`): the lattice's neighbours of each tile's points,
joined into tiles, plus the board's bridges, the same touches as the backend's `ground.Touching` (96,452 on `d100`,
checked by its test).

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
