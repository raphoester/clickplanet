# What a bomb does

A box or a right answer hands the bomb over through planet's `InternalService/GrantCharges` (the offers', see
[The offers](bonuses.md)), which runs `Charges.Grant(holder, KindBomb)`, and
the client draws its aiming ring at `GetChargeRules.blast_radius`, the width of
what it will clear. `DropBomb` spends it through `drop_bomb_usecase` with `Charges.Spend(holder, Held.AfterBomb)`.

**The client names a point, never a tile.** The sea has no tiles, and whether an
aim is on land is the server's call: `Geography.Nearest` finds the closest tile,
and an aim further than one tile spacing from it is **in the sea**. There the bomb
raises a wave (below), or splashes: the bomb is spent, nothing is cleared, and the
blast is still broadcast with tile 0 so every screen draws a splash. A bad aim far
from any coast costs the bomb.

On land the tiles are `Geography.Within(centre, radius)`: every tile within
`radius` of arc of the tile hit — a true circle, ~230 tiles inland, found by a
straight scan (~0.5ms, once per bomb). The radius is the rule set's `charges.bomb.rings` × `Geography.Spacing()`, read at each drop (`charges.Bombing`, whose `Blast` decides land or sea),
the mean arc between touching tiles measured at boot (0.0040 rad on the
260,503-tile map, so 0.032), rather than a number in the config that could drift
from the map; the same radius goes to clients, so the ring they draw is the clear.

**It is not `Disc`, deliberately.** Rings of neighbours on a honeycomb make a
hexagon, which showed in production as a hexagonal crater inside a round ring —
and a walk over neighbours stops at water, so an island just offshore survived a
bomb that visibly covered it. A circle has neither problem.

**A bomb hits a shielded tile like a click.** `inmemory_tile_storage.Clear` takes
one shield from each shielded tile in the blast, whoever's it is, and clears the
rest, under one lock: a shielded tile keeps its flag, is not in `cleared_tile_ids`,
and is listed in `struck` with the shields it kept (`Blast.Struck`, `Blast.Left`), so a
client sets its shields at impact. See [Shields](shields.md). **It takes off every mine it hits, with no blast**, a
struck tile's too: the counter to a mine (see [The mine](mine.md)). **And every trap**, with no spring: the counter to a
trap (see [The trap](trap.md)).

**No bomb while the rules in force hold `charges.bomb.off`** (Capital Siege slice 4; a knob of its own, on any map,
2026-11-10). `Bombing.Refuses` answers `ErrBombsOff`, and `drop_bomb_usecase` asks it first, before the country, the
aim and the spend: the bomb stays held, and the drop is `FailedPrecondition` with a `planet.v1.BombRefusal` detail. A
drop has no throttle, so no token is spent either. **A grant keeps no bomb while it is off** (`Rules.Off`, in
`Held.Granted`), a box's, a quiz's or an operator's alike, and the bombs held are kept until a set plays bombs again.
The page learns it from `GetChargeRules.bombs_off` and hides the bomb. The bonuses' set should weigh bombs 0 while its
planet set turns them off, or a box drawn a bomb pays nothing ([The bonuses](bonuses.md#what-it-asks-of-planet-in-planets-words)).
Until 2026-11-11 the offers read `bomb.off` themselves (`Rules.Offered`); until 2026-11-16 planet's `GetRoom` told the
bonuses module no hand had room for one, so none was drawn, and an operator's grant still landed.

**A hand holds `charges.bomb.held` bombs** (1 in `default`), each dropped alone: `Held.AfterBomb` takes one. Until
2026-11-16 a bomb was held or not, and a second grant replaced the first.

`drop_bomb_usecase` checks the country and the target **before** taking the bomb, so a
malformed request does not cost one. The drop does not move the schedule: the next
box was already due a window after the claim.

**The blast is one event, and it rides the tile feed.** `inmemory_tile_storage.Clear`
empties the tiles under one lock and publishes a single `clicks.Change{Blast}`
on the same channel as the `clicks.Change{Update}` every `Set` sends. Two
reasons it is not one `TileUpdate` per tile:

- **Order.** A notice travels on a channel of its own (planet's `notices`), and two channels
  merged by a `select` have no order between them. A tile retaken a moment after
  the blast could then reach a client *before* the blast and be blanked by it,
  with nothing to repair it until a reload. On one channel it cannot.
- **Timing.** The client holds the clear back until its drawing of the bomb hits
  the ground, which it can only do with the whole clear in one message. 217
  updates in a burst would also overflow a slow subscriber's buffer.

`DropBomb` is session-gated like `Click` — it writes the map.
It is not throttled: holding a bomb the server granted is the gate.
**Every bomb that went off is told to the other modules** as `planet.v1.BombLanded`,
by the ledger relay once the ledger flushed it, and the chat announces it — see
[Announcements](chat.md#announcements).
**And the ledger keeps it**: the drop clears through `ledger.Recording`, so every
bomb that went off is one event in `planet.ledger_events`, with the flag each tile
it cleared wore, and the flag and the shields each tile it struck kept (`Blast.StruckOwners`, from 2026-10-29: a bomb
before has no owner on its strikes), its strikes told as one `planet.v1.ShieldsStruck` — see [Manual bans](admin.md#manual-bans-findplayers-topplayers-banplayer-unbanplayer-revertplayer-inspectplayer).
**The ban applies**: `refusal_drop_bomb` refuses a refused caller's drop before the
bomb is spent, with the same `BanRefusal` as a click (see [A ban is told](antibot.md#a-ban-is-told)),
so the bomb stays in hand. It sits inside the count so the counter can label it.
`prom_drop_bomb` counts `bonus_bombs_dropped_total{outcome=land|sea|caller_refused|refused}` (bombs off is `refused`)
and `bonus_bomb_tiles_cleared_total`.

## A bomb at sea raises a wave

The owner's design of 2026-11-30 (the page: https://claude.ai/artifact/Sdn9oRrNggi3boSsdZmLfz). The same bomb charge;
over the sea its blast is a wave instead of a splash. **Dormant**: `default` holds `charges.bomb.tsunami.off` until the
page draws the wave.

- **The water fills the sea** joined to the point within `charges.bomb.tsunami.rings` (16) tile spacings, 209 km on
  `earth-2`. It never crosses land: a coast behind a cape stays dry, and a bomb in a lake floods only that lake's shores.
- **Each tile next to that sea gets a power**: `ceil(depth × (1 − d / reach))`, with `depth` 4 and `d` the tile's arc
  from the point. So 4, 3, 2 or 1 by quarter of the reach.
- **Each tile the water floods costs 1.** Its neighbours get the power less 1.
- **Shields are dams.** Each shield the water meets takes 1 power and loses 1 charge. A tile with as many shields as
  the power, or more, stops the water. With fewer, the water goes on behind it with `power − 1 − shields`. The tile
  keeps its flag, even with 0 shields left. Only that water loses power: water that reaches a tile another way keeps
  its own. Each tile is met once, by the strongest water that reaches it.
- **The cap is `.bombs` bombs' work** (2): `.bombs × π × rings² × 2/√3` tiles at `charges.bomb.rings`, so 116 at 4
  rings. Each tile flooded and each shield charge struck counts 1, a tile nobody held too, as a land bomb's 58 counts
  them. The water reaches a tile at its sea arc / 9 spacings a second, plus 0.22 s for each step inland (the page's
  timing). The first hits up to the cap are kept; the rest stay dry.
- **Mines and traps** on every tile the water reaches are taken off with no blast, as a bomb does.
- **No coast in reach**, or `.off`: a splash, and the bomb is spent.

**Where each part is.** `charges.Bombing.Blast` decides: past one spacing from the nearest tile, with no `.off` and the
nearest tile inside the reach, it asks the board for the coast (`clicks.Played.Coast`) and builds a `clicks.Wave` (its
reach, rings, depth, cap and coast). The flood reads the shields, so it runs under the tiles lock in
`inmemory_tile_storage.Clear`: `clicks.Wave.Flood` is the rule, pure and tested in the `clicks` root. A wave strikes as
many charges on one tile as its water broke there (`clicks.WaveHit.Struck`, `Blast.Broke`), so the ledger tells one
strike for each (`ShieldsStruck`), a revert gives back each one, and the history rewinds each one.

**The sea walk.** `clicks.Geography` knows the land tiles alone. The board adapter (`embedded_board`'s `sea`) walks the
lattice from the point: from the nearest tile, a step to a closer lattice point until none is closer, then the sea
points within the reach, across the faces of the icosahedron. It keeps the lattice point of each tile (4 bytes a tile,
8 on a board in three's order) and no table of the sea's points. About 600 sea points a wave.

**Measured on `earth-2`** (`TestAWaveOnEarth2FloodsAboutOneAndAHalfBombsAndShieldsDamIt`, 600 sea aims 2 to 6 spacings
from the nearest tile, drawn evenly over the sphere): with no shields, a median of 88 tiles flooded (the page: 87), 20%
of the waves at the cap (the page: 24%); with a shield on a quarter of the tiles, 62 flooded and 21 charges struck (the
page: 62 + 21).

**On the wire and in the ledger.** The same `bomb` kind with tile 0, as a sea bomb is. Its payload keeps the wave:
`reach`, `depth` and every tile the water reached with its time and the charges it struck there (`hits`), a tile nobody
held too. `BombDropped.wave` carries the reach, the depth and those tiles with `after_ms`; its `cleared_tile_ids` and
`struck` come in the order the water reached them. `GetChargeRules` answers `waves_off`, `wave_reach` (radians) and
`wave_depth`, for the aim. `BombLanded.grounds` names the grounds the water reached, by tiles, most first: the chat's
bomb line keeps them (`grounds` in its payload). `prom_drop_bomb` counts a wave as `outcome=wave`. A sea bomb already
counts as a bomb dropped for the missions.
