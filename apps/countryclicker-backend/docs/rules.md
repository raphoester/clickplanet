# Rules

A new room reads the rules in force: one row, `default`, in `matches.rules`. Its migration inserts:

| Column | Default | Meaning |
|---|---|---|
| `seats` | 12 | seats a match has |
| `seats_per_nation` | 3 | so 4 nations |
| `match_length` | 10 minutes | from the start to the end |
| `countdown` | 60 seconds | from the room's opening to the start |
| `rematch_countdown` | 20 seconds | from a rematch's first press to its start |
| `clicks_per_second` | 2 | the clicks a nation refills a second, split evenly between its seats ([the click quota](matches.md#the-click-quota)) |
| `click_burst` | 45 | the clicks a seat holds at most; a nation opens with one stock, split between its seats |
| `enemy_click_cost` | 2 | the clicks a click on another nation's tile spends; one on any other tile |
| `bot_difficulty` | normal | `easy`, `normal` or `hard`: the plan a bot scores its moves by, and how it saves its clicks ([matches](matches.md#bots)) |
| `near_km` | 1500 | how far apart two capitals may be and still be near: the bots' nations, and the rooms Play prefers ([matches](matches.md#near)) |
| `capitals_apart` | 6 | the fewest steps between the capital of a nation the draw adds and every other capital in the room; 2 is two capitals that do not touch ([matches](matches.md#capitals-apart)) |
| `knock_out` | blank | where a knocked-out nation's land goes: `blank` (ClickPlanet's rule) or `taker`, the nation that took its capital ([matches](matches.md#war)) |

Edit the row by hand on the box. A room opens with the last valid rules the server read, and the server reads the row
at most every 5 s ([matches](matches.md#the-room)): a change applies to the next room within 5 s, never to one waiting
or playing, and a row that is not playable is logged and changes nothing. A room's owner may then change its own length, seats, seats a nation, bot difficulty, map size
and knock-out from a fixed offer ([the owner's controls](matches.md#the-owners-controls)).
`20261217100000_knock_out` added `knock_out` to the table and to each room's `rooms` row, `blank` for both.
`20261221100000_capitals_apart` added `capitals_apart` the same way, 6 for both.

```sh
docker compose exec postgres psql -U clickplanet -d countryclicker \
  -c "UPDATE matches.rules SET bot_difficulty = 'hard', countdown = '45 seconds' WHERE name = 'default'"
```

The table refuses a seat count that is not a whole number of nations, or fewer than two nations, a `near_km` of 0
or less, and a `capitals_apart` under 2.

A capital's shields count tiles, so the board computes them, not the table ([map sizes](matches.md#map-sizes)):
`20261215100000_map_sizes` dropped `capital_shields` (32, `d100`'s value) and the km-scaled `bomb_rings`. A room keeps
its own shields in its `rooms` row. The loot's knobs count tiles too, but stay in the table: the owner wants them the
same on every board, so a bomb clears 19 to 23 tiles within 5 steps on a tiny map as on a huge one. A nation's land grows by
about 3 tiles a second, so in the first minute it reaches about 750 km from its capital on `d100`: two nations 1,500 km apart
meet in about a minute (measured before the click quota; a nation of 3 now refills 2 clicks a second). The countdowns are as they were.

## Loot

The boxes and the six charges ([matches](matches.md#loot)), in tiles and lattice steps, so they mean the same on any
board. `20261215110000_loot` added them, brought `bomb_rings` back in rings of tiles, and dropped `bomb_every`: a bomb
comes from a box now. `20261218100000_shields` added the shield, `20261220100000_refill` the refill.

| Column | Default | Meaning |
|---|---|---|
| `box_every` | 5 seconds | match time between two box drops |
| `boxes_max` | 8 | boxes on the map at most; 0 plays with no loot |
| `box_front_share` | 0.75 | share of drops near a front, while there is one |
| `box_refill`, `box_spread`, `box_enclose`, `box_virus`, `box_bomb`, `box_shield` | 2, 3, 2, 1, 1, 3 | the weights of a box's kind |
| `refill_held` | 1 | refills a seat holds at most (ClickPlanet's cap); a box holds one |
| `spread_held` | 8 | spread clicks a seat holds at most |
| `spread_per_box` | 4 | spread clicks a box holds at most (1 to 4) |
| `spread_rings` | 1 | rings a spread click takes around its tile (1 to 3) |
| `enclose_held` | 3 | enclosures a seat holds at most |
| `enclose_per_box` | 3 | enclosures a box holds at most (1 to 3) |
| `enclose_max_tiles` | 30 | the largest pocket an enclosure fills |
| `virus_held` | 1 | viruses a seat holds at most |
| `virus_every` | 10 seconds | match time between two spreads of a virus (ClickPlanet: 20 s) |
| `virus_infections` | 32 | tiles a virus infects in all, the first counted |
| `bombs_held` | 1 | bombs a seat holds at most (ClickPlanet's cap) |
| `bomb_range` | 5 | lattice steps from the bomber's land a bomb may hit |
| `bomb_rings` | 2 | a blast's radius in rings (1 to 3): the circle of `bomb_rings + 0.5` mean spacings, 19 to 23 tiles inland at 2, land across water included ([the bomb](matches.md#loot)) |
| `shield_held` | 15 | shields a seat holds at most |
| `shield_per_box` | 5 | shields a box holds at most (1 to 5) |
| `shield_per_tile` | 5 | shields a placement leaves on a tile at most (1 to 255) |

A room keeps its loot rules in `matches.room_loot`, read as it opened.

### Why this refill

ClickPlanet's refill is its commonest box (weight 5, the largest) and a seat holds one. Here a refill is 45 clicks, 22 seconds of a
whole nation's refill, so the weight was measured, not copied
([the refill, measured](matches.md#the-click-quota)): at no weight does the front freeze again, but from 3 up the
nation ahead wins more often. `box_refill` 2 is 2 boxes of 12; `refill_held` 1 is ClickPlanet's, so a seat cannot
bank two stocks for one push.

### Why these shields

ClickPlanet's shield is `charges.shield`: a stack of 30, 10 on a tile at most, 5 to 20 in a box, 4 of 15 in its box
weights. Its numbers live on a world of days and a click every 5 s; a match here is ten minutes of 2 clicks a second for a nation.
Each value keeps one of ClickPlanet's ratios:

- **`box_shield` 3**, so 3 of 10 boxes: ClickPlanet's shield is 4 of 15 (27%) of its boxes, and 3 is the nearest
  whole weight beside the others (3, 2, 1, 1).
- **`shield_per_tile` 5**: on Capital Siege a tile's cap is a fifth of a capital's shields (10 of 50). A fifth of
  `d100`'s 32 is 6.4; 5 stays under the capital of every board (14 on `d150`), so a capital always outweighs a placed
  tile. 5 shields on another nation's tile cost 10 clicks, 5 seconds of a nation's refill: shields slow a front,
  never freeze it.
- **`shield_held` 15**: three tiles at the cap, as ClickPlanet's 30 is three tiles at its 10.
- **`shield_per_box` 5**: a box fills one tile at the cap at most, as the other boxes hold a handful (4 spreads, 3
  enclosures). A box drops every 5 s while fewer than 8 lie on the map, at most 120 in a match, some 10 a seat in a
  full room: about 3 of them shields, 9 shields a match, under the stack.
