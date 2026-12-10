# Rules

**A new room reads the rules in force: one row, `default`, in `matches.rules`, edited by hand in SQL on the box.**
There is no call and no backoffice for it.

```sh
docker compose exec postgres psql -U clickplanet -d countryclicker \
  -c "UPDATE matches.rules SET bot_difficulty = 'hard', countdown = '45 seconds' WHERE name = 'default'"
```

- **A change applies to the next room within 5 s, never to a room that waits or plays.** The server reads the row at
  most every 5 s and keeps the last valid one; a row that is not playable is logged and changes nothing
  ([matches](matches.md#the-room)). A room keeps its own rules (its `rooms` row, and `room_loot` for the loot).
- **The table refuses what cannot play**: a seat count that is not a whole number of nations, fewer than two nations,
  a `near_km` of 0 or less, a `capitals_apart` under 2.
- **A room's owner may change its length, seats, seats a nation, bot difficulty, map size and knock-out**, from a fixed
  offer ([the owner's controls](matches.md#the-owners-controls)).
- **A capital's shields are not in the table**: they count tiles, so the board computes them
  ([map sizes](matches.md#map-sizes)).
- **The loot's knobs count tiles and lattice steps, and stay the same on every board** (the owner's call): a bomb
  clears 19 to 23 tiles within 5 steps on a tiny map as on a huge one.
- **`near_km` (1,500 km) was set when a nation's land reached about 750 km in its first minute on `d100`**, so two
  nations that far apart met in about a minute. That was before the click quota, and is not measured again.

## The click quota

**45 clicks a seat, 2 clicks a second a nation, 2 clicks on enemy land** (`click_burst`, `clicks_per_second`,
`enemy_click_cost`). Measured over 50 seeded matches a value, 4 nations of 3 normal bots on `d100`:

- **Against free clicks, the fronts move about twice as far for a quarter of the trades**, no nation falls in the first
  30 seconds, and the nation ahead at 30 seconds wins less often.
- **A refill of 2 keeps more nations between two neighbours alive** than 3 or 4.
- **An enemy cost of 2 is where hard beats normal most.** At 1 the trading stays.
- **30 / 2 / 2 reads as well or better, but the bots' tests in CI fail at it**: it is the next value to try, by a change
  of the row.
- **50 matches a value is a small sample**, and only `d100` was measured: the stock is the same on every board, and a
  capital's shields grow with the board.

## Why this refill

ClickPlanet's refill is its commonest box, and a seat holds one. Here a refill is 45 clicks, 22 seconds of a whole
nation's refill, so the weight was measured, not copied (200 seeded matches a weight): **at no weight does the front
freeze again, but from 3 up the nation ahead at 30 seconds wins more often** (36% at 5, against 25% with none).
`box_refill` 2 is 2 boxes of 12. `refill_held` 1 is ClickPlanet's, so a seat cannot bank two stocks for one push.

## Why these shields

ClickPlanet's shield numbers live on a world of days and a click every 5 s; a match here is ten minutes of 2 clicks a
second for a nation. Each value keeps one of ClickPlanet's ratios:

- **`box_shield` 3**, so 3 of 10 boxes: ClickPlanet's shield is 4 of 15 (27%) of its boxes.
- **`shield_per_tile` 5**: on Capital Siege a tile's cap is a fifth of a capital's shields (10 of 50). 5 stays under the
  capital of every board (14 on `d150`), so a capital always outweighs a placed tile. 5 shields on another nation's
  tile cost 10 clicks, 5 seconds of a nation's refill: shields slow a front, never freeze it.
- **`shield_held` 15**: three tiles at the cap, as ClickPlanet's 30 is three tiles at its 10.
- **`shield_per_box` 5**: a box fills one tile at the cap at most, as the other boxes hold a handful.
