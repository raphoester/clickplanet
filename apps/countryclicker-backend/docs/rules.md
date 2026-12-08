# Rules

A new room reads the rules in force: one row, `default`, in `matches.rules`. Its migration inserts:

| Column | Default | Meaning |
|---|---|---|
| `seats` | 12 | seats a match has |
| `seats_per_nation` | 3 | so 4 nations |
| `match_length` | 10 minutes | from the start to the end |
| `countdown` | 60 seconds | from the room's opening to the start |
| `rematch_countdown` | 20 seconds | from a rematch's first press to its start |
| `clicks_per_second` | 4 | a guest's cap |
| `click_burst` | 8 | clicks a guest may make at once |
| `bot_difficulty` | normal | `easy` (1.6 s a click), `normal` (1 s), `hard` (0.6 s); also the share of neutral takes and how many targets a bot weighs for its bomb ([matches](matches.md#bots)) |
| `near_km` | 1500 | how far apart two capitals may be and still be near: the bots' nations, and the rooms Play prefers ([matches](matches.md#near)) |
| `capital_shields` | 32 | shields each capital starts with: Capital Siege's 50 on `siege-1`'s 27,259 tiles is 31.4 on `d100`'s 17,122, rounded up. At most 255 |
| `bomb_every` | 2 minutes | match time between two bombs for every seat |
| `bomb_rings` | 6 | a blast's radius, in rings of the board's spacing (about 130 tiles inland, ~600 km: the ground 3 rings covered on the old ~190 km board) |
| `bombs_held` | 1 | bombs a seat may hold (ClickPlanet's cap); 0 plays with no bombs |

Edit the row by hand on the box. A room reads the row as it opens, so a change applies to the next room, never to one
waiting or playing. A room's owner may then change its own length, seats, seats a nation and bot difficulty from a
fixed offer ([the owner's controls](matches.md#the-owners-controls)).

```sh
docker compose exec postgres psql -U clickplanet -d countryclicker \
  -c "UPDATE matches.rules SET bot_difficulty = 'hard', countdown = '45 seconds' WHERE name = 'default'"
```

The table refuses a seat count that is not a whole number of nations, or fewer than two nations, and a `near_km` of 0
or less.

Two knobs count tiles, and changed with the board (`small` to `d100`, 2026-12-08): `capital_shields` 10 to 32 (scaled
by the tile count) and `bomb_rings` 3 to 6 (the same ground at about half the spacing). A nation's land grows by about
3 tiles a second, so in the first minute it reaches about 750 km from its capital on `d100`: two nations 1,500 km apart
meet in about a minute. The click cap and the countdowns are as they were.
