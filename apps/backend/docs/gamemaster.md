# The gamemaster

The game's meta: which rule sets play together and when, and every moment of the game (seasons, days, battles) that
scoring counts.

For [seasonal moves](move-offer.md), the public query and command each read the plan anew. Gamemaster sends
Planet the active book, expected reset and expiring round times. It withholds a playable day while the previous
close or a reset is outstanding. Planet owns the cutoff rule and the account's decision.

A move command takes a shared lock before reading the plan. Each entry or season edit, including a finale
change or an arena ending early, takes the exclusive side through persistence. It checks the current time
under that lock after any wait and lookups. A battle whose start passed while the edit waited cannot be
added retroactively. An edit already holding the lock refuses a move immediately.
A definitive answer from Planet releases the lock. A lost reply leaves the schedule protected until the five-second
permission expires, since Planet may still be deciding. The estimate grants no permission and takes no lock.
This relies on the single writer and keeps a database connection free during the loopback call.

## What it owns

- **The gamemaster holds no rule: it picks, by name, which set each module plays.** Planet, the antibot, the boxes,
  the bonuses, the quizzes and the missions each keep their own rule sets. One schedule picks one name for all of them,
  so the sets of one name play as one game mode.
- **No module picks the set it plays, and no operator call changes it at once.** The owner's rule (2026-10-26): "there
  needs to be a schedule of overrides with a hierarchy … they have to use schedules and priority orders, always". An
  override button was built once and deleted for this reason. A save of the set in force still changes its values at
  once (see [Rules](rules.md#the-operator)).
- **The gamemaster owns time and the game's words: seasons, days, battles and the finale** (the owner, 2026-10-28).
  Scoring knows only books and rounds, by the ids the gamemaster gives (see [Scoring](scoring.md)). Calls go one way,
  gamemaster to scoring; scoring never asks back. The gamemaster tells the other modules each moment in the game's
  words, with ids and no numbers: a module that needs the points reads scoring by id.
- **No other module keeps a clock of its own** (the owner, 2026-10-29): the gamemaster tells each season, day and battle
  as it starts. Before, the missions had their own cutoff, which only happened to match.
- **A battle is not bound to a season** (2026-10-26): an operator may add an unplanned battle without touching the
  seasons. While a season runs, a battle is a round of its book.

## The schedule

- **An entry is a set's name, a kind, a description, a start, an end, a priority and its points' times.** Every entry
  has an end: one that never ended could never be stopped.
- **The kind is the players' word; the set's name never reaches them.** `battle` gets the war look and is a round;
  `plain` (a quieter antibot bound for a day, say) has no look and is never on the timeline. A new kind is a value of
  the enum in the proto and in postgres, and a word the client must read.
- **The description is the operator's words for the players**, because the client cannot know a set's values.
- **A battle's times (1 to 10) multiply its round's points.** A plain entry has 0 and scores nothing.
- **What plays: a season's finale while it runs, else the running entry with the highest priority, else `default`.**
  A finale is above every priority, so no entry can take the Final Battle's rules away. A tie goes to the entry made
  last. An edit keeps the entry's id and `made_at`, so it keeps its place in a tie.
- **Only an entry to come changes. A running entry may only end sooner, or change its times and its description**
  (the owner, 2026-11-14 and 2026-11-28). Other changes are refused, because the battle's arena and the day after it
  were planned on its end. To fix a running entry otherwise, the operator adds an entry at a higher priority. The
  early end exists because Capital Siege of 2026-11-14 was won at 19:54 and ran empty to 21:00.
- **A new or edited entry must name a set that at least one module keeps.** A name no module keeps is a typo, and the
  refusal names each module. An antibot that is off keeps no set, and is left out.

## A set a module lacks

- **A module asked to play a set it keeps none of plays its own `default`, and says so** (`played: "default"`; the
  owner, 2026-12-02). So a set made for one module's battle (planet's arena, say) needs no copy in the five others. One
  rule for every module, in `cprules.PlayUseCase`. The choice is kept as asked: a set of that name made later plays at
  the module's next play.
- **The risk accepted**: a battle set made only in planet runs with the missions on, since the missions' `default` is
  on; the same holds for every module's `default` (the boxes come, the quizzes come). A battle that wants the missions
  off needs a missions set of its name with `off`, made before it starts.
- **A set kept that cannot play is still refused** (`FailedPrecondition`): a broken set is a mistake to mend, not a
  name to fall back from. The module plays on with its set, and the schedule calls again each minute.
- **At boot, a kept choice whose set is gone plays `default` too.** A kept set that cannot play, or a broken
  `default`, refuses the boot.

## Playing a turn

- **The schedule calls the turn when it changes, and once at each boot**, since a module may have kept a stale set. It
  calls until every module plays it, again a minute after an error, always with the same `decided_at`. Each module keeps
  the latest decision, so a call made again, or an older one, changes nothing. Nothing is written: after a crash, the
  boot's call does it again.
- **Every module but the antibot plays a battle's set only once the battle took its map**: once it is judged, and for
  an arena battle once planet answered its arena opened. See [Arena battles](arenas.md#the-order) for why.

## The seasons

- **A season is a break and a length, kept apart from the entries.** The seasons are a chain: each starts its break
  after the end of the one before. So none overlaps, and **moving the running season's end moves every season after
  it**. During a break no book is open and no day runs.
- **A season after season 0 starts on a blank map** (see [The map reset](map-reset.md)). Freezing the map over the
  break is a rule set the schedule plays (below), not a fact of the season.
- **Season 0 counts from `season.Origin`, 2026-10-08 00:00 UTC**, so its days keep the round ids scoring kept before
  the gamemaster existed.
- **A season that started keeps its break; one that ended is never edited; an end moves only to a time after now.**
  Only the last season, before it starts, may be deleted, so the numbers keep counting with no gap.
- **An edit sends the whole plan**: an edit with no finale removes the finale.

## The finale

- **A season may declare one finale, the Final Battle, and only the finale ends a season** (the owner, 2026-10-28).
  Before, a battle was the finale when its end matched the season's: moving the end earlier made a running battle the
  finale by accident, and moving it later dropped the planned one. The owner rejected identity by times.
- **Its window is computed, never typed**: from the season's end minus its length to the season's end. So it follows
  any move of the end.
- **Once it started, the season's end and the finale's length and set stay; its times and description still change
  until the season ends** (the owner, 2026-11-28): season 1's finale went to ×10 an hour before it, and its players
  asked for ×3 back once it ran.
- **The finale is a battle with no entry**: its round is `season-N/finale`, and it fits between the days like any
  battle.
- **The tiebreak is the finale's round, or none.** A day is never the tiebreak, even one that ends with the season.

## The days

- **Day K ends at the K-th daily cutoff after the season's start** (21:00 UTC in production). No day runs from the
  season's last cutoff to its end: only the finale runs there.

## A battle and the days

- **No two rounds of a book overlap** (the owner, 2026-10-29): a player always knows which one snapshot scores the map.
  So a battle takes its time from a day: a day ends when a battle that runs at its end starts, and starts when one that
  runs at its start ends. Something is scored at every cutoff.
- **A battle must start or end at the daily cutoff, overlap no other battle nor the finale, and leave each day some
  time** (`Plan.Clashes`, judged at each save with every battle that has not ended). A battle across a cutoff would
  score nothing at it. A plain entry is never judged.
- **A battle that starts in a break is no round**: it is not judged, scored or told.
- **A battle ended early gives the rest of its day to the day after**: the next day starts at the battle's end, before
  its cutoff. **A battle to come that lies inside a day leaves the day whole until it starts** (a schedule kept from
  before `Clashes` may hold one). From 2026-11-14 to 2026-11-15 every battle inside a day cut it, one to come too, so
  `today` ended before the battle ran.
- **While a battle runs, no day runs**: a flag's mission counts nothing then. A player's missions run as the battle's
  set says.

## An arena that finishes early

- **Planet decides that an arena's game is over; the gamemaster learns no reason and ends the battle.** On
  `ArenaFinished` it moves the running battle's end to the finish plus `gamemaster.arenaFinishGrace` (30 s), by the
  same rule as an operator's early end: only ever sooner. It ignores an arena that is not the running battle's (a finish
  and a close can meet). A finish heard after its grace passed ends the battle now.
- **The arena's end follows the battle's**: each pass, the reconciler sends planet the battle's real end when it
  differs from the end planet keeps (`MoveArenaEnd`). It is the one path of every early end: an operator's edit, a moved
  season end and a finish. So no `frozen` entry is needed around an early end.
- **The finale has no entry to move**: a finale arena that finishes runs to its end, frozen.

## The ids

- **The ids are the gamemaster's format, and scoring treats each as an opaque string**: `season-N` for a book,
  `season-N/day-K` for a day, the entry's uuid for a battle, `season-N/finale` for a finale. Scoring and the client keep
  them as keys, so the format is a contract.

## One plan a tick

- **`gamemaster-plan` reads the plan once a tick and hands it to three steps, in order: the battle's judge, scoring,
  then what starts.** The judge goes first, so a battle's round opens in the tick that judges it. One read serves every
  step: when each step read the plan itself, it made about 24 reads a second on a pool of 2.
- **The map swaps run on a runner of their own** (`gamemaster-maps`: the reset, then the arenas). A swap is a call of
  seconds, and one cut by its timeout is made again a minute later: on their own runner they hold back no other step.
  What one runner waits on from the other is kept in postgres.
- **A step that fails stops none after it.** The rule schedule (`gamemaster-schedule`) has its own runner.
- How each call is made, retried and kept: [The gamemaster as a reconciler](gamemaster-reconciler.md).

## Calling scoring

- **The plan names how scoring places each round**: a day by its ground held and gained; a battle, the finale and an
  arena battle included, by its fighters; a battle whose set plays the knock-out by survival. The judge reads the
  knock-out from the set as the battle starts and keeps it, so a boot or an edit of the set during the battle opens
  the round with the same ranking. Why each ranking: [Scoring](scoring.md#the-rules).
- **An open is called only while what it opens has not ended**: scoring would score it from today's map.
- **An open's times are part of its call**: a battle whose times change while it runs is opened again, and scoring's
  round takes the new times until it is scored.
- **At one instant: OpenBook, CloseRound, OpenRound, then CloseBook.** A book never closes before its rounds are
  answered, and a round never opens before its book.
- **Each close's answer is kept with its moment (`DayEnded`, `BattleEnded`, `SeasonEnded`) in one transaction**, and
  the moment is told only when the answer is new. A missed round or book is kept and told nobody: nothing scored it.
- **A moved season end moves its book's close, its days, its battles' cut and its finale.** A day that opened keeps
  running when the end moves before its cutoff: it is cut at the season's end and breaks no tie. The runner keeps each
  round it opens (`opened_rounds`) before it calls the open, so a boot still knows the cut day.

## Telling what starts

- **Each season, day and battle is told once as it starts** (`SeasonStarted`, `DayStarted`, `BattleStarted`), kept
  with its outbox event in one transaction. **A day is told again when its end moved**: a moved season end, or a battle
  added during it.
- **Never what ended**: a boot tells what runs if it was never told, late. A moment that started and ended while the
  server was down is not told.
- **A day after an arena battle is told only once the world's map is back**, so the flag missions draw on it.

## The game client

- **The client never reads a rule set's name.** `turn_query` computes the turn, the timeline and the debrief from the
  entries and the seasons, and answers in the players' words. Promo gets a battle's set by its id (`GetBattle`) and
  never passes the name on.
- **The timeline never lists a plain entry**: a quiet antibot change stays the operator's. An entry to come may still
  move or go (the owner, 2026-10-27), so the stream sends each change within a second and a countdown is fixed at once.
- **The client follows a stream, no polling**: the turn, the timeline and the debrief first, then each part again when
  it changed. One reader per process reads them each second while at least one stream follows, and nothing when none
  does. `GetTurn` is the same answer as a GET cached 5 seconds, for a reader that does not follow the stream. Promo's
  `GetTimeline` reads through the same query, so a module sees exactly the battles the players see.
- **`GetSeasonTotals` answers only a season that ended**, so the public can name no other window. A sealed season's
  totals are kept once (`gamemaster.season_totals`), so its rows can leave planet's ledger (see [The ledger's
  archive](ledger-archive.md)).

## An ended season's replay

- **An ended season never changes, so its replay is built once** (the owner, 2026-11-30): one snapshot on R2 per part,
  the season and its finale.
- **A season is sealed once planet reset the map of the season after it**: until then a revert still reaches it. A part
  with no snapshot yet is NotFound, and the page shows no replay.
- **Each part is built one at a time, outside any request** (`gamemaster-replays`). Until 2026-11-30 a part was built
  in memory at its first read after each boot and each revert; on 2026-11-29 four parts were built at once and the box
  ran out of memory for 20 minutes.
- **The snapshot's format is the backend's alone**: `GetSeasonReplayResponse` as gzipped protobuf, under a private
  prefix. If the proto changes, the backend rewrites its snapshots.
- **The handler copies the snapshot through, never decoded nor held whole, and speaks Connect's unary protocol
  itself.** A Connect handler marshals its whole answer in memory, then compresses it into another buffer, and a replay
  is tens of MB. So no interceptor runs on it: it logs and answers its own errors as the error net would. It refuses
  JSON.

## Tests

- **The smoke test that adds a battle runs last, by its name** (`TestLastABattle…` in `e2e/schedule_test.go`): its
  battle takes the rest of today, and the other smoke tests need a day.

## A freeze over the break between two seasons

1. Ops → Game rules: Copy `default`, name it `frozen`, tick "Frozen: the map takes no play". Save.
2. Ops → Box & quiz rules: in the boxes' sets and in the quizzes' sets, Copy `default`, name it `frozen`, tick
   "Frozen". Save. Without it they still offer boxes and quizzes, which planet's freeze refuses when taken.
3. Ops → Rule schedule: add a plain entry `frozen` from the season's end to the next season's start, priority 1. It
   starts as the Final Battle ends, so it overlaps no finale.

The antibot, the bonuses and the missions need no `frozen` set: a module that lacks it plays its `default`. At the next
season's start the freeze ends and the map is reset.
