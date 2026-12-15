# Battles

**The page shows when the schedule plays a battle, and never hears a rule set's name**: only the kind of the entry that
plays (`battle` or `plain`), from the gamemaster's stream (see the backend's
[The gamemaster](../../backend/docs/gamemaster.md)).

## Reading what plays

- **The stream is the only source, and no read polls**: it sends the turn, the battles to come, the seasons and the
  last debrief, then each change. The end of a battle needs no read: the next turn comes within a second. A server
  without the gamemaster reads as a plain turn with nothing to come, and the stream is not opened again.
- **A kind this build does not know is refused**: the switch names every value.
- **A battle is its entry's id, and its round is `roundId`**: a debrief is matched to the battle the page saw by its
  round. Two battles are never told apart by their times (the owner, 2026-10-27).
- **A battle's description is the operator's words for the players.** The page explains no rule of a battle on its
  own.

## The battles to come

- **The next battle is the first that has not started by the page's own clock**: the server's list is of its last read.
- **The Final Battle is the gamemaster's fact (`endsSeason`), never guessed from times.** A finale has no entry: its
  key is its round, `season-N/finale`.
- **A finale whose start passed stays shown, live, until its turn comes**: the timeline lists only battles that have
  not started.

## The teaser

- **No cards, no teaser** (the owner: "If there is no carousel let's just not tease anything").
- **It is a nudge, not a moment** (the owner, 2026-11-12: "i really want people to remember that theres gonna be a
  battle"): it comes back on a clock, first in the nudge lane (see [Nudges](nudges.md)). It plays within the 24 hours
  before the battle, at most every 3 hours, and once more in its last hour. A first visit plays first: the teaser waits
  for 30 clicks before a full screen talks of a battle.
- **Its key is the battle's entry id, or `season-N/finale`**: the id the timeline names it by, and the one promo's
  `GetTeaser` takes.
- **Its cards are read once per battle per page, and nothing is kept when there are none**, so cards written later
  show on the next page.

## The rules, asked for

- **A player sees when the next battle is, and its rules, in two presses: the chip, then "See the rules"** (the owner,
  2026-11-06). The battle that plays has the same button. No cards, no button.
- **Asked for, the teaser is the same screen with no entrance**, so a player knows it, and it costs no new modal.
  Closing it counts as told. A battle that started keeps no mark: its mark would only hide the next battle's.

## The look

- **A battle is a mood** (see [`DESIGN.md`](../DESIGN.md#moods)): the panels and the globe's halo change, but the sky,
  the gold and the text do not, so a coin or a reward looks the same in a battle.

## The start moment and the end

- **The start plays once per battle per account** (a `battle` [guide](guides.md) mark), also for a player who arrives mid-battle.
- **The start waits for the day the battle ended.** The turn reaches the page about a second before that day's debrief,
  so the start is held until the last debrief ended at or after the battle's start. It waits 10 s at most: scoring may
  be down, and a battle at a season's start ends no day. Until 2026-11-01 the Final Battle's start played before the
  day it ended.
- **An arena on another board reloads the page**, in its start freeze and after its close. Nothing of the look is lost:
  the start plays until Close is pressed, and the reveal and the debrief are read from the stream as it opens.
- **At the end, "The battle is over" stays with "The results are coming" until the debrief names the battle's round**,
  with no timer.
- **An arena that finishes says it at once** (`arena_finished`, matched to the battle by its round; see the backend's
  [Arena battles](../../backend/docs/arenas.md#an-arena-that-finishes-before-its-end-arenaendswhen)). `GetBudget` does
  not say an arena's freeze, so the page reports the budget frozen from the finish until the stream opens on another
  epoch, at the close. A page opened after the finish hears no `arena_finished`: it sees the moved end, and a click is
  refused with `FrozenError`.

## The debrief

- **A battle's debrief is three screens (over, points, top players), each its own announcement**, played only for the
  battle the page saw, or when it saw none. No rules text: a battle's words stay on its teaser and its chip.
- **`SeasonEnded` carries the Final Battle's debrief** (`finale_battle`): the gamemaster tells only its last debrief,
  and scoring scores the Final Battle and closes the book at one instant, so the page may hear `SeasonEnded` alone. Its
  three screens play before the season's results (see [The season](season.md#the-days-reveal)). The screens are keyed
  by the round, so nothing plays twice.
- **The player's own row is found by account id**, never by name.

## The announcements queue

- **One full-screen moment at a time, in the order they come, each queued once by its key**, so nothing is drawn over
  anything. The nudges go in only when the queue is empty. The one fact queued later than it comes is a battle's start,
  held for its day.
- **A clash's payoff holds the queue while it plays** (`hold`/`release`): no moment and no nudge shows until its last
  stop's tiles have turned, as if it were a moment, though it is drawn on the globe.
- **A moment from the account's or the flag's stream closes in every tab** (a title, a level up, the streak, the flag's
  mission): the tab that closes it says its key on a `BroadcastChannel`, and the others withdraw it. Before 2026-12-01
  the player closed the same title in each tab.
