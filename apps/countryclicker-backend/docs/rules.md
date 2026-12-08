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
| `bot_difficulty` | normal | `easy` (1.6 s a click), `normal` (1 s), `hard` (0.6 s) |
| `near_km` | 1500 | how far apart two capitals may be and still be near: the bots' nations, and the rooms Play prefers ([matches](matches.md#near)) |

There is no owner control yet: edit the row by hand on the box. A room reads the row as it opens, so a change applies to
the next room, never to one waiting or playing.

```sh
docker compose exec postgres psql -U clickplanet -d countryclicker \
  -c "UPDATE matches.rules SET bot_difficulty = 'hard', countdown = '45 seconds' WHERE name = 'default'"
```

The table refuses a seat count that is not a whole number of nations, or fewer than two nations, and a `near_km` of 0
or less.

No knob counts tiles, so none changed with the board (`small` to `d100`, 2026-12-08). A nation's land grows by about
3 tiles a second, so in the first minute it reaches about 750 km from its capital on `d100`: two nations 1,500 km apart
meet in about a minute. The click cap and the countdowns are as they were.
