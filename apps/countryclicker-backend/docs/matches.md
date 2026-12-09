# Matches

A match is four nations of three seats on the board `d100`, for ten minutes (the numbers are [rules](rules.md)). A
room's owner may move it to another map size, so another board ([map sizes](#map-sizes)). The
nations of a room are near each other, so they meet in the first minutes ([near](#near)).

## The room

Every room is public: several guests share one, and bots fill the seats left.

- **The rules a new room opens with** are the last valid ones the server read (`postgres_rules_store.Remembered`):
  `Play` reads `matches.rules` at most every 5 s and keeps what it read in memory. A row that does not read or is not
  playable (a typo in a hand edit) is logged at Error, at most once every 5 s, and new rooms play the rules read before
  it; until 2026-12-09 every `Play` answered `Internal`. A fixed row is in force within 5 s. With no valid rules read
  yet, at the boot, the error stands and the boot fails. The pattern is ClickPlanet's rules in force
  (`cprules.InForce`: readers read memory, never postgres); here a timed read fills it, since the row is edited by
  hand with no call that says so.
- `Play{flag}` seats the caller, playing for `flag`, in a room whose countdown runs and that has a seat for `flag`: a
  room near `flag` first ([near](#near)), then the one with the most guests, then the one that starts first. A far room
  still beats a new one. With none, it opens a new room. It never asks the caller to
  change flag. A guest whose room still waits or plays gets that room back. A flag with no capital on the board is
  `InvalidArgument`. Only `Play` routes, and never to a room whose owner stopped its countdown
  ([the owner's controls](#the-owners-controls)): such a room is reached from the list or a link alone
  (`playTargetLocked`).
- `JoinRoom{match_id, flag}` seats the caller in that room, from the list or a link, while it counts down. A flag with
  no seat left there is `ResourceExhausted` with a `FullRefusal` (so the page tells it from a rate limit, which carries
  no detail), a room whose match plays is `FailedPrecondition`: nobody joins mid-match.
  A caller who plays a match elsewhere gets that match's id back. One who waits in another room leaves it; a room its
  last guest leaves goes without playing.
- `ChangeFlag{match_id, flag}` moves the caller's seat to `flag`'s nation while the room counts down, refused like
  `JoinRoom`. A refused change leaves the seat where it was.
- `LeaveRoom{match_id}` takes the caller out of the room: the page's Leave and its Home. What it does follows the
  room's match (`leaveAt`):
  - **It waits**: the leave of a join elsewhere (`leaveLocked`). The seat goes, the crown passes
    ([the owner](#the-owner-and-the-kick)), a room its last guest leaves goes without playing, a rematch lobby its
    last guest leaves goes and its result shows again, and the room gets its state again.
  - **It plays and the caller's nation is out** (`Match.OutFor`), or **it ended** (the result, a rematch lobby beside
    it or not): the caller goes from the room's guests alone (`walkOut`). Its seat stays in the match, so the result
    keeps its line and its score for the others; the crown passes and the room gets its state again. `Play`,
    `JoinRoom` and `GetCurrentMatch` no longer answer that room for it, and it has no seat in a rematch it does not
    press. A room left with no guest goes at once, its match unfinished: the bots play for nobody.
  - **It plays and the caller's nation lives**: `FailedPrecondition`.

  The caller also goes from the guests of every other room whose result it read, so `GetCurrentMatch` answers none of
  them. A caller with no seat there, or kicked from it, is `PermissionDenied`, as for `Rematch`; no such room is
  `NotFound`.
- `ListRooms{}` is every room still to play: its phase, countdown (or `stopped`), seats, match length, and the guests
  of each nation. The rooms counting down come first, the most guests first.
- `GetCurrentMatch{}` answers the id of the room the caller waits or plays in, else the room whose result it had a seat
  in and is still a guest of (the latest), or none. A page that reloads calls it.

The seats: 12, 3 per nation, so 4 nations ([rules](rules.md)). A guest sits in its flag's nation while it has a free
seat. A flag with no nation yet gets one while the room has fewer than 4, when its capital is not another nation's nor
touching one; the draw keeps the bots' nations further ([capitals apart](#capitals-apart)). Otherwise the flag has no seat in that room. Only the flags in play get a capital.

- The countdown starts with the room's first guest and never resets when others join. At its end, the other nations
  are drawn from the board's flags, each capital 6 steps or more from every other, near the guests' nations and around
  them, so no guest starts between its enemies ([near](#near), [capitals apart](#capitals-apart),
  [the fair draw](#the-fair-draw)), and bots ("Bot 5") fill every empty seat. When
  guests hold every seat, the match starts at once.
- While the room counts down, each join, leave and flag change sends the whole `MatchState` again.
- Each nation starts on its capital. All other land is neutral.

## Near

Two capitals are near when the great circle between them is `near_km` or less (1,500 km, [rules](rules.md)). A flag is
near a room when its capital is near one of the room's nations' capitals.

- **The bots' nations**: at the start, the flags near one of the guests' nations are drawn first, at random; when they
  run out (an island, a far country), the nearest of the rest follow, nearest first. The flags already in play, the
  flags with no capital on the board, and a capital too close to another nation's ([capitals apart](#capitals-apart))
  are skipped. [The fair draw](#the-fair-draw) comes before this order: it only chooses among the flags that are as
  fair. From France: Serbia, Czechia and Liechtenstein, or Germany, Norway and Liechtenstein, or Croatia, San Marino
  and Poland. From New Zealand, with none near: Norfolk Island, Samoa and Papua New Guinea.
- **Play** sends a newcomer to a room near its flag before a room with more guests (above).

`ground.Apart` measures the arc between two tiles on the board's own positions. A room keeps the `near_km` and the
`capitals_apart` it opened with.

## Capitals apart

The capital of a nation the draw adds is `capitals_apart` steps or more (6, [rules](rules.md)) from every other
capital in the room, a guest's or a bot's. A step is a take's: a neighbour or a bridge's other end
(`ground.StepsFrom`). Before, a capital had only not to touch another: 2 steps, one tile between.

- **Why** (measured 2026-12-09, `d100`, 3 bot nations): an enemy touched the guest's capital within 10 s in 96% of
  rooms with the nearest enemy capital at 2 or 3 steps, 26% at 7 to 10 steps, none at 16 or more. A guest who starts
  there keeps 1 tile: every take is retaken at once.
- **A filter before the ranking** (`spaced`, `crowds`): the flags too close are skipped, then
  [the fair draw](#the-fair-draw) and [near](#near) choose among the rest as before. `crowds` is the one test, of the
  draw at `capitals_apart` steps and of a guest's seat at 2.
- **A guest is never refused**: a guest chose its flag, so its capital has only not to touch another's (2 steps), as
  before, and two guests' capitals can be closer than 6. The draw then keeps each bot nation 6 steps from all of them.
- **The match always starts**: when no flag of the board is that far from every capital, the draw looks again a step
  nearer, down to 2. With 2 to 4 nations no board needs it: a far flag is always there.
- **Measured** (`TestTheDrawKeepsCapitalsApart`: one guest on each flag, 3 seeds, 708 rooms on `d100` and 705 on
  `d150`, the smallest board; before is `capitals_apart` 2). The draw filled every room.

  | Board, nations | Guest's nearest enemy capital under 6 steps | 3 or less | 2 or less | Median | Some pair under 6 |
  |---|---|---|---|---|---|
  | `d100`, 2 | 25.6% → 0% | 17.8% → 0% | 10.6% → 0% | 11 → 13 steps | 25.6% → 0% |
  | `d100`, 3 | 37.7% → 0% | 24.0% → 0% | 15.0% → 0% | 7 → 10 | 62.4% → 0% |
  | `d100`, 4 | 45.6% → 0% | 28.8% → 0% | 17.5% → 0% | 6 → 10 | 77.1% → 0% |
  | `d150`, 2 | 33.0% → 0% | 18.2% → 0% | 11.2% → 0% | 7 → 9 | 33.0% → 0% |
  | `d150`, 3 | 52.6% → 0% | 29.1% → 0% | 16.2% → 0% | 5 → 8 | 85.1% → 0% |
  | `d150`, 4 | 58.4% → 0% | 34.8% → 0% | 19.9% → 0% | 5 → 8 | 92.6% → 0% |

- **What it costs: near.** The fair draw puts the bots' nations behind one another, and 6 steps between each makes
  that line longer than `near_km`. On `d100` with 4 nations a bot's nation is out of near of the guest's in 66.9% of
  rooms (37.0% before), the farthest at a median 1,787 km (1,431 km). The guest's nearest enemy is out of near in 14.0%
  of rooms (3.8%): the flags whose near capitals are all under 6 steps, islands joined by bridges most of them, which
  now get the nearest flag beyond. The same on `d150`: 89.1% (39.9%) and 15.7% (6.8%).
- **Tried and dropped**: coming a step nearer whenever 6 steps sends the draw out of near left the guest's nearest
  enemy under 6 steps in 25.7% of `d100`'s 4-nation rooms, 2 or less in 8.5%. Doing so only for the guests' first
  near enemy left 10.2% and 4.7%, always the same flags.
- **The seat of the flag** (`TestTheSeatOfTheFlagIsNotTheFirstOut`, 200 matches of bots): the first out in 25 and the
  winner in 78 at 6 steps, 33 and 55 at 2.

## The fair draw

A guest's nation never starts between its enemies when the board has a better draw (the owner's playtest, 2026-12-09:
France between Andorra, Ireland and Germany, attacked on every side and knocked out at once).

- **A front.** Two nations of a room have a front when no third nation's capital is nearer the middle point between
  their capitals than they are: their lands meet before a third gets there. `ground.Fronts` counts each capital's
  fronts, on the great circles between the capitals; the land, the sea and the bridges are not read. France, Andorra,
  Ireland and Germany: France has 3 fronts, the others 1 each. Portugal, France, Germany and Belarus, in a line: 1, 2,
  2, 1.
- **The draw** (`pickNations`, `fairest`): the bots' nations are drawn one at a time. Each is the flag that leaves the
  guests' nations the fewest fronts: the most surrounded guest nation is compared first, then the next. Among the flags
  that leave as few, [near](#near)'s order chooses, so the draw stays random and near. A guest's flag fixes its seat:
  the draw moves only the others.
- **One guest nation** has one front on every board, from every flag, with 4 or 6 nations (`fair_test.go`, each flag
  of `d100` and `d79`): no bot nation has fewer. The others are behind its neighbour, or between the two.
- **Several guest nations**: the flags are theirs, so the draw can only add bots. It puts a bot between two guests
  when there is one (France and Germany: Luxembourg, Belgium, the Netherlands or Switzerland, one front each for the
  guests). With none between (New Zealand and Australia, the United States and Canada), one guest nation has two
  fronts and the other one: the capitals decide which, not the order of the seats, and no draw gives both one. No
  guest nation has more fronts than the most surrounded bot nation. Guests on every nation: no draw, the seats are
  what they chose.
- **No rule, no knob, no wire**: the match plays the same. Only the flags of the bots' nations change.
- **Measured** (`TestTheSeatOfTheFlagIsNotTheFirstOut`, bots alone, normal, 4 nations of 3 on `d100`, 200 seeded
  matches, the first nation the flag's as a guest's is): before, one nation was the most surrounded in 74 matches and
  was the first out in 44 of them (59%, a fair share is 25%); the flag's nation was the most surrounded in 47, the
  first out in 69 (35%), and won 34 (17%). After: the flag's nation is never the most surrounded, the first out in 21
  (11%), and wins 69 (35%). The most surrounded nation, now always a bot's, is the first out in 69 of 92.

## Clicks

`Click{match_id, tile}` takes the tile for the caller's nation when:

| Refusal | Code |
|---|---|
| the caller has no seat in the match | `PermissionDenied` |
| the match does not play (countdown or ended) | `FailedPrecondition` |
| the caller's nation is out | `FailedPrecondition` |
| the tile is already the nation's | `FailedPrecondition` with a `HeldRefusal` |
| the tile is not next to the nation's land, nor across a bridge from it | `FailedPrecondition` with a `ReachRefusal` |
| the seat holds fewer clicks than this one costs | `ResourceExhausted` with a `ClickBudget` |
| no such tile | `InvalidArgument` |
| no such match | `NotFound` |

The details are ClickPlanet's `ReachRefusal`, copied: the page tells the `FailedPrecondition`s apart by them.
A neutral or an enemy tile with no shield takes one click. Bridges are ClickPlanet's reach, copied: a bridge's ends
touch.

### The click quota

A click costs clicks, as on ClickPlanet: each seat holds a stock that refills, and a click with too few left is
refused and spends nothing. Built 2026-12-09, after the owner's playtest: with free clicks a match was a race of click
speed and the fronts froze.

- **The code is ClickPlanet's**, copied: `internal/shared/cpratelimit` (the limiter with its `Policy`, its `Key` with
  `Pace`, `Start` and `Since`, `TakeAll`, `Peek`, `Fill` for [the refill](#loot), and its tests; `Add` and `Drain`
  left out, nothing here uses them) and `internal/shared/cptime`. The match holds one limiter on its own clock (`clicks.go`), so a paused
  match refills nothing.
- **The stock**: a seat holds `click_burst` clicks at most (45).
- **The refill is the nation's**: `clicks_per_second` (2) split evenly between its seats by the key's `Pace`, so four
  bots refill no faster than one guest alone. A nation opens with one stock, split the same way (15 each for 3 seats).
  The split is fixed at the start: a seat kicked or out later takes its share with it.
- **The cost**: 1 on a tile of no flag, `enemy_click_cost` (2) on a tile another nation holds, a shield struck there
  too. A spread or an enclosure is one click, as on ClickPlanet: the tiles it adds are free. A bomb, a virus, a
  shield and a refill spend no click. A click refused for another reason (held, out of reach) spends nothing: the reach is checked
  first.
- **The wire** is ClickPlanet's `ClickBudget` (`tokens`, `capacity`, `refill_per_second`, `spent`): in
  `ClickResponse.budget` after each click, as the `ResourceExhausted` refusal's detail, and in `MatchState.budget` for
  the caller's seat while the match plays. `MatchState.enemy_click_cost` tells the page the price, so it refuses a
  click it knows the seat cannot pay without a call.
- **Kept**: `players.clicks` and `bots.clicks` hold what each seat held, and a restored match opens its stocks there.

**Measured** before it shipped (a scratch harness over `arena_test.go`, 4 nations of 3 normal bots on `d100`, 50
seeded matches a line; "net" is the tiles whose nation changed between two looks a minute apart, "gross" every change
of nation):

| stock / refill / enemy cost | net a min | gross a min | knock-outs | first knock-out | before 30 s | leader at 30 s wins | a nation between two lives | ends by time | hard beats normal (duel, 1 of 4) |
|---|---|---|---|---|---|---|---|---|---|
| free clicks, a bot a second (before, and before [the fair draw](#the-fair-draw)) | 9.2 | 376 | 2.36 | 35 s | 44% | 38% | 35% | 58% | 50, 23 |
| 30 / 2 / 2 | 21.2 | 74 | 2.26 | 65 s | 0% | 26% | 41% | 50% | 40, 19 |
| 30 / 3 / 2 | 19.4 | 110 | 2.62 | 51 s | 20% | 44% | 30% | 30% | 37, 9 |
| **45 / 2 / 2** | 17.2 | 89 | 2.52 | 85 s | 0% | 28% | 32% | 42% | 38, 13 |
| 45 / 3 / 2 | 18.7 | 164 | 2.76 | 48 s | 0% | 32% | 27% | 14% | 38, 21 |
| 60 / 2 / 2 | 20.0 | 113 | 2.58 | 79 s | 0% | 32% | 30% | 28% | 34, 20 |
| 60 / 3 / 2 | 20.3 | 186 | 2.84 | 59 s | 0% | 32% | 28% | 10% | 44, 22 |
| 60 / 4 / 2 | 20.1 | 263 | 2.96 | 42 s | 0% | 36% | 25% | 4% | 42, 19 |
| 60 / 3 / 1.5 | 20.0 | 171 | 2.60 | 60 s | 6% | 20% | 34% | 22% | 27, 9 |
| 60 / 3 / 3 | 15.4 | 141 | 2.60 | 54 s | 0% | 44% | 27% | 20% | 28, 16 |
| 45 / 2 / 3 | 19.2 | 76 | 2.56 | 70 s | 0% | 60% | 30% | 34% | 28, 14 |

Before, 40 tiles changed hands for each one a front moved: two nations traded the same tiles. With the quota the fronts
move about twice as far for a quarter of the trades, no nation falls in the first 30 seconds, and the leader at 30
seconds wins less often. A refill of 2 keeps more nations between two neighbours alive than 3 or 4, and an enemy cost
of 2 is where hard beats normal most. 45 / 2 / 2 is in force. 30 / 2 / 2 reads as well or better here, but the bots'
tests in CI fail at it (hard wins 34 duels of 50, under the 35 asked; normal wins 12 of 50 against three random
bots, its share): it is the next value to try, by a change of the rules' row. At an enemy cost of 1 the trading
stays (net 2.1 at 60 / 3 / 1, with bots that spent their clicks as they came). 50 matches a line is a small sample:
the last column moves by 5 or more between two draws of the nations.
Only `d100` and its 32 capital shields were measured: the stock is the same on every board, and a capital's shields
grow with the board (14 to 50).

**The refill, measured** (2026-12-09, the same harness, 200 seeded matches a line, the quota at 45 / 2 / 2): does a
charge that fills the stock bring the frozen front back? "Trades" is gross ÷ net, the tiles that change hands for
each one a front moves (40 with free clicks).

| `box_refill` (`refill_held`) | net a min | gross a min | trades | knock-outs | first knock-out, mean / median | before 30 s | leader at 30 s wins | ends by time | refills looted / used a match |
|---|---|---|---|---|---|---|---|---|---|
| 0, no refill | 17.2 | 95.5 | 5.5 | 2.60 | 102 s / 69 s | 0% | 25% | 35% | 0 / 0 |
| 1 (1) | 18.2 | 110.8 | 6.1 | 2.64 | 103 s / 70 s | 0% | 27% | 32% | 4.4 / 3.6 |
| **2 (1)** | 17.9 | 125.2 | 7.0 | 2.70 | 100 s / 70 s | 0% | 28% | 27% | 7.4 / 6.0 |
| 3 (1) | 17.5 | 131.1 | 7.5 | 2.71 | 98 s / 69 s | 0% | 31% | 27% | 9.6 / 8.1 |
| 5 (1) | 16.9 | 140.6 | 8.3 | 2.71 | 101 s / 68 s | 0% | 36% | 26% | 13.4 / 11.4 |
| 1 (2) | 18.2 | 112.9 | 6.2 | 2.67 | 100 s / 70 s | 0% | 28% | 30% | 4.8 / 3.8 |
| 3 (2) | 17.0 | 140.7 | 8.3 | 2.79 | 96 s / 69 s | 0% | 31% | 20% | 12.3 / 9.9 |
| 5 (3) | 15.7 | 150.7 | 9.6 | 2.81 | 94 s / 67 s | 0% | 34% | 17% | 16.5 / 13.1 |

The front does not freeze at any weight: it moves as far as with no refill, and no nation falls in the first 30
seconds. The clicks a refill adds go to more trades (5.5 to 8.3 tiles for each one a front moves, far from the 40 of
free clicks) and to more matches that end before their time. What grows with the weight is the leader: at 5 the nation
ahead at 30 seconds wins 36% of the matches, against 25%. `box_refill` 2 with a stack of 1 is in force: the 12 seats
loot 7.4 refills a match between them, and the leader's share stays at 28%. 1 and 3 are a change of the
rules' row away.

## War

ClickPlanet's shields, copied, on a match's clock.

- **Shields.** Each capital starts with `capital_shields` (32). A click on an enemy tile with shields removes one and
  keeps the flag: `TileTaken` tells the same owner and the shields left. With none left, the next click takes it. Any
  change of owner zeroes a tile's shields (ClickPlanet's rule), a knock-out's and a cut-off's included. A seat also places
  shields from its loot on any tile of its nation ([shield](#loot)); a placed shield is struck the same way.
- **The knock-out.** A take of a nation's capital by another nation knocks it out at once (ClickPlanet's
  [knock-out](../../backend/docs/capitals.md#the-knock-out-capitalsknockout)). Every other tile of its land goes
  **blank** (ClickPlanet's rule, and the default), or **to the taker's nation**, held by the seat that took the capital,
  with no shield: the room's `knock_out` rule, `blank` or `taker` ([rules](rules.md)), which the owner picks in the lobby
  ([the owner's controls](#the-owners-controls)). Play's public rooms read the rules table: blank. A bomb never knocks
  out. A charge asks once its whole claim is written. The stream tells one `KnockedOut` (the nation, the taker's nation
  and seat, the capital, `land`: which of the two happened, the tiles `cleared` or `taken`, and the taker's land the
  hand-over `cut`) at its own version, after the change that took the capital. Its tiles count as no take in the result.
- **The cut-off.** ClickPlanet's [cut-off](../../backend/docs/capitals.md#the-cut-off-capitalscutoff), with no knob:
  **a nation holds only the land linked to its capital through its own tiles**, next to each other on the lattice or
  across a bridge, as a take walks (the owner, 2026-12-09). A change that cuts land off its nation's capital blanks that
  land in the same change, at its version: no shield, a virus on it cured, a box on it left in place. A tile cut counts
  as no take. Every change can cut: a click, a spread, an enclosure, a virus's use and tick, a bomb (the bomber's own
  land too, beyond its blast), and a knock-out's hand-over to the taker. The change's own event tells the tiles: `cut`
  on `TileTaken`, `TilesClaimed` and `BombDropped`, and `KnockedOut.cut`. A separate event would not do: the page skips
  an event at a version it already counts.
  - **The capital is the root, even blank**: a bomb that blanks a capital cuts its nation's whole land, and the nation is
    wiped out. A nation on a one-tile seat (a microstate too small for the board) has nothing to cut.
  - **The order**: the cut runs once the whole change is written, before the knock-outs, and skips a nation a
    knock-out takes out (the knock-out decides its land). With `taker`, it walks the taker again after the hand-over.
  - **The cost**: it walks only a nation that lost a tile in the change, and only when a tile it lost could cut: its
    capital, or a tile with two or more of the nation's tiles (before the change) among its neighbours. A tile at the
    tip of the land cuts nothing and walks nothing. A walk floods out from the capital over the nation's tiles, with
    marks and a queue kept between walks: on `d79` (27,259 tiles, the largest board), a nation holding every tile but
    one walks in 0.33 ms and allocates nothing (`BenchmarkTheCutWalksTheLargestBoardWhole`, Apple M2 Max), under the
    room's lock.
  - **Known gap**: the rule reads only the nations that lost a tile (as ClickPlanet's). A spread of 2 or 3 rings that
    strikes a shielded capital may take tiles past it that link to the spreader's land only through that capital; they
    stay. The default `spread_rings`, 1, never does it.
- **Out.** A nation with no tile left is out, at once: knocked out, or wiped out by a click, a charge, a bomb or the
  cut-off. Its players keep their tiles taken and their place in the result, stay on the page to watch and chat, and
  are refused clicks and charges. Its bots stop.
- **Last standing.** When one nation is left (or none, from a bomb), the match ends at once.

## Loot

ClickPlanet's six charges (refill, spread, enclose, virus, bomb, shield), won from boxes on the map. The knobs are in
[rules](rules.md#loot); every distance is in tiles or lattice steps, never km.

- **Boxes.** Each `box_every` (5 s) of match time a box drops while fewer than `boxes_max` (8) lie on the map. At the
  share `box_front_share` (0.75) it drops near a front (2 steps or fewer from a tile where two nations meet), else on
  neutral ground 4 steps or fewer from a nation's land. Never on a capital or next to one, so a box never hides a
  capital's shields. The stream tells `BoxesDropped` (the tiles). `boxes_max = 0` plays with no loot.
- **Looting.** The seat that takes a box's tile (a click, a spread, an enclosure, a virus) opens it. A box near a front
  may lie on a nation's land: a click of that nation's seat on it opens it and takes nothing, spends no charge and
  counts no version (the page sends a tap on a box as a click on its tile; until 2026-12-08 such a click was refused as
  held, and the box waited for an enemy). The bots never click their own land, so they leave those boxes to the guests.
  A box opened holds a kind drawn by the weights `box_refill` 2, `box_spread` 3, `box_enclose` 2, `box_virus` 1, `box_bomb` 1 and
  `box_shield` 3, and 1 to `spread_per_box` (4) spread clicks, 1 to `enclose_per_box` (3) enclosures, 1 to
  `shield_per_box` (5) shields, or 1 refill, virus or bomb. A stack keeps at
  most its `_held` knob; a full stack keeps 0 and the loot is told all the same (ClickPlanet's). A strike on a shield
  opens nothing. The stream tells `BoxLooted` (tile, seat, kind, gained, the seat's charges). Charges belong to the seat
  for one match.
- **Refill.** `UseRefill{match_id}`: ClickPlanet's refill, with its limiter's `Fill`. It fills the seat's stock to
  `click_burst` and spends one; the answer carries the seat's `ClickBudget` and charges. A full stock is refused
  before the charge is looked at, so it spends nothing. It fills the caller's seat alone, never its nation's.
  `refill_held` (1) is its stack, ClickPlanet's cap.
- **Spread.** `Click{spread: true}` with a spread click held: the click as usual, then every tile `spread_rings` (1)
  step around it, as a click on each would (shields struck, not taken). It spends one. With none held it is a plain
  click.
- **Enclose.** `Click{enclose: true}` with an enclosure held: a click that closes pockets fills them, ClickPlanet's
  flood: from each neighbour of the tile taken that is not the nation's, over tiles that are not the nation's. A flood
  that stays within `enclose_max_tiles` (30) is a pocket; one that passes it or reaches a coast is open. Shields in a
  pocket are struck. It spends one only when it filled a pocket. `spread` and `enclose` together are refused
  (`InvalidArgument`).
- **Virus.** `UseVirus{match_id, tile}` on a blank or enemy tile with no shield, next to the nation's land: it takes the
  tile and infects it. Every `virus_every` (10 s) of match time each infected tile infects one neighbour at random,
  blank or of any other flag (a lattice neighbour: it never crosses the sea), until it made `virus_infections` (32),
  the first counted. A change of owner cures a tile; a virus with no tile, or one that infected nothing at a tick, ends.
- **Bomb.** `DropBomb{match_id, tile}` on any tile within `bomb_range` (5) steps of the nation's land, held or not, as a
  take walks (bridges included). Every held tile within the blast's radius of it goes neutral, whoever's it was, the
  bomber's own included; a shielded one loses one shield instead. A bomb takes no tile and spends no click.
  `bombs_held` (1) is its stack.
  - **The blast is a circle, ClickPlanet's** (`ground.Within`, a copy of planet's `Geography.Within`; see ClickPlanet's
    [bomb](../../backend/docs/bomb.md)): every tile within an arc of the tile hit, across water too. The arc is
    `(bomb_rings + 0.5)` × the board's mean spacing (`Ground.Radius`), the `bomb_radius` the state tells the page, so
    the ring the page draws is what the server clears and what the bots score. Until 2026-12-09 the blast was the
    rings of neighbours (`Ground.Disc`): a hexagon inside the round ring, and a walk over neighbours stops at water,
    so an island just offshore survived a bomb whose ring covered it. A spread and a virus still walk the rings.
  - **Measured on every board** (`d79` to `d150`, the same on each): at 2 rings a circle holds its 19 tiles of the two
    rings and up to 4 of the third, 19 to 23 inland, 21.2 at the mean (the lattice is warped, so some tiles of the
    third ring are nearer than 2.5 mean spacings); at 1 ring, 7; at 3 rings, 41 to 47, 44.4 at the mean. A circle
    never misses a tile of its rings. Over every tile of `d100`, coasts included, a blast of 2 rings holds 19.2 tiles
    (17.3 as rings), and 358 of its 17,174 tiles have land in their circle that 8 steps do not reach.
  - **The board keeps each circle** once asked (`Ground.circles`, by tile and radius, as it keeps its walks): a circle
    is a scan of every tile (about 0.1 ms on `d100`), and a bot that holds a bomb scores one on each enemy tile in
    range, every turn.
- **Shield.** `PlaceShield{match_id, tile}` on a tile the nation holds with fewer than `shield_per_tile` (5) shields:
  ClickPlanet's `PlaceShield`, one shield at a time. It puts one there and spends one, and spends no click.
  A click on it strikes one as on a capital, a bomb takes one off instead of clearing it, and any change of owner (a
  take, a knock-out's handover) takes them all. A capital starts above the cap (32 on `d100`) and takes none until
  clicks bring it under. `shield_held` (15) is its stack.
- **Refusals.** A charge is refused like a click (no seat, not playing, nation out, off the board), plus:

| Refusal | Code |
|---|---|
| no bomb, or no virus, held | `FailedPrecondition` |
| a bomb farther than `bomb_range` from the nation's land | `FailedPrecondition` with a `RangeRefusal` |
| a virus on a tile the nation holds, with a shield, or out of reach | `FailedPrecondition` with a `VirusRefusal` |
| a shield on a tile of another nation or of none | `FailedPrecondition` |
| a shield on a tile with `shield_per_tile` shields or more | `FailedPrecondition` |
| no shield held | `NotFound` |
| a refill with the stock full | `FailedPrecondition` |
| no refill held | `NotFound` |

  The shield's and the refill's are ClickPlanet's codes, in its order: the tile or the stock, then the stack.

- **The stream.** A spread, an enclosure, a virus's use and each virus tick tell `TilesClaimed` (the kind, seat, tile,
  the tiles taken with their shields, the tiles infected, whether the virus ended, the seat's charges, the land cut off,
  one version). `BombDropped` tells the tiles cleared and struck, the land cut off and the bomber's charges.
  `ShieldPlaced` tells every listener the tile, the seat, the version, the tile's shields after it and the seat's
  charges. `RefillUsed` tells the seat and its charges, with no version: it changes no tile. The state carries `boxes`, `infected`, `shields` (every tile with some, a capital's or placed), each seat's
  `charges` and the match's `loot` rules (range, rings, sizes, `shield_per_tile`) for the page's aim.

## Bots

Bots live in the engine and write straight to the match's map. Each spends from [the click quota](#the-click-quota)
as a guest does, so the difficulties differ by how well they spend, not by how fast they click: every bot has a turn
each 250 ms (`rules.BotTurn`), give or take 40%. A bot with less than one click and no free charge (a refill is one) skips its turn, and
one that finds no move rests four turns. On its turn it scores every move it may make by its difficulty's **plan** and
makes the best one its **thrift** lets it pay; a tie is drawn at random, the only randomness besides the wait
(`plans.go`). Before the quota (2026-12-09) the difficulties clicked at 1.6 s, 1 s and 0.6 s; before the plans a bot
took a random tile in reach.

- **The moves** (`moves.go`): a click on each tile its nation's land reaches (a shielded one is struck), and with the
  charges it holds: that click as a spread; as an enclosure where it closes a pocket (only a tile that joins two parts
  of the land not touching each other can close one, so only those are flooded); a virus on a tile with no shield; a
  bomb on each enemy tile in `bomb_range` whose blast scores above 0 (+1 an enemy tile hit, −2 one of its own, as
  before; the blast is the match's own circle, `blastOf`, so a bot counts the tiles the bomb clears); a shield on the capital or on a tile of the land an enemy touches, where the tile has room for one. A bot
  never clicks its own land. A refill is no scored move: the thrift decides it (below).
- **The sight** (`sight.go`), read once a turn for the bot's nation: its reach, the steps a take walks from its capital,
  each rival still in (its capital, shields, land, the fewest takes from the nation's reach to it, and how many other
  nations hold land within two rings of it), the nation's **target**, the enemy tiles touching the capital, the steps
  to the boxes within 4 steps, and, on the first rule that asks, each nation's **joints**: how much of its land a
  tile's loss cuts off its capital ([the cut-off](#war)), read by one walk of the land (`ground.Joints`, Tarjan's
  articulation points). The steps from each capital are walked once per board and kept (`ground.StepsFrom`).
- **The target**: the rival whose capital costs least, its steps plus its shields less `pressure` × the nations already
  pressing it. Every bot of a nation goes for the same one, kept while no other costs less by more than `stick`.
- **The rules**, in points, 10 for a tile of no flag taken:

| Rule | Worth |
|---|---|
| `gain` | 10 a tile taken, 12 an enemy's, a shield struck on one its share (12 ÷ clicks to take it); a tile a blast leaves blank 10, −20 its own; 4 a tile a virus finds, 8 an enemy's |
| `spend` | minus each charge's price, so a charge is used only where it pays more |
| `defence` | an enemy tile within `radius` steps of the capital taken back or blasted, `weight` doubled a step nearer and multiplied by (`capital_shields` + 1) ÷ (shields left + 1); a neutral tile there an enemy touches, half; `lift` more for the take that leaves no enemy next to the capital |
| `siege` | a tile on the fewest steps to the target's capital, 3 × `weight`, a step off 2 ×, two steps 1 × |
| `capture` | a rival's capital taken: `value` plus its land, 10 a tile under a `blank` knock-out, 12 under `taker`; blanked by a blast (the cut wipes the nation out): `value` plus 10 a tile; a shield struck on it, its share |
| `sever` | the most enemy land one tile the move takes, blasts or strikes would cut off its capital, `weight` a tile, a strike its share; a rival's capital is `capture`'s |
| `ward` | a shield on the capital, `capital` ÷ its clicks to take, once under `shield_per_tile` and while an enemy touches it; on a joint an enemy touches, `joint` a tile it would cut; on a tile facing the target's land, `front`; each ÷ the tile's clicks to take |
| `compact` | `weight` for each tile of the land the clicked tile touches |
| `loot` | `box` for a box taken; a tile `reach` steps or fewer from one, a share of it, more the nearer |

- **The thrift** (`thrift` in `plans.go`): how a plan spends on enemy land, where a click costs more. Easy has none:
  it does not count its clicks, sees a click on enemy land as cheap as any, and waits for the clicks its best move
  costs while cheaper moves pass. Normal and hard count them: a move is worth its points for each click it spends, a
  free move that gains comes first, and a move they cannot pay is not looked at. They keep the stock full, spending
  only what would overflow on land of no flag, and **push** when the nation's bots together hold what the target's
  capital costs (its steps and its shields at the enemy cost): then they spend on enemy land down to a floor of 4. A
  move on enemy land worth `urgent` points a click or more never waits: a capital to defend, a cut.
- **The refill** (`thrift.refills`), one rule for the three difficulties: a bot uses its refill when its stock is under
  the price of a click on enemy land (or its floor, if higher) and it either pushes or an enemy tile touches its
  capital. A bot that pushes with a refill held spends through the floor first, then refills. With nothing pressing it
  keeps the refill.

- **The plans**:

| Difficulty | Plan |
|---|---|
| easy | `gain`, `spend` (all free), `defence` (radius 1, weight 10), `ward` (capital 100), `compact` 2, `loot` (box 40, no reach): it grows, takes boxes, and fights back only next to its capital; no target |
| normal | `gain`, `spend` (spread 15, enclose 10, bomb 30), `defence` (radius 3, weight 5), `siege` 3, `capture` 200, `ward` (capital 300, joint 5), `compact` 4, `loot` (40, reach 3), thrift with `urgent` 25: it holds its capital's ground, goes for a target, and uses its loot |
| hard | `gain`, `spend` (20, 10, bomb 50), `defence` (radius 4, weight 5, lift 40), `siege` 8, `capture` 500, `sever` 20, `ward` (500, joint 5, front 40), `compact` 4, `loot` (40, reach 4), thrift with `urgent` 40, its target picked with `pressure` 2 and `stick` 5: it pushes on the target, cuts its land, and finishes the capitals others press. The quota changed three of its numbers: with `defence` radius 1, `compact` 1 and normal's `urgent` it won 3 duels of 50 against a normal bot that saves its clicks |

- **Measured** (`arena_test.go`, bots alone, the quota at 45 / 2 / 2, the board `d100`, its 32 capital shields, 200
  seeded matches each, in CI): hard against normal, one nation of 3 against one, wins 141 of 200; normal against the
  random bots of before, 198 of 200. Four nations of 3, one hard against three normal: hard wins 72 of 200, its share
  being 50; normal against three of before wins 105 of 200 (the test asks for more than its share: the random bot only
  takes land of no flag, and a match that runs its time goes to the most land). Until the refill (2026-12-09) each
  ran 50 matches and hard had to win 35 duels: at 70% true, 50 matches fall under that bar by chance (31 of 50 with
  the refill, on seeds where 300 matches gave 220). Now 200 matches, and hard must win 130 (65%); over 200 duels it
  won 154 with no refill and 141 to 157 at `box_refill` 1 to 3. Outside CI, before the refill: normal beats easy in 40
  duels of 50. An easy, a normal and a hard bot each take back a tile lost next to their capital within two turns
  (`bot_test.go`).
- **Tried and dropped** (2026-12-09, 200 matches each): a rule that takes back the enemy tiles next to a joint lost to
  no rule at all, at every weight (a retake trades a click for a click); one that takes a tile giving a joint's land a
  second link broke even. Shields on the joints do the job instead, and they help hard (127 of 200 against hard with
  none).
- **The cost** (`BenchmarkABotsTurn`, Apple M2 Max, a map three minutes into a match of the bots of before: 841 tiles
  held on `d150`, 1,294 on `d79`): a turn of normal takes 15 µs on `d150` and 33 µs on `d79`, hard's 47 µs and 50 µs;
  with every charge held, normal 48 µs and 113 µs, hard 95 µs and 164 µs. The bots of before took 5 µs to 50 µs.
  Every room ticks on one goroutine, every 100 ms: 200 rooms of 12 hard bots have 9,600 turns a second, 0.48 s of
  that goroutine's second at 50 µs if every turn scored its moves; a bot with no click skips before it scores, and
  the refill pays for 400 clicks a second in those rooms. Each match keeps a joints table of 4 bytes a tile, as the cut's walk does; each
  board keeps a table of the 18 tiles around each tile, and the steps from each capital asked for, 2 bytes a tile.

Their seats say `bot`.

## The end

At ten minutes the nation with the most tiles wins (a tie goes to the lower index), unless one nation was left standing
before ([war](#war)). The result (`MatchEnded`) names its reason (`TIME_UP` or `LAST_STANDING`), the winner, the ranking of the nations with their flags, and every seat, humans and bots: its name, its tiles taken (its
takes), its rank in its nation and its rank in the match, by tiles taken (a tie to the lower seat). `you` is the
caller's seat in it. The result carries its own names and flags: the room's next match may count down when it is read.

## The rematch

`Rematch{match_id}` seats the caller, who had a seat in the room's match that ended, in the room's next match: the same
room id and link, the same rules, a fresh map, for the flag it played. The first press opens the lobby; its countdown,
`rematch_countdown` (20 s, [rules](rules.md)), starts then and never resets. The lobby is a room counting down like any
other: Play routes newcomers to its empty seats, the list shows it, its link joins it, and at 0 bots fill the rest. A
flag with no seat left is `ResourceExhausted`, a rematch that plays already is `FailedPrecondition`, a caller with no
seat in the match that ended is `PermissionDenied`. A caller who waits in another room leaves it, one who plays
elsewhere gets that match back, as with `JoinRoom`.

A match of a room is the room's id (its first match's) plus its own id: the funnel counts each match's steps apart.

## The result's lifetime

A result stays while a page listens to its room, and two minutes (`linger`) after the last one leaves: a page that
reconnects finds it. While a rematch lobby counts down, the result stays beside it, sent after the lobby's state to
every listener, until the lobby's match starts. A lobby its last guest leaves goes, and the room shows its result again.
A result its last guest left by `LeaveRoom` goes at once.
The cap on rooms (`max_rooms`) counts only the rooms waiting or playing.

## The owner and the kick

A room's owner is its first arrival still in it, passing to the next oldest guest when it leaves. The room keeps its
guests in their order of arrival (a seat taken by `Play`, `JoinRoom` or `Rematch`); a guest is in the room while it has
a seat in its match or in the result it shows, until it leaves the room (by `LeaveRoom`, or from its lobby by a join
elsewhere), or calls `LeaveRoom` in another room. A guest who left goes from the list, and comes back last. A guest
who left a match that plays keeps its seat there, and is in the room no more: only a guest of the room counts as
playing in it (`joinedLocked`).

- `MatchState.owner` tells the caller it owns the room; `Seat.guest` names each guest's seat (empty for a bot);
  `Seat.owner` marks the owner's seat for every listener, for the room's crown.
- `KickPlayer{match_id, guest}`: the owner takes a guest out of the room for good. In a lobby its seat goes; in a match
  that plays its seat stays, idle: its clicks and bombs are refused (`PermissionDenied`) and its bots never take over;
  a result keeps its line. A caller who is not the owner is `PermissionDenied`; the owner itself, or a guest with no
  seat in the room, is `InvalidArgument`.
- **A kicked guest never comes back to that room**: `JoinRoom` and `Rematch` are `PermissionDenied`, `Play` never
  routes it there, `GetCurrentMatch` never answers it, and the chat refuses its messages ([chat](chat.md)). Its stream
  hears `MatchState.kicked`, and its page goes home. Nothing follows it to another room.
- `matches.room_guests` keeps each room's guests (room, guest, `arrival`, `kicked`), written whole at a keep when they
  changed, deleted with the room's last match: the owner, the kicks and the leaves survive a restart. A room kept with
  none (before this table, or every guest gone): the boot reads its seats in their order.

## The owner's controls

There is one kind of room: every room opens with its countdown running. Its owner (above) has more controls in the
lobby, each `PermissionDenied` for anyone else, `FailedPrecondition` once the match plays. Each is a funnel step
([funnel](funnel.md)).

- `StopCountdown{match_id}` holds the countdown: the match never starts on its own, not even with every seat taken.
  `Play` sends no newcomer to the room; the list (`stopped`) and the link still do. `RestartCountdown{match_id}` runs
  the countdown again, whole, from now.
- `StartNow{match_id, bots}` starts the match with the guests seated and `bots` bots more, 0 up to the free seats
  (else `InvalidArgument`). The bots sit one at a time in the nation with the fewest seats, new nations drawn by the
  bots' rule while the room has room for them, so one guest and two bots play three nations of one. A nation no seat
  holds does not play: the match may have fewer nations and seats than its rules. Fewer than two nations is
  `FailedPrecondition`, and the room stays as it was.
- `ChangeSettings{match_id, settings}` gives the room's next match (the lobby counting down) a match length, a seat
  count, seats a nation, a bot difficulty, a map size and the knock-out's land, from the offer (`rules.TheOffer`). A value outside it is
  `InvalidArgument`; settings that would leave a seated guest without a seat (more nations seated, or more guests in a
  nation, than they allow) are `FailedPrecondition`, and nothing changes. Everyone in the lobby gets the state again.
- The settings live in the room's rules, kept in its `rooms` row with `stopped`: they survive a restart, and a rematch
  keeps them. A new room reads the rules table ([rules](rules.md)).
- `MatchState` carries `match_length`, `bot_difficulty`, `map_size`, `knock_out`, `stopped` and, for the owner while the
  room counts down, `offer`: every value it may pick. `ListRooms` shows a room's shape (seats, length, map), not how it
  plays: no bot difficulty, no knock-out.

| Setting | Offered |
|---|---|
| match length | 3, 5, 10, 15 minutes |
| seats / seats a nation | 4/1, 4/2, 6/1, 6/2, 6/3, 8/2, 8/4, 12/2, 12/3, 12/4, 16/4 (2 to 6 nations) |
| bot difficulty | easy, normal, hard |
| map size | tiny, small, medium, big, huge |
| knock-out | blank, to the taker |

## Map sizes

Each size plays its own board (`rules.Size.Board`): tiny `d150`, small `d120`, medium `d100`, big `d90`, huge `d79`
([the boards](../../countryclicker-frontend/docs/board.md)). The boot loads all five, and a kept room restores on the
board its row names; a room on a board the server does not hold is skipped ([below](#a-deploy-pauses-a-match)). Play opens its rooms on medium alone; it still
sends newcomers into an open room of any size, and the list shows each room's `map_size`.

A size changes in the lobby alone. The room moves to the new board: each nation is seated again on its flag's capital
there. A flag with no capital on the new board, or a capital that touches another nation's, is `FailedPrecondition`
(`match.ErrUnseated`) and nothing changes. The rematch keeps the size, and a restart restores it from the room's board.

A capital's shields count tiles, so they are the board's, never the rules table's (`ground.CapitalShields`):
`capital_shields` = ⌈50 × tiles / 27,259⌉, Capital Siege's 50 shields on `siege-1` scaled by the tile count.

| Board | Shields |
|---|---|
| `d150` | 14 |
| `d120` | 22 |
| `d100` | 32 |
| `d90` | 40 |
| `d79` | 50 |

The loot's knobs count tiles too but stay the table's, the same on every board (the owner's call, 2026-12-08): a bomb
clears the circle of `bomb_rings` (2) rings, 19 to 23 tiles inland, within `bomb_range` (5) steps; a spread takes `spread_rings` (1); an enclosure
fills `enclose_max_tiles` (30); a virus infects `virus_infections` (32) ([loot](#loot)). On a huge map a blast covers
less ground than on a tiny one.

`near_km` stays 1500 on every board: it is a distance, not a count of tiles.

`Offer.Allows` is the one check of whether a room may play a setting. Every option is free now; a paid option would
make the offer per room there.

## Names

`guests.SetName` reaches the seat of a room still counting down at once: the room sends its state again. A seat that
plays keeps the name it started with.

## The stream

`ListenForEvents{match_id}` sends the whole `MatchState` of the room's match first, then its result if the room has one,
then each `TileTaken`, `TilesClaimed`, `BombDropped` and `KnockedOut` (each with the land it cut off), a new
`MatchState` when the phase or the seats change, `MatchEnded` at the end, and a `Heartbeat`
every `streamHeartbeat`. `you` is the caller's seat, unset for a caller with no seat. `match_id` on the wire is always
the room's.

- **A listener 512 events behind is closed, not skipped**: its page reconnects and reads the state again. The room
  counts the listeners it cut, and the runner tells them to the rooms' observer, at most once a second (`ReportCut`:
  how many, and the backlog), which logs them at Warn and counts them (see [Logs and metrics](observability.md)). Copied
  from ClickPlanet's `inmemory_tile_storage/feed.go`.
- **Every event counts one** (`MatchEvent.seq`), ClickPlanet's rule for its map
  ([the map's version](../../backend/docs/map-version.md)), here for the room: `tell` raises one counter a room under
  the room's lock and stamps the event, whatever its kind. `version` counts only the changes of the map, so a
  `BoxLooted`, a `BoxesDropped`, a `RefillUsed`, a `MatchEnded` and a state carried none, and a page could not tell
  it held every event. The stream's first state and result carry the count as the stream opened (read under the same
  lock as the subscription is made), each later event the next one, and a heartbeat the count of the last event the
  stream sent. The count runs on across a room's rematches. It starts again from 0 with the server: every stream is
  cut then, and opens again with a state, so it needs no epoch. Nothing is told twice and nothing is kept: a page that
  misses one reads the state again. The page does not read it yet.
- **The time left, by the server's clock**: `MatchState.time_left` and `Heartbeat.time_left` are how long the phase
  still runs as the event is sent, to the countdown's end or to the match's (`rooms.Clock`). `ends_at` and
  `countdown_ends_at` are the server's own times, so a phone whose clock is wrong shows a wrong timer from them. Unset
  while the owner holds the countdown, and once the match ended. The page does not read it yet.

## A deploy pauses a match

The rooms play in the process's memory (`internal/matches/internal/rooms`), ticked every 100 ms by one runner. The same
runner keeps every room still to play in postgres every 2 s, and once more when the process stops (SIGTERM). It is
ClickPlanet's map pattern, copied: a flush every interval and a last one at the stop, and the pool closes only after it
(`cppg.CloseAfter`), since closers run before the runners stop.

**The keeps and the ticks run on two goroutines** of that runner, the shape of ClickPlanet's `Storage.Run` (its flush
loop, and its tally tick beside it): a keep waits for postgres up to 10 s, and on the tick's goroutine it stopped the
bots, the countdowns and the ends of every room for as long. At the stop the ticks end first, then the last keep
runs. One keep at a time (`keeping`, ClickPlanet's `flushing` lock): a keep reads each room under its lock and writes
with none held.

| Table (schema `matches`) | One row per | Holds |
|---|---|---|
| `rooms` | match | its `room` (the room's first match's id), board, phase (`countdown`, `playing` or `ended`), `time_left`, version, the rules in force for the match, `kept_at`. A room has one row, or two while a rematch lobby follows its result |
| `nations` | nation | its flag and capital. A room counting down writes its nations and players whole at each keep: seats come and go there |
| `players` | human seat | name, nation, guest, takes, `clicks` (the clicks its stock holds), its charges: `bombs`, `spread_clicks`, `enclosures`, `viruses`, `shields`, `refills` |
| `bots` | bot seat | name, nation, takes, `wait` (to its next turn), `clicks`, its charges as a player's |
| `room_loot` | match | the loot rules in force for the match |
| `shields` | tile with shields | its tile and count, a capital's or placed, written whole at each keep (until `20261218100000_shields`, a capital's were a column of `nations`) |
| `boxes` | box on the map | its tile, written whole at each keep |
| `viruses` | live virus | its seat, the tiles it infects, the infections made, `wait` (to its next spread), written whole at each keep |
| `tiles` | tile a take holds or a bomb, a cut-off or a knock-out cleared | the seat, NULL for a tile left neutral. A keep writes only the tiles changed since the last one; a failed keep's are written by the next. A capital no take has changed has no row. |

- **The clock pauses.** A room keeps the time it had left (`time_left`, a bot's `wait`), not a deadline. At boot,
  every kept room resumes with that time from the moment the server is back: the time the server was down is not
  played. Same for a countdown, for the next box (counted from the time played) and for each virus's `wait`.
- **The war is resumed**: every tile's shields, the boxes, each seat's charges, the viruses, the tiles cleared, the
  nations out (recomputed from the tiles: a nation knocked out holds none) and the end's reason. A room kept before the
  knock-out may hold a nation whose capital another holds: the next change of its match knocks it out. A room kept
  before `20261217100000_knock_out` plays `blank`; one kept before the cut-off may hold land cut off, which goes blank at
  its nation's next walk.
- **A result is resumed**, and its rematch lobby with it: a page that reloads reads them again. Its idle two minutes
  count from the boot. A room that closes (its last guest left before its match, or nobody read its result), a result
  a rematch's start ended, and a lobby its last guest left have their rows deleted by the next keep, in the same
  transaction as the other rows (the funnel's steps are in their own schema and stay). A closed room goes from memory
  only once its rows are gone.
- **A room that does not restore is skipped, and the boot goes on**: a board the server does not hold, a rule set or
  a seat that does not fit. `Load` restores each room apart, logs the one that fails at Error (the room, its matches,
  why), and gives its matches to the next keep to delete, with the room's guests. Until 2026-12-09 it failed the boot:
  with `restart: unless-stopped`, one bad row was a crash loop. ClickPlanet's lesson, copied: a missing rule set plays
  `default` and the boot goes on. A read of the kept rooms or of the guests that fails still fails the boot.
- **The page** reloads on the new boot id ([reload on restart](../../../docs/reload-on-restart.md)), calls
  `GetCurrentMatch` and listens to its match again.

## A new board

A new board renumbers every tile, so the rooms kept on the old one do not restore. The migration that brings the new
board deletes them all (`DELETE FROM rooms`, its rows of nations, players, bots and tiles with it): the deploy ends the
matches in play, their results and their lobbies, without a result. The pages reload on the new boot id, find no match
(`GetCurrentMatch`), and go home. `20261212100000_board_d100` did it for `small` to `d100`, and
`20261216100000_board_seats` for the seats that gave every board's missing countries a tile. The funnel's steps stay.

At most 200 rooms × 12 seats: a keep is seven statements in one transaction, whatever the count.
