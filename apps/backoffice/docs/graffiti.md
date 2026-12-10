# Graffiti

`src/graffiti/`, under Moderation. **Each graffiti the [vandal squad](../../backend/docs/vandalsquad.md) flagged, drawn
for a person to judge before acting on its painter**: the squad reads by rules and odds, and is no eye.

- **An inbox, as the reports are** (see [Acting on a report](reports.md)). "Painter not banned" filters the list: a
  graffiti whose painter is banned is dealt with. **The squad keeps no verdict**, so a drawing judged none stays in All.
- **A graffiti has no id in the proto**: the address bar names it by its first flagging, its flag and its painter
  (`keyOf`), what the squad keeps when it sees it again.
- **Ban and Revert act on its painter, the player who painted it first**, not one who painted over it (see
  [Who painted it](../../backend/docs/vandalsquad.md#who-painted-it)).
- **Ban first, then revert**, or the painter paints again behind the revert. The revert runs its dry run first.
- **What is drawn is what the squad last saw, not the map now**: a drawing painted over or reverted is still drawn, and
  one older than the squad's hour is not seen again even while it stands. The globe link shows the map now.
- **Each graffiti is drawn on the board it names**: its tile ids are places on that board alone. A board the page does
  not carry fails alone, with a notice; the rest are drawn.
- **The squad off** (`unimplemented`) is said, not failed.

## How a drawing is drawn (`picture.ts`)

- **On the plane of the drawing's middle, north up and east right**, so north is up anywhere, a pole and the
  antimeridian included.
- **The frame's step is read at the board's spacing** (`scaleOf`), so a coarse board's lone tile is framed with the land
  around it too.
- **The tiles around it are found by one-degree bands**, built once a page load, not by reading every tile per drawing.
- **Each tile is its Voronoi cell, and a tile on the coast gets its missing sea neighbours where the lattice would put
  them**, since the map holds land alone: a drawing on the shore is drawn whole.
