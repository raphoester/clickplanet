# Arena battles: a battle on a fresh map

**A battle whose rule set has `arena.on` is an arena battle: it is fought on a fresh map, and the map from before comes
back, tile for tile, when it ends** (the owner, 2026-11-09). The replays, the map history and the clips skip it, by the
map each event names: the world's map before and after it joins up (see [The ledger's readers](#the-ledgers-readers)).

**An arena is a shell** (the owner, 2026-11-10). It switches the tile map that plays, which empties it, and it starts
the fresh map from a seed ([Seeds](#seeds)). It plays no game rule. Each rule a battle plays on the fresh map is a knob
of its own in its rule set, which plays on any map, the world's too: [the reach](reach.md), [the capitals' rules](capitals.md)
(the knock-out, fixed capital shields and the cut-off). **Capital Siege is one rule set**: `arena.on` on `siege-1`
(`arena.board`), the capitals seed, the reach, the knock-out, fixed capital shields and the cut-off, no bombs (`charges.bomb.off`), no enclosures
(`charges.enclose.off`), no spread (`charges.spread.off`), no rally (`charges.rally.off`), and tempo 1, the default
speed (see [Capital Siege's set](#capital-sieges-set)). Until 2026-11-10 the arena carried those rules, and a rule
could not be used in another mode or on the world's map.

Planet calls the fresh map an **arena**; the gamemaster calls the battle an **arena battle**. Planet never learns the
word battle: it opens and closes arenas by the ids it is given.

## The order

Day K ends as the arena battle starts (T1), and day K+1 starts as it ends (T2). The gamemaster's schedule, its
[plan tick](gamemaster.md#one-plan-a-tick) and its map tick run each second with no order between them, so **every
step waits on an answer kept in postgres, never on a time margin**. Each call answers at once; one cut by its timeout is
made again a minute later, and planet's swap goes on meanwhile:

| when | who | what | waits for |
|---|---|---|---|
| T1 | play_schedule | the antibot's `PlayRuleSet` of the arena battle's set; planet and the offers keep the set before | the clock |
| T1 | judge_battles | judges the battle once: `GetRuleSet(set).arena.on` and `capitals.knockOut` → `battle_modes` | the clock |
| T1 | play_scoring | `CloseRound` day K: scoring scores it on the real map → `scored_rounds` | the clock |
| ~T1+1 s | play_arenas | `OpenArena{arena_id, ends_at, rule_set}` → `opened_arenas` | day K answered (`scored_rounds` or `missed_rounds`), no arena before it still open |
| | planet | saves what changed to the world's map, keeps the arena, then plays the arena's empty map: new epoch, every stream cut | — |
| ~T1+2 s | play_schedule | planet's `PlayRuleSet` of the battle's set, decided at T1, then the offers' | the arena in `opened_arenas` |
| | play_scoring | `OpenRound` of the battle with `from_nothing`; its start is T1 | the arena in `opened_arenas` |
| any time before T2 | play_arenas | `MoveArenaEnd{arena_id, ends_at}` when the battle's end moved sooner → `opened_arenas.ends_at` | the arena in `opened_arenas`, its end kept not the battle's |
| T2 | play_scoring | `CloseRound` of the battle: scoring scores it on the arena, from nothing → `scored_rounds` | the clock |
| ~T2+1 s | play_arenas | `CloseArena{arena_id}` → `closed_arenas` | the battle answered (`scored_rounds` or `missed_rounds`) |
| | planet | deletes the arena's map, plays the world's again: new epoch, every stream cut | — |
| ~T2+2 s | play_scoring, tell_starts | `OpenRound` day K+1 on the world's map, `DayStarted` K+1 | the arena in `closed_arenas` |

**The one rule behind the waits is the plan's** (`moments.Plan`, which the Planner builds `With` the arena battles
kept): **nothing opens on the map while an arena battle that ended before it has its arena open** (`Plan.Waits`). It
holds a round's and a book's open (`DueAt`), the day told (`DayAt`, so `DayStarted` and the flag missions' draw come after
the map is back), a season's reset (`play_resets_usecase`: a reset before the restore would be undone by it) and the
next arena (`ArenasDueAt`). **Each wait is on the answer to a close, and every close is answered** (see [The gamemaster
as a reconciler](gamemaster-reconciler.md)): a round scoring never opened is answered missed, and an arena planet never
opened closes all the same, so nothing waits for ever. A battle's round opens only once the battle is judged, in the same tick (`Plan.Judged`
hands the judgement to the steps after the judge), and an arena battle's only once planet answered its arena opened
(`opened_arenas`): it counts from nothing, and it places only the countries whose players fought in it, by the tiles held on the arena when it ends and the tiles taken, or, when its set plays the knock-out, the flags still standing first ([Scoring](scoring.md#the-rules)). A plan built with no arena battles (the zero
`Arenas`, as `turn_query` builds it) waits for nothing.

**The battle's set plays on planet only once its arena opened** (`Plan.SetWaits`, asked by `play_schedule_usecase`; the
owner, 2026-11-10). A rule of the set plays on any map, so at T1 it would play 2 to 4 s on the world's map: a knock-out
there would clear a real country's land. Until the arena opened the antibot alone is called; planet keeps the set before,
and is called as soon as the arena is in `opened_arenas`, with the turn's decision time. The offers wait with planet
(2026-11-11), so a battle's boxes come with its map. Every battle's set waits for
its judgement the same way, a plain battle's for about a second. The arena's start freeze covers the moment between
the fresh map and the set: nobody plays the day's rules on it. A battle the plan has no round of (no season runs)
waits for nothing. At T2 the next set plays at once: the end freeze holds the arena until its map is back.

**Retries, crashes and restarts**: the judgement, the rounds scored or missed and the arenas opened and closed are rows; the steps
keep only what was answered in this process, so a boot calls again what is due, and planet keeps each arena by its id. A
call with no answer stops its step, and it and every one after it are made a minute later. **A swap cut by the call's
timeout (30 s) goes on**: planet runs the open, the close and the reset on a context detached from the request, so the
next call finds it done and answers it.

**An arena battle whose round never opened in scoring** (judged in its last second, or its open refused and the server
down at its end) no longer stalls the game: its close is answered missed, the arena closes (it never opened
either), and the day after opens on the world's map. Until 2026-11-10 its round was never scored, its arena never
closed, and every round, day and season after it waited for ever.

**An arena battle whose arena never opens** (judged too late, or `OpenArena` refused because it lands at or after the
battle's end) **gets no open in scoring**: planet answers `OpenArena` only once the map went blank, and the battle's
round waits for it. At its end its `CloseRound` is answered missed, the arena closes with the map left as it is,
and the battle scores nothing. Until 2026-11-10 its round opened at T1 with `from_nothing` all the same, so it was scored
from nothing on the world's map, and each country gained its whole land.

**An arena battle is judged once, as it starts, and kept** (`battle_modes`, enum `battle_mode`, with `knock_out`, whether
its set plays the knock-out, which picks its round's ranking): a set edited during the battle changes no judgement. **A battle that opens its book is plain** (`Plan.Judge`): the season's reset blanked the
map already, and an arena opened then would keep the old season's map aside. NotFound from planet is plain.

## Planet: the arena (`internal/planet/internal/arenas/`)

**One table keeps every map** (`tiles` and `landmasses`, keyed by `map`): `world`, the game's own (`clicks.World`), and
each open arena's, named by the arena's id (`arenas.ID.Map`). The tile map plays one at a time: memory holds it, the
flush writes it, and the boot loads the open arena's map, or the world's (`Arena.Played`), on the board its era names
(see [Boards and eras](boards-and-eras.md)). Nothing is copied: the
world's rows stay as they are while an arena plays, and a column added to a tile, or a remap of the ids, reaches every
map.

- **`OpenArena`** (`open_arena_usecase`) names the battle's rule set (`rule_set`). `arenas.Setups` reads that set, never
  the set in force (it plays only once the arena opened): its `arena.freeze` and its seed ([Seeds](#seeds)). A set planet
  keeps none of, or one that cannot play, is refused. Then, under the flush lock and the tiles lock, `Storage.Blank`
  saves what changed to the world's map (the tiles not flushed yet), and `Persistence.Open` keeps the arena (`arenas`,
  with its freeze), starts its map's era on the board its set names (`arena.board`, below) or the world's (`eras`, see
  [Boards and eras](boards-and-eras.md)) and writes the seed's tiles, laid on that board, in one transaction, and the
  arena's map plays on that board's ground. Memory is emptied as
  `Wipe` empties it: a new epoch and every stream cut, so every page reads the blank map again. **An arena opens once,
  never after it closed, never at or after its end, and never while another is open** (`Arena.Open`): a refusal is
  `FailedPrecondition`, logged at Error. An arena open already answers open.
- **`CloseArena`** (`close_arena_usecase`): under the same locks, `Storage.PutBack` runs `Wipe` on the arena's map in
  one transaction with the arena kept closed (`closed_arenas`). Only after the commit does the world's map play again,
  on the board of the world's era (`eras.Maps.Playing`: its era resumes, whatever board the arena played), read as the
  boot reads it (`Load`'s steps: every tile, every lock, each province settled), with a new epoch and every stream cut. **An arena that never opened closes too**, with the map left as it is, and answers closed, so day K+1
  never waits for ever. One closed already changes nothing, and answers closed again.
  The world's map is never an arena's (`ParseID` refuses `world`, `InvalidArgument`, and `Blank` and `PutBack` refuse
  it).
- **`MoveArenaEnd`** (`move_arena_end_usecase`, PR 2 of [An arena that finishes before its end](#the-prs-in-order),
  2026-12-07): the arena open ends sooner, as its battle's end moved. `Arena.MoveEnd` decides: only an arena open, only a
  sooner end, a time past too; the same end again changes nothing; a later end, an arena that never opened or one closed
  is refused (`ErrRefused`, `FailedPrecondition`, logged at Error). `Store.MoveEnd` keeps it (`planet.arenas.ends_at`),
  so a boot reads the moved end, then `InPlay.Move` ends the arena in memory: the end freeze starts at the arena's
  freeze before the new end, so **an end within the freeze (8 s) or past freezes the map at once**. A finished arena
  moves its end and stays frozen. No ledger event, no outbox: the gamemaster calls it again until it answers.
- **Three calls on planet's `InternalService`** (`open_arena_handler`, `close_arena_handler`,
  `move_arena_end_handler`); the open and the close each run on a context detached from the request
  (`context.WithoutCancel`): a caller that gives up never stops a swap halfway. Planet orders
  them under the map's locks. Until 2026-11-11 they were one ordered command stream, `commands:planet.v1.ArenaCommand`,
  answered by `ArenaOpened` and `ArenaClosed` through planet's outbox, which went with them.
- **Neither writes a ledger event.** The ledger keeps the battle's takes as any other, each naming its map, the arena's
  (see [The ledger's readers](#the-ledgers-readers)).
- **The viruses stay with their map**: the world's are saved with its tiles as the arena opens and spread again once the
  world's map is back; the arena's go with its map (see [The virus](virus.md)). **So do the mines**: the arena's map has
  none, and the world's come back with it (see [The mine](mine.md)), **and the traps** (see [The trap](trap.md)). **A rally is no map state**: its ring is a place on
  the globe and a time, and lasts through the open and the close to its end (see [The rally](rally.md)).
- **The freeze**: while an arena is open, every play (Click, DropBomb, PlaceShield, UseRefill, UseVirus, LayMine, LayTrap, CallRally, the boxes'
  ClaimBox, and the quizzes' OpenQuiz, AnswerQuiz) is refused, and no virus spreads, with a `FrozenRefusal` for the battle's `arena.freeze` after the map went blank and from it
  before the battle's end until the map is back (`Opening.Freezes`, read through `InPlay`, an atomic pointer loaded at
  boot). The freeze is the opening's, read from the battle's set as it opened and kept in `planet.arenas.freeze_ms`, so
  a boot keeps it; `InPlay` reads no rules.
  Only the freeze interceptors refuse: planet's, and the offers', which ask planet's `GetFreeze` on each claim,
  opening and answer, since only planet knows an arena's freeze (see [The offers](bonuses.md#the-freeze)). `GetBudget` does not say it, since a page that reads `frozen` locks its clicks
  until it reads the budget again; a click refused shakes as a throttled one. The start's freeze also outlasts GetMap's
  5 s cache.
- **A deleted account** (`anonymize_takes_usecase`) is taken off every map, in memory and then in postgres
  (`Storage.ForgetHolder`), so the world's map played again names it no more.

## The board an arena plays (`arena.board`)

**A rule set's `arena.board` names the board its arena's map plays** (PR 3 of [Boards](../../../docs/boards.md),
2026-11-18): empty, the board the world plays. `default` names none, or every arena would play it (`InDefault`), and a
set refuses a board this build does not carry (`cpboards.Named`), as it is saved and as it is read. `arenas.Setups`
resolves the board as the arena opens (`eras.Grounds.Named`): one planet keeps no row of, or this process does not
carry, refuses the open (`ErrRefused`, `FailedPrecondition`), and the world's map stays as it is.

- **The arena's era is on that board**, from its open (`eras`), so its rows, its events and the stream's opening
  heartbeat name it; the world's era is not touched, and **the world's resumes at the close**: `PutBack` plays the world
  on its era's board again.
- **Every rule reads that board while the arena plays**: the tile map swaps the ground in play with the stage
  (`clicks.Played`): its tile count, neighbours, borders, bridges (the reach), capitals (the knock-out, the fixed
  shields) and spacing (a bomb's radius, a rally's ring). **The seed is laid on it**: the capitals pattern starts each
  country on that board's capital.
- **Pages reload during the freeze**: an open cuts every stream, and a page whose stream opens on another board than
  it drew reloads (see the frontend's [The board the page draws](../../frontend/docs/board-reload.md)), within the
  8 s of the arena's start freeze, which outlasts `GetMap`'s 5 s cache. **Rehearsed on `siege-1`** (2026-11-18, the
  local stack, Capital Siege's set as the owner saves it, a page and one framed as on CrazyGames): the arena opened 1.6 s
  after T1, planet played the set 1 s later, both pages reloaded inside the freeze, and each reloaded again about a
  second after the close; the day's reveal, the battle's start and its debrief all played after the reloads.
- **A play in flight as an arena opens on another board** lands on the arena's map by its id: it passed the freeze
  interceptor before the blank, and its write waits for the swap (`Storage.During`). On the blank map that is a take
  of another place, as the gap at T1 already lets through; at the close the end freeze holds every play.
- **The world's readers keep the world's board**: the replays and the map history keep the world's events on the
  board of each of its eras, and the arena's events name the arena's map and board, so nothing of it is drawn on the
  world (see [The ledger's readers](#the-ledgers-readers)). The vandal squad waits for the world's map: `GetTiles`
  names the board in play.

Capital Siege's set names `siege-1` (PR 5 of [Boards](../../../docs/boards.md), 2026-11-18), saved in production on
2026-11-19: see [Capital Siege's set](#capital-sieges-set).

**The world's switch of board waits for no arena** (PR 6): `SwitchBoard` is refused while an arena plays, read under
the map's locks, and an arena that opens after the switch plays its set's board, or the world's new one when its set
names none (see [Boards and eras](boards-and-eras.md#the-worlds-switch-of-board-switchboard)).

## Seeds

**An arena's fresh map starts from a seed its rule set names** (`seed`, a `oneof` of patterns; the owner, 2026-11-10).
The arena defines the contract and knows no pattern (`arenas.Seed`: `Tiles() []clicks.StartTile` and `Seats()
[]clicks.Capital`, the capitals it gives flags with no ground; `arenas.Seeds`: `SeedOf(ctx, cprules.Set, ground)`). The
patterns are in `internal/planet/internal/seeds/`: `seeds.Part` reads the set's pattern, and `seeds.Catalog`, built
with the flags on a pin (planet's catalog, read as the arena opens), lays it on the board (`seeds.Ground`: the board and
the flags on a pin). A failed read of the pins refuses nothing: the open is asked again.

- **`capitals {shields}`** (`seeds.Capitals`): each capital, held by its country, with `shields` shields (0 to 255,
  past `charges.shield.perTile`). `default` holds `shields` 100. The capitals are the map's (`clicks.Capitals`, from
  `/map`'s `capitals-<hash>.json`): each country's tile nearest its capital city, picked by the map generator (see
  [`/map/README.md`](../../../map/README.md)). Planet keeps the 235 of the flags a player can play for. **A sold flag**, which
  has no ground of its own, **gets a seat**, the land tile nearest its pin, with the
  same shields, kept with the map and played as its capital (see [The seats](capitals.md#the-seats)). No ledger event
  and no holder: no player took them. A one-tile province held whole settles locked to its holder, as at boot.
- **A new pattern** is a message in `Seed`'s `oneof`, a type in `seeds` and one case in `seeds.Part`. The arena does not
  change. A set that holds the pattern default holds is overlaid value by value; a set that holds another plays its own
  alone (`cpproto.Overlay`, pinned in its tests).
- The seed is written **in one transaction with the arena kept** (`open_arena_usecase`'s keep), its seats with it
  (`Storage.Blank`'s `seats`, `planet.seats`), then memory is filled from it as the boot does. Before 2026-11-10 the arena's rows waited for the next flush: a crash in between would have
  booted an arena with no start.

## The rules a fresh map is played with

Each is a knob of its own, read from the rules in force, on whatever map plays:

- **The reach** (`reach`): a take lands only next to the flag's land or across a bridge from it. See [The reach](reach.md).
- **The knock-out** (`capitals.knockOut`), **fixed capital shields** (`capitals.fixedShields`) and **the cut-off**
  (`capitals.cutOff`): see [The capitals' rules](capitals.md).
- **The page** learns them from `GetChargeRules` (`reach`, `knock_out`, `capital_shields_fixed`), read again on
  `rules_changed`: see the frontend's [The reach](../../frontend/docs/reach.md) and
  [The capitals](../../frontend/docs/capitals.md). No map read says whether the map is an arena's: `GetMapResponse.arena`
  went with slice 5 (field 6 reserved), as nobody read it.

## An arena that finishes before its end (`arena.endsWhen`)

**A battle can end before its end time when its arena's game is over under its rules** (the owner, 2026-12-07). The
first case: Capital Siege ends when one flag or none still stands. Capital Siege of 2026-11-14 was won at 19:54 and ran
empty to 21:00.

**The arena decides that its game is over; the gamemaster only hears that it finished.** Planet says no winner and no
reason, and the gamemaster learns no knock-out: it ends the battle whatever the reason. The winner stays scoring's (the
knock-out ranking, see [Scoring](scoring.md#the-rules)).

- **The knob**: `arena.endsWhen`, `ARENA_END_TIME` (default's, migration `20261207172229_arena_finish`) or
  `ARENA_END_LAST_FLAG_STANDING` (`planet.v1.ArenaEnd`; the backoffice's switch "Ends when one flag stands"). A rule
  object in `arenas` (`Rules.EndsWhen`, `Rules.Over`). A set that holds the last flag standing without `arena.on` and
  `capitals.knockOut` is refused at the save. It is off in every set: the operator turns it on in `capital-siege` (PR 5).
- **Who stands**: every flag on the map, each capital not out, a sold flag's seat too, whether anybody plays for it or
  not: every capital is seeded at the open (`clicks.Standing`, `CapitalPlay.Standing`, `Storage.Standing`).
- **When it is over**: one flag or none stands, after a knock-out (`Rules.Over`: `Out > 0`). An arena that opens with
  one capital or none never had a knock-out, so it never finishes early. The battle still ends at its end time anyway.
- **The finish** (`finish_arena_usecase`, the runner `planet-arena-finish`): a take that knocks a flag out lights a
  signal (`Storage.KnockedOut`, as the mines' fuse), and the runner asks at once, and each second all the same for a
  failure the signal no longer says. It reads the rules in force, then the arena that plays (`Store.Playing`), and
  `Arena.Finish` decides: once, only while the arena is open, never in its start freeze nor in its end freeze. In one
  transaction it keeps the arena finished (`planet.finished_arenas`, one row per arena) and records
  `planet.v1.ArenaFinished{arena_id, finished_at}` in planet's outbox (`planet.outbox`, relayed by `planet-outbox` to
  `events:planet.v1.ArenaFinished`). Then the map freezes (`InPlay.Finish`) and every page's stream hears
  `arena_finished` (`PlanetEvent.arena_finished`, a new field of the stream's `oneof`, the same `ArenaFinished`).
- **The freeze lasts until the close**: every play is refused, as in the end freeze (`InPlay.Freeze`). A boot reads the
  arena finished (`Store.Playing`) and keeps it frozen.
- **Why the outbox**: a lost `ArenaFinished` leaves the battle running on a frozen map until its end time. The
  listeners are idempotent: the gamemaster ignores a finish of an arena that no longer plays (PR 3).
- **The page** (PR 4): "The battle is over" at once, the map shown frozen until the close, the countdown on the
  moved end (see the frontend's [Battles](../../frontend/docs/battle.md#the-start-moment-and-the-end)). Since PR 3 the
  battle ends 30 s after the finish.

### What is left on purpose

- **Between the knock-out and the finish** the runner reads postgres and writes one transaction, a few milliseconds in
  which a play still lands. With the reach, a flag that is out reaches nothing, so only the flag still standing plays.
- **A finish and a close at one moment**: the finish reads the arena open, the close commits, the finish keeps its row.
  The `ArenaFinished` names an arena that closed, which the gamemaster ignores; `InPlay.Finish` freezes only the arena
  open.
- **A stream opened after the finish** does not hear `arena_finished`: the page learns the end from the battle's moved
  end (PR 3 and 4).

### The PRs in order

1. **Built (2026-12-07)**: the knob, the finish kept once, the freeze, `ArenaFinished` through planet's outbox,
   `arena_finished` on the stream, the backoffice's switch.
2. **Built (2026-12-07)**: `planet.v1.InternalService/MoveArenaEnd{arena_id, ends_at}` (see [Planet: the
   arena](#planet-the-arena-internalplanetinternalarenas)). Planet accepts only a sooner end; one within the arena's
   freeze (8 s) or past freezes the map at once. The gamemaster's reconciler, each pass, sends the battle's real end
   (the sooner of the entry's end and the season's end) when it differs from the end planet answered it keeps
   (`opened_arenas.ends_at`, see [Gamemaster: the arena battles](#gamemaster-the-arena-battles-internalgamemasterinternalarenas)).
   It closed two gaps: an arena battle ended early had no end freeze, and a season end moved during one started its
   end freeze late. It is the one path of every early end. **The operator no longer brackets an early end with a plain
   entry of `frozen`**: an `EditEntry` that ends a battle sooner freezes its arena from 8 s before the new end.
3. **Built (2026-12-07)**: the gamemaster hears `ArenaFinished` (its first subscription, group
   `gamemaster-arena-finishes`) and moves the running battle's entry end to `finished_at` + 30 s
   (`gamemaster.arenaFinishGrace`), only ever sooner, and ignores an arena that no longer plays. Everything after it
   plays as today: `BattleEnded`, scoring, `CloseArena`, and the day after through `endedEarly`, which needed no change:
   a battle at the cutoff that finishes early starts the next day at its end too (pinned in `arenanight`). See the
   gamemaster's [An arena that finishes early](gamemaster.md#an-arena-that-finishes-early).
4. **Built (2026-12-07)**: the frontend shows "The battle is over" at once on `arena_finished` for the battle on
   screen (the arena's id is its round), shows the map frozen until the close starts another epoch, and the countdown
   follows the moved end. A page opened after the finish relies on the moved end; `GetBudget` does not say an arena's
   freeze, so its clicks are refused as in an end freeze.
5. **Designed**: the operator's step: `arena.endsWhen` `ARENA_END_LAST_FLAG_STANDING` in `capital-siege`.

Out of scope: the season's finale (it is no entry), and any "X wins" moment.

## Capital Siege's set

`capital-siege` in production (saved by hand, not scheduled): tempo 1, the default speed, and urf's other values (boxes
and quizzes, its shield and welcome values, flags locked), plus `arena {on, freeze 8s, board siege-1}`,
`seed.capitals.shields` 50, `reach`, `capitals {knockOut, fixedShields, cutOff}`, `charges.bomb.off`,
`charges.enclose.off`, `charges.spread.off` and `charges.rally.off`. Its toll starts at 30% of the map (0.3 → 1.5×,
0.4 → 2.5×, 0.5 → 4×). The offers' set of the same name grants no spread clicks, no enclosures, no bombs and no rally
(`kinds.spreadClicks`, `kinds.encloseClicks`, `kinds.bomb` and `kinds.rally` 0, since a box of them would pay nothing),
and the boxes offer one every 20 to 40 s.

**Tempo 1, the default speed** (the owner, 2026-11-21): a check before that day's battle found production playing tempo
1 while this doc said urf's tempo 3, and the owner kept tempo 1.

**On `siege-1`, with no spread** (PR 5 of [Boards](../../../docs/boards.md), the owner, 2026-11-17). On 260,503 tiles the
unlimited spread of 2 rings (19 tiles a click) was inflation on purpose, to fill the map fast, and its animation spammed
the screen. `siege-1` has 27,259 tiles, 79 km apart: with no spread, 15 players at a click a second fill it in about 30
minutes, and France is about 100 tiles. `charges.spread.off` keeps the spread clicks a player brought from the world for
after the battle ([Spreads off](spread.md#spreads-off-chargesspreadoff)); without it they still spread there.
- **XP from a battle drops to a tile a click** (about 19 a click before, at a disc of 2 rings): progression counts every
  `TilesTaken`, an arena's too, a tile each ([Levels](levels.md)), and a spread's tiles counted one each. A flag's mission
  counts nothing in any battle; a player's missions run as the battle's set says (`missions.off`, off in every battle
  set kept on 2026-12-02). Wanted (no inflation); players will notice.
- **Capital shields stay at 50.** The march to a capital is about a third as many tiles as on `earth-1`; the owner
  decides after the first battle on `siege-1`.
- **No rally** (the owner, 2026-11-18). A ring is `charges.rally.rings` × the spacing of the board in play: `default`'s
  36 since the world moved to `earth-2` is about 470 km on the world (13.1 km tiles, the size of France) and about
  2,860 km on `siege-1` (79.4 km tiles), most of Europe at half a click. `charges.rally.off` refuses every call and keeps
  the rallies held ([Rallies off](rally.md#rallies-off-chargesrallyoff)); the offers' `kinds.rally` 0 keeps boxes from
  drawing one that would pay nothing. Until then the set inherited `default`'s rally, and a box drew one in about 1 of 5.

**The cut-off** (the owner, 2026-11-19): a take that cuts a flag's land from its capital clears the land cut off, so a
flag holds one land around its capital, joined over its bridges (see [The cut-off](capitals.md#the-cut-off-capitalscutoff)).
With the reach, a march on a capital is a corridor the enemy can cut behind it.

**Saved on 2026-11-19**, once the cut-off was deployed (#907), and read back with `planet_get_rules` and
`bonuses_get_rules`. Until then planet's set still held the `spread` overrides (`clicks` 50, `rings` 2, `unlimited`) and
no `arena.board`, `charges.spread.off` or `charges.rally.off`, and the offers' set no `kinds.rally`, so the battle
would have played the world's board with the unlimited spread. `SaveRuleSet` has no dry run and replaces every value of
the set, so a change carries the whole set; `capital-siege` does not play between battles, so a save changes nothing on
the map, and a set that cannot play is refused with every reason, which is the check. Planet's `capital-siege`:

```json
{"clicks":{"tempo":1},"toll":{"steps":[{"share":0.3,"slowdown":1.5},{"share":0.4,"slowdown":2.5},{"share":0.5,"slowdown":4}]},
 "allegianceLocked":true,"arena":{"on":true,"freeze":"8s","board":"siege-1"},"seed":{"capitals":{"shields":50}},
 "reach":true,"capitals":{"knockOut":true,"fixedShields":true,"cutOff":true},
 "charges":{"spread":{"off":true},"bomb":{"rings":8,"off":true},"enclose":{"maxTiles":500,"held":8,"off":true},"shield":{"held":75},
            "rally":{"off":true}}}
```

The offers' `capital-siege` (`bonuses_save_rule_set`), which weighs `spreadClicks`, `encloseClicks`, `bomb`, `virus`,
`mine` and `rally` 0:

```json
{"kinds":{"refill":1,"spreadClicks":0,"encloseClicks":0,"bomb":0,"shields":1,"virus":0,"mine":0,"rally":0},
 "spread":{"maxPerBox":25},"enclose":{"maxPerBox":5},"shield":{"minPerBox":20,"maxPerBox":44},"gates":{"on":false}}
```

The boxes' and the quizzes' sets of the same name need no change: they hold nothing of the spread or the rally. A
newcomer's welcome box is a spread, so in the battle it pays nothing, as it did since 2026-11-13. The antibot's set and
the teaser's cards name neither. A virus or a mine a player brought from the world still plays in the battle: neither has
an `off` knob, and the offers weigh both 0.

**Capitals start with 50 shields** (saved in production on 2026-11-13). A simulation with production's battle numbers
let the first knock-out wait 20 to 36 minutes with 100, and knocked a flag out after 1 to 4 minutes with 25.

**No enclosures** (the owner, 2026-11-13): with a spread of 19 tiles a click, an enclosure is useless, and turning
enclose on turns the free spread off for that click, which confused players. Until then the set played
`charges.enclose.maxTiles` 500, and the offers weighed `encloseClicks` 2 against 1 for refill and shields.

**Why it had a spread** (the owner, 2026-11-12, until PR 5): the point of the mode is eliminations, and the full map
felt far too slow in a test.
With a pool of 50 and up to 25 a box, only 7-15% of clicks spread, about 1.3 new tiles a click: 15 players at 1 click a
second, nobody fighting, would fill the 260,503 tiles in about 3.7 h, and a battle lasts 2 h. Unlimited with 2 rings is
about 19 new tiles a click, so the same 15 fill it in about 15 minutes. Until then it played a pool of 50
(`charges.spread.clicks`), up to 25 a box (the offers' `spread.maxPerBox`), weighed 2 against 1 for refill, enclose and
shields. Since 2026-11-11 the boxes, the welcome and what a box grants are in the offers' set of the same name, which their
migration copied from planet's (see [The offers](bonuses.md#where-the-sets-came-from)), and since 2026-11-13 the quizzes
in the quizzes' set of the same name. Its antibot
set of the same name exists. Every value is edited on the backoffice.

## Gamemaster: the arena battles (`internal/gamemaster/internal/arenas/`)

- `judge_battles_usecase` (the first step of `gamemaster-plan`, each second): judges the battle that runs
  (`Plan.Unjudged`, `Plan.Judge`, `rpc_planet_arenas`' read of `GetRuleSet`), once.
- `play_arenas_usecase` (the second step of `gamemaster-maps`, each second): calls each arena command due
  (`Plan.ArenasDueAt`) until planet answers it, by time, a move before a close and a close before an open at one
  instant (`rpc_planet_arenas`), and keeps the answer right after the call (`opened_arenas` with the end planet was told,
  `closed_arenas`). An open names the battle's set (`ArenaCommand.Set`, `OpenArena.rule_set`). A refusal is kept for
  the process: a refused open's round never opens.
- **The arena's end follows the battle's** (PR 2, 2026-12-07): while an arena is open and not closed, `ArenasDueAt`
  asks `MoveArenaEnd` whenever the battle's end (the entry's, cut by its season's, `Battle.EndsAt`) is not the end kept
  in `opened_arenas.ends_at`. The open keeps the end it sent (`KeepOpened`), a move answered keeps the new one
  (`KeepEnd`), so a call lost or a boot fixes itself on the next pass, and nothing is called while they are the same.
  A move is one call per end (`ArenaKey.EndsAt`): an end moved again is a new call. A refused move holds nothing back.
  An arena opened before the column (migration `20261207175728_opened_arena_ends`) has no end kept, and is told its
  end once, which planet answers as no change.
- `play_schedule_usecase` asks the planner whether planet's set waits (`Planner.SetWaits`, `Plan.SetWaits`) while
  planet has not played the turn's set, and only for a battle's turn.
- `postgres_arena_store` over `battle_modes`, `opened_arenas` (with `ends_at`) and `closed_arenas`, read in one statement
  (`ArenasKept`, the ends in `ArenasKept.Ends`);
  `moments.Plan` reads them with what scoring answered (`Kept`).

## The ledger's readers

**The replays, the map history and the clips skip an arena: the world's map before it and after it joins up** (the
owner, 2026-11-10; slice 5). A replay of the battle itself is not built. No ledger event marks the open or the close,
and no copy of the ledger is made: **every event names the map it was made on** (`ledger_events.map`, and its board;
see [Boards and eras](boards-and-eras.md)), so a reader keeps the events of the map it reads. Until 2026-11-17 the
readers told an arena's events apart by time, after its open and before the second it closed (`arenas.Stretch.Holds`,
`arenas.Played`): the migration that made the column read those windows one last time.

- **World readers keep only the world's events**, on the board the world plays:
  - `GetReplay` (`replay_usecase`, `ledger.Footage`): no scene of an arena, so each tile opens on the world's flag and
    the replay plays straight through the battle. **While an arena plays** (the stage that plays is not the world's),
    it rewinds from the world's map as postgres keeps it (`Storage.Kept`: the world's rows on a board of their own,
    exact from the open on, since no flush writes them). The answer lists each stretch of the window
    (`GetReplayResponse.asides`, `ReplayAside {opened_at, closed_at}`, no close while it plays), from planet's own rows
    (`arenas.opened_at`, `closed_arenas.closed_at`, `postgres_arena_store.Stretches`). The clips' replay, cast window
    and history read it; so does the backoffice's replay file.
  - `GetMapHistory` (`history_query`, `ledger.History`): the frames stand still over the battle, and no hit counts its
    fighting. It feeds the clips' sagas and chapters, and the gamemaster's `GetSeasonReplay` (the `/archive` replay and
    heatmap). An arena finale's 10-second replay shows the world's map standing still.
  - `GetRecentMapHistory` (`recent_history_query`, `ledger.Rewind`): the frames stand still over the battle, as
    `GetMapHistory`'s, and while an arena plays it rewinds from the world's map kept, as `GetReplay` does. The players'
    videos read it (see [The map's last 24 hours](recent-map-history.md)).
  - `GetLedger` (`changes_query`, in SQL, `map = $5 AND board = $6`, so a page still holds 20,000 events): the clips'
    cast names nobody for a take in an arena, and the backoffice Home counts no battle's change as won or lost.
  - `RevertPlayer` (`ledger.Undoing`): an arena take is none of the world's map, so a revert after a battle never
    blanks a world tile its flag happens to wear. **Refused while an arena plays** (`ErrArenaPlays`,
    `FailedPrecondition`): `Forget` hides by position, and would hide the world's takes the revert did not undo.
- **Map-that-plays readers keep the events of the map on screen** (`Storage.Stage`): `GetTileHolder` (`holder_query`)
  and `GetProvince`'s last fortify (`province_query`). While an arena plays, a capital nobody took there names nobody;
  after it, no arena take names a holder.
- **The clip generator tells no round that ended in a stretch** (`roundStoryOf`, from the replay's `asides`): its
  fighting is in none of the replay, and the 3 hours before its end are the world's takes from before it.

**What counts takes sees the arena's**, as the world's: scoring's round numbers (`GetRound`, Battle Top 1-3, the
chat's podium) and season standings, progression's `tiles_taken`, streaks, fortifies and takes by country, the Hall of Fame's
totals (`GetLedgerTotals`), `TopPlayers` and `FindPlayers`' takes, the antibot and the alerts' attack pings, and a player's missions when the battle's set keeps them on
(`missions.off` unset): a take for the flag is a take for the flag on any map, and a mission drawn on the arena's map
names a flag or a country the world's map has too; a target gone from it lapses a day after its draw (see
[Missions](missions.md)). The flag missions count none: a fact counts only inside a day, and a battle is no day.

## Known gaps

- **At T1, about 2 to 4 s** between the cutoff and the blank: clicks land on the real map after day K was read. They
  stay on the world's map, and count as no gain.
- **At T2, about 2 to 3 s** between the restore and day K+1's open: clicks become part of K+1's start.
- **An operator's paint during an arena** is lost with it.
- **`TopPlayers` and `FindPlayers`' tiles held** match each tile's last take in the ledger to the map that plays, arena
  takes included: just after a battle, a tile the arena's taker's flag also wears on the world's map counts as held.
  Telling them apart would take the arenas into `find_players_usecase`, past five ports.
- **A set with `arena.on` on a plain entry** plays its rules on the real map: nothing blanks, since only a battle is
  judged.
- **An arena battle in a break**, when no season runs, is no round and is not judged ([the
  gamemaster](gamemaster.md)), so no arena opens and its set plays on the world's map as a plain entry's does, the
  knock-out included. Met in the rehearsal of 2026-11-18, whose local stack had no season; production's battles run
  inside a season.
- **A set with `arena.on` and a freeze of 0**: the fresh map plays the day's rules for the second before planet plays
  the battle's set.
- **The knock-out without the reach**: a flag that is out can still take tiles. With the reach, a flag with no land
  reaches nothing. Fix it when a mode needs it: the allegiance refuses a take for a flag that does not stand.
- **An end moved sooner less than a second before it**, or while planet does not answer: the arena freezes once the
  move lands, at the next pass (each second) or a minute later. Until 2026-12-07 (PR 2) planet kept the end it was told
  at the open: an arena battle ended early had no end freeze, and took clicks under the next turn's set for a second or
  two (the operator bracketed the end with a plain entry of `frozen`); a season end moved during one started its end
  freeze late.

## Tests

The moved end (2026-12-07): `arenas`' `arena_test.go` pins a sooner end moved, a past one too, the same end changing
nothing, a later one refused, one never opened or closed refused, and a finished arena that moves; `in_play_test.go` an
end within the freeze or past that freezes at once, another arena's end, and a finished arena that stays frozen;
`StoreContractSuite` the moved end read back by `Find` and `Playing`, finished, on memory and postgres;
`move_arena_end_usecase` the end kept and frozen from its freeze, at once within it or past, a later end refused, the
same end again, an arena never opened or closed, a finished arena, a boot that reads the moved end, and a failed keep
that freezes nothing; `move_arena_end_handler` each code. In the gamemaster, `moments`' `arenas_test.go` pins no move
for an end kept, a move for an entry ended sooner and for a season end moved into the battle, a move before the close,
the end of an arena kept before the column told once, and none once closed; `play_arenas_usecase` no call while the
end is the same, an `EditEntry` sooner and a season end moved each sent once and kept, a boot that calls nothing, a move
planet did not answer made again a minute later, and a refused move that holds back no close; `StoreContractSuite` the
end kept at the open and at a move; `rpc_planet_arenas` the move in planet's words.

The finish (2026-12-07): `arenas`' `rules_test.go` pins the knob (default's time, an unset end refused, the last flag
standing refused without the arena or the knock-out) and `Over`; `arena_test.go` a finish once, while open, outside
both freezes; `in_play_test.go` the freeze from the finish to the close, and at boot; `StoreContractSuite` the finish
kept once and read by `Playing`, on memory and postgres; `inmemory_tile_storage`'s `knock_out_test.go` the standing and
the signal after a knock-out; `finish_arena_usecase` the finish with its event and its freeze, once, none while the
game is not over or in a freeze or with no arena, a failed keep that freezes nothing and is asked again, and the freeze
after a boot; `notices`' and the sink's tests `arena_finished` on every stream.

Slice 5 (by column since 2026-11-17): `arenas`' `maps_test.go` pins the asides of a window;
`StoreContractSuite` the stretches of every arena that opened. `ledger`'s `history_test.go`, `footage_test.go` and
`ledger_test.go` pin a battle's takes and knock-out, named on its map, on no frame, no hit, no scene and no run; `replay_usecase` a replay across an arena and one while it plays, rewound from the world's map kept
(`inmemory_tile_storage`'s `kept_test.go`); `revert_player_usecase` the refusal and a revert after a battle that blanks
no world tile; `history_query`, `changes_query`, `holder_query` and `landmass_query` the same on postgres, with their
plans; the handlers the asides and the `FailedPrecondition`; the frontend's `round.test.ts` no round story in a stretch.

The shell (2026-11-10): `arenas`' `seed_test.go` pins a failed read of the set that is no refusal; `arena_test.go` and `in_play_test.go` the opening's own freeze; `seeds`'
`seeds_test.go` default's capitals, the pattern held alone, the bound, and a default with no
pattern; `cpproto`'s `overlay_test.go` a oneof case merged with the same and played alone over another;
`open_arena_usecase` opens seeded and frozen as the battle's set says (its own shields too) and refuses a set planet
keeps none of;
`postgres_arena_store` keeps the freeze. In the gamemaster, `moments`' `arenas_test.go` pins the set that waits for its
judgement and for its arena opened, and a turn of no battle that waits for nothing; `play_schedule_usecase` the antibot
called at T1 and planet once the wait ends with the turn's decision time, a plain turn never asked, a wait that calls
the antibot once, and a failed read that calls nothing.

Slice 3: `clicks`' `knock_out_test.go` pins the rule and the standing; `inmemory_tile_storage`'s `knock_out_test.go`
the take of a capital that clears the flag's other tiles in one change after the take, the taker keeping the capital,
a flag out once, a blank capital that still falls, nothing on the world's map, an enclosure that knocks out once its
pocket is written, the flag out saved by the flush (again after a failed one) and read at boot, and gone with its
arena; `postgres_tile_store`'s `knockouts_test.go` the rows of each map, kept once, deleted by a wipe, none on the
world's; `ledger_test.go` the event's entry, takes and scenes, and `Recording`
noting it after the take; the relay's `FlagKnockedOut`; the stream's sink and `GetMap`'s out flags;
`allegiances`' arena rule and `Book`.


Slice 2: `arenas`' `reach_test.go` pins a take next to the land, across a water with a coast held (a bridge since
2026-11-11), refused across one without, no reach outside an arena, and a spread past the tile taken or from a struck one; `rules_test.go` the capital
shields of default and their bound. `inmemory_tile_storage`'s `capitals_test.go` pins the start kept with the arena
before any flush, none when keep says no, no shield on a capital in an arena but one on the world's map, a fortify
that skips a capital, the map's `Arena`, and `HoldsAny`; `postgres_tile_store`'s `maps_test.go` an `Open` in keep's
transaction and none when keep refuses or fails. `open_arena_usecase` opens with each capital and its shields;
`reach_click` refuses before the inner click; `throttle_test.go` keeps the token of three clicks out of reach over
HTTP; `click_handler` answers the `ReachRefusal`; `spread_click` takes only the neighbours in reach. The shipped
`bridges` and `capitals` are pinned in `embedded_board`'s `bridges_test.go`.

Slice 1:

`arenas`' tests pin the id, an arena opened once and refused closed, ended or beside another, closed once whether it
opened or not, and the freeze's two windows; `close_arena_usecase`'s each close answered, the map left as it is for one
never opened; `open_arena_usecase`'s an arena opened once; `open_arena_handler`'s and `close_arena_handler`'s each code,
and a swap that goes on when the caller gives up; the arena part (default never plays in an arena, a freeze past 30 s
refused); `StoreContractSuite` on memory and postgres. `inmemory_tile_storage`'s `arena_test.go` pins the world's map
saved with the tiles not flushed yet, the arena's map saved apart, the world played again tile for tile with shields,
holders and locks, the arena's rows deleted, a holder forgotten on the world while an arena plays, the new epoch and the
cut streams; `postgres_tile_store`'s `maps_test.go` each map's rows apart, a wipe of one map, a holder forgotten on
every map; the migration's test every row kept before it as the world's, and its way back. The use cases' tests run the
real storage. In the gamemaster, `moments`' `arenas_test.go` pins the judgement, the waits, the battle's round that waits for its arena
opened, a battle whose arena never opens with no open and its close due, and the arena commands of two arena battles
back to back; `play_scoring_usecase`'s `arena_test.go` the open that waits for its judgement, `from_nothing` once the arena
opened, day K+1 held through a boot, a battle judged in its last second told missed, and a battle whose arena never opens
told missed with no open; `judge_battles_usecase`'s a battle judged once; `play_arenas_usecase`'s each answer kept, a
call planet did not answer made again a minute later, a refused open, and an arena closed after its round was missed;
`arenanight` plays an arena battle second by second, at once and with planet slower than the call, with boots in the
middle, one whose day before scoring could not answer with the server down until an hour after its end, and one whose
open planet refuses at its end, so its round never opens.
