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
**A bomb is for the flag the caller holds**, whatever flag the page names (2026-12-08): `drop_bomb_usecase` asks the
allegiance book first, as a click does (see [Allegiance](allegiance.md)). Before, the server took the page's flag on
its word, and a page that held a stale flag announced the bomb under it ("Bahamas bombed Ukraine" for a French player).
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
nearest tile inside the reach, it asks the board for the sea in the reach (`clicks.Played.Sea`) and, with a coast in it,
builds a `clicks.Wave` (its reach, rings, depth, cap and coast). The flood reads the shields, so it runs under the tiles lock in
`inmemory_tile_storage.Clear`: `clicks.Wave.Flood` is the rule, pure and tested in the `clicks` root. A wave strikes as
many charges on one tile as its water broke there (`clicks.WaveHit.Struck`, `Blast.Broke`), so the ledger tells one
strike for each (`ShieldsStruck`), a revert gives back each one, and the history rewinds each one.

**The sea walk.** `clicks.Geography` knows the land tiles alone. The board adapter (`embedded_board`'s `sea`) walks the
lattice from the point: from the nearest tile, a step to a closer lattice point until none is closer, then the sea
points within the reach, across the faces of the icosahedron. It keeps the lattice point of each tile (4 bytes a tile,
8 on a board in three's order) and no table of the sea's points. About 700 sea points a wave on `earth-2`.

**Measured on `earth-2`** (`TestAWaveOnEarth2FloodsAboutOneAndAHalfBombsAndShieldsDamIt`, 600 sea aims 2 to 6 spacings
from the nearest tile, drawn evenly over the sphere): with no shields, a median of 88 tiles flooded (the page: 87), 20%
of the waves at the cap (the page: 24%); with a shield on a quarter of the tiles, 62 flooded and 21 charges struck (the
page: 62 + 21).

**On the wire and in the ledger.** The same `bomb` kind with tile 0, as a sea bomb is. Its payload keeps the wave:
`reach`, `depth` and every tile the water reached with its time and the charges it struck there (`hits`), a tile nobody
held too. `BombDropped.wave` carries the reach, the depth and those tiles with `after_ms`; its `cleared_tile_ids` and
`struck` come in the order the water reached them. `GetChargeRules` answers `waves_off`, `wave_reach` (radians) and
`wave_depth`, for the aim. `BombLanded.grounds` names the grounds the water reached, by tiles, most first: the chat's
tsunami line keeps them (`grounds` in its payload; a bomb line kept from before 2026-12-01 holds them itself). `prom_drop_bomb` counts a wave as `outcome=wave`. A sea bomb already
counts as a bomb dropped for the missions.

## The fish a bomb at sea fries

Players asked how many fish their bomb killed (2026-12-01). A bomb at sea counts them from real data, at the drop, and
the chat's line says it. A bomb on land fries none.

- **Which water.** The blast's, never the wave's (the owner, 2026-12-01: a tsunami frying fish makes no sense): the sea
  points inside the bomb's circle (`charges.bomb.rings`), joined to the point (`clicks.Sea.Within`), with or without a
  wave. A blast next to a coast has land in its circle, and counts only its sea. Each point stands for the board's area
  per lattice point, `√3/2 × (spacing × 6,371 km)²` (147.6 km² on `earth-2`).
- **How many fish a m².** The density of the point's 1° cell, in g C per m², × `wetGramsPerCarbonGram` (10: a gram of
  carbon is about 10 g of wet fish) ÷ `meanFishGrams` (ln 10⁶ ≈ 13.8 g). The mean is that of animals from 1 g to 1 t
  with as much biomass in each tenfold step of size, as size-spectrum models find: each step holds ten times fewer
  animals than the one below, the count of a mass m falls as 1/m², and the mean mass is ln 10⁶ / (1 − 10⁻⁶) g. Both are
  constants in `fish/biomass.go`; the rule is `fish.Biomass.Fish`.
- **Where.** `charges.Bombing.Blast` counts them where it decides the wave (`Blast.Fish`), from the sea the board gave it
  and the biomass planet embeds (`fish.Embedded`, read at the boot). The ledger keeps them in the bomb's payload
  (`fish`, absent for a bomb on land and for every bomb before), and the relay tells them on `BombLanded.fish`
  (`optional`). The chat's bomb line keeps them (`fish` in its payload) and names the dropper; a wave gets a line of its
  own after it, with no fish (see [Announcements](chat.md#announcements)). Progression adds them to the dropper's stats,
  the `Fish` title track's progress (see [Progression](progression.md#the-stats)). A later mission can hear them on
  `BombLanded` too.

**The data.** FishMIP (ISIMIP2a), the Cefas macroecological model (Jennings & Collingridge): `tcb`, the total consumer
biomass density in g C per m², a 1° grid each year from 1959 to 2004, forced by GFDL's reanalysis with no fishing. Under
CC BY 4.0, which asks for this credit: _FishMIP / ISIMIP2a, macroecological model (Cefas), CC BY 4.0_. The page
credits no data source yet: an open point. `make fish` downloads the 5.4 MB file and `cmd/fish` writes the grid planet
embeds (`internal/planet/internal/fish/biomass.bin`): the mean of the last 10 years of each cell, 180 rows from 90°N
and 360 columns from 180°W of little-endian float32s, 259,200 bytes. The model leaves out 26,689 of the 64,800 cells,
its land: each takes the value of the nearest cell it holds (by the arc between the centres), because a coast's sea
points, where waves hit, often fall in one.

**Measured.** The grid holds 1.2 quadrillion fish in the sea of the world. On `earth-2`
(`TestABombAtSeaOnEarth2FriesBillionsOfFish`, aims drawn evenly over the sphere): a bomb in open ocean (further than a
wave's reach from land) fries 1.7 to 148 billion fish, 14 billion at the median; one next to a coast (2 to 6 spacings
from it, where waves rise) 1.9 to 190 billion, 15 billion at the median: richer water, but land in part of its circle.
The design session measured 24 billion at the median in open ocean. The rule is the same: the ocean's median cell,
weighed by its area, holds 2.1 g C per m², 13 billion fish in a blast's circle, so the gap is in how the aims were drawn.
