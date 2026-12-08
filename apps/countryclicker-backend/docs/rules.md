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

There is no owner control yet: edit the row by hand on the box. A room reads the row as it opens, so a change applies to
the next room, never to one waiting or playing.

```sh
docker compose exec postgres psql -U clickplanet -d countryclicker \
  -c "UPDATE matches.rules SET bot_difficulty = 'hard', countdown = '45 seconds' WHERE name = 'default'"
```

The table refuses a seat count that is not a whole number of nations, or fewer than two nations.
