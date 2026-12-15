# The season

**The season and its days are the gamemaster's; scoring only counts points**, by the ids the gamemaster names (the
season's `bookId`, the rounds' `roundId`). The page reads them from the gamemaster's stream (see
[Battles](battle.md#reading-what-plays)), so an end the operator moves reaches the page within a second. Today's end is
the gamemaster's (`Timeline.today.ends_at`): the page never computes the cutoff. A server without the gamemaster reads
as no season.

## The chip

- **The chip turns between its countdowns**: today's cutoff, because the day is what scores; the next battle while one
  is to come; and the season's end. **A face is a label and its time together**, so a look never shows one countdown's
  time under another's label. A pointer or focus on the chip stops the turns.
- **A screen reader gets the chip's name, with every countdown in full**: the turning faces are hidden from it, and are
  not a live region.
- **All faces sit in one grid cell, and the desktop chip has a fixed width.** Luckiest Guy has no equal-width digits,
  so a chip as wide as its text moved every second, and wrapped the dropdown's rows again with it.
- **A countdown starts at its first unit that is not zero, and pads only the units after it**: "28s", "3m 09s",
  "1h 00m 05s". "00m 28s" read as a broken clock. A box that centres a countdown in Luckiest Guy keeps the widest width
  its line had while the line keeps its form (`battle/steadyWidth.ts`), or it moves every second.
- **While a battle plays, the chip is the battle's; after the season, the champion's**, until a newer season is
  current. On a phone the champion's chip is the trophy and the flag alone, so a long name never squeezes the player's
  own country out of the status bar.
- **The champion is every country ranked 1st**, so countries level on everything win together.
- **The desktop chip writes its bottom edge on `:root` as `--status-bottom`**, and on a phone the status bar does: the
  quiz and the bomb news sit under it.

## What the chip opens

- **The chip's details are the one place the UI explains the rules, and only when asked.** They say only what is
  decided: a day's points, the trophy, the titles ("signed-in", since a guest gets none). What a battle is worth is
  the schedule's: the next battle's details and the battle chip say it in the operator's words.
- **The Final Battle's details, and the home page's Final Battle panel, say only the schedule's facts and what is
  always true of a finale** (nothing scores after it, and it crowns the champion), so no battle is promised. They show
  only while the schedule lists the finale.

A current supporter pin can be tried from the details on either screen size. Only a discoverable item matching
the season number or its `season-N` book gets a link. The pin is separate from the titles earned by playing.

## The home page

- **The home page imports no CSS**: a stylesheet shared with `play.html` becomes its own file, linked before
  `play-*.css`, and moves the game's cascade. The styles it needs are copied into its `<style>`.
- **Its text stays in `index.html`, and its modules only write the numbers.** The season's and the next battle's parts
  stay hidden until the stream names them.

## The day's reveal

- **A day's reveal plays from the gamemaster's debrief**: the stream carries the last moment scoring scored (a day, a
  battle or a season), in the game's words and with its ids, and the page reads the numbers from scoring by those ids.
- **It plays for a round that ended less than 6 hours before the page opened, or that closes while the page is open,
  once per account.** Each screen's key is a `round` [guide](guides.md) mark. A battle's debrief and a season's
  results of one Final Battle share their keys, so nothing plays twice.
- **The season's results are the reveal's table and champion, with no podium**, after the Final Battle's debrief (see
  [Battles](battle.md#the-debrief)). A season that ends with a day still plays the podium.
- **Nothing closes it before it settled**: a player spamming the globe would close it unseen (the title unlock's rule).
- **It takes its turn in the announcements queue** (see [Battles](battle.md#the-announcements-queue)). A battle's start
  waits for the day it ended, so the day plays first.
