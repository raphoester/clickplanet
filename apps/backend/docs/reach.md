# The reach: a take only next to the flag's land or across a bridge from it

A rule knob (`clicks.ReachPart`): while the rules in force hold `reach`, a take of a flag lands only on a tile next to
its land, or at the far end of a bridge from it. It is off in `default`. Capital Siege plays it on its fresh map, and
any set may play it on the world's map.

- **Bridges, not the waters.** When a take could cross any water where the flag held a coast, the ocean was one body: a
  flag on any coast reached every coast on Earth, and 130 of the 239 capitals were in reach of every flag from the
  start. A distance on the water was refused too: a player cannot see kilometres, and Hawaii fell out of any range that
  kept Dublin safe.
- **The bridges are the map's** (`/map`'s `bridges-<hash>.json`, see [`/map/README.md`](../../../map/README.md#capitals-and-bridges)):
  every island group has two ways in at least, so no single bridge holds any land to the rest. Each end is one coast
  tile, so a flag that holds and shields the end of a bridge holds the crossing.
- **A click out of reach is refused before the throttle** (`reach_click`), as `allegiance_click` is, so it spends no
  token. It answers `FailedPrecondition` with a `ReachRefusal` detail, and the antibot hears an attempt, not inspected.
- **A spreading click is checked like any click: its tile must be in reach.** Letting it in when any tile of its disc
  was in reach was tried and taken back as confusing ([Spread](charges.md#spread)).
- **A spread's disc is a walk on the land and never crosses a bridge.** Once the tile clicked is the flag's, it takes
  its whole disc; when a shield kept that tile, only the tiles of its disc in reach (`Reach.Around`).
- **An enclosure needs no check**: its pocket is walled by the flag's own tiles alone ([Enclose](charges.md#enclose)). **A bomb
  takes no tile for the bomber**, so the reach does not touch it.
- **The page learns it from `GetChargeRules.reach`** (the frontend's [The reach](../../frontend/docs/reach.md)).
