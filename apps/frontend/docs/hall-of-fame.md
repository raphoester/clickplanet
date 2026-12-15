# The Hall of Fame

**The Hall of Fame is the one place that shows every season**, opened from the board. On a desktop it is a small gold
crown in the board's header: a full-width gold button shouted over the board. On a phone it is a navy button with a gold
trophy, for the same reason: the leader's card is the board's one loud thing.

- **An ended season's winner is every country first in its book's table**, ranked with the finale as the tiebreak:
  countries level on everything show side by side.
- **The seasons are the gamemaster's timeline** (`ended`, `current`, `next`): the running season leaves the "?" plaque
  at its end on the page's clock, and the timeline adds it to `ended` within a second.
- **Each of a season's slides fills when its own read lands**, and a number whose read is not there is left out. A
  season with no finale has no Final Battle slides.
- **A slide's rows and the unit over them share their columns** (`subgrid`), so a table's values and its unit
  ("Points") have one centre line, as on the board ([Season standings](season-standings.md)); the unit in the slide's
  title sat 13px off it; a figure and its name in "In numbers" are centred on one line. A value's
  digits sit on the row's centre line within 1px in en, ru, ar and ja.
- **The slide's arrows and dots stick to the sheet's foot**: a slide longer than the phone scrolled them off, and the
  last rows went under a fade with no way on.

## A season's map (`/archive`)

- **`/archive` is a page of its own, with no game, stream, click or sign-in**, opened from each ended season's plaque.
- **It plays the gamemaster's `GetSeasonReplay`**, built once after the next season's map reset (see the backend's
  [An ended season's replay](../../backend/docs/gamemaster.md#an-ended-seasons-replay)); before that it has no replay.
  It is the world's map: over an arena battle it stands still. No revert reaches an ended season, so the browser keeps
  it a day.
- **On a phone the date keeps its width and the slider gives it up**: the Arabic date is about 190 px, and a slider
  that kept its own width pushed the date over its neighbours.
- **The leaders share their columns** (`subgrid`): the ranks and the tiles each have one centre line.
- **A seek back costs a copy and a few frames**: `MapReel` keeps a copy of the owners every 32 frames.
- **Each era is drawn on its own board.** At a cut the map is cleared and drawn whole. Past a cut the globe is built
  again on the next board, in place: the archive cannot reload as the game does.
- **The heatmap lays each era's hits where they were made**, on the cells of the finest board, so the eras add up on
  one geographic grid. Its scale is the hottest 0.5%, so a few tiles fought over all season do not leave the rest dark.
