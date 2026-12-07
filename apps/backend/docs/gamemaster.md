# The gamemaster module (`internal/gamemaster/`)

**The game's meta: which rules play together, and when; every moment of the game, and what scoring counts in it.**
Planet keeps its game rules in its sets (see [Rules](rules.md)), the antibot its bounds in its own (see [The antibot's
rules](antibot-rules.md)), the boxes when a box comes in theirs (see [The boxes](boxes-module.md#its-rule-sets),
2026-11-15), the bonuses module what a box or a right answer grants in its own (see [The bonuses](bonuses.md#its-rule-sets),
2026-11-11), the quizzes when a quiz comes in theirs (see [The quizzes](quizzes-module.md#its-rule-sets), 2026-11-13),
and the missions whether a player's missions run and how many in theirs (see [Missions](missions.md#the-rules),
2026-12-02). The gamemaster module never holds a rule: it picks which set each module plays, by name, so a set of
planet, one of the antibot, one of the boxes, one of the bonuses, one of the quizzes and one of the missions play as
one. No module picks the set it plays: the gamemaster's schedule does,
and no operator call changes it at once (the user's rule, 2026-10-26: "there needs to be a schedule of overrides with
a hierarchy … they have to use schedules and priority orders, always").

**The gamemaster owns time and the game's words** (the owner, 2026-10-28): the seasons, the days, the battles and the
finale. Scoring is a points accountant that knows two words, a book and a round, by ids the gamemaster gives it (see
[Scoring](scoring.md)). The gamemaster calls it, in its words, when a book or a round opens and closes; scoring answers
what it scored; the gamemaster tells the other modules what that was, in the game's words, with ids and no numbers.

**A battle is not bound to a season** (the user, 2026-10-26): an operator may launch an unplanned battle tonight
without touching the seasons. A battle is an entry of kind battle with its points' `times`; while a season runs, its
window is a round of that season's book. **The Final Battle is the season's finale, declared on the season** (the
owner, 2026-10-28; see [The finale](#the-finale)): its window follows the season's end and can never drift, and no
battle is ever the finale because its end matches the season's. It is where a game stop and a map reset go next. The
module's name was `rules` for a day; the user renamed it, since it organises the rules and holds none. PR #475 tried a
loopback call from scoring, a baseline table and an override button; this replaced it.

```
internal/gamemaster/
  module.go                         Config (dailyCutoff, database, redis), NewModule
  internal/
    migrations/                     schedule_entries, entry_kind, entry_description, seasons (season 0 seeded),
                                    entry_times, scored_moments (scored_rounds, opened_rounds, closed_books, outbox),
                                    season_finales (season 0's Final Battle seeded), told_days, halloween_kind,
                                    halloween_times, told_battles_and_seasons, arenas (battle_modes, closed_arenas),
                                    drop_scored_round_book, drop_halloween_kind, missed (missed_rounds, missed_books),
                                    opened_arenas, reset_seasons
    schedule/                       EntryID, SetName, Kind, Description, Times, Priority, Draft, Entry (NewEntry, Edited,
                                    Changeable), Schedule (New, With, TurnAt, SinceAt, BattlesAfter), Finale, Turn; the
                                    Store, Keeper and IDProvider ports, Playable; the store's contract suite; FakeKeeper and
                                    FakeIDs (testing tag)
      inmemory_entry_store/         the Store in a map, behind the testing tag
      postgres_entry_store/         the Store over gamemaster.schedule_entries
      uuid_id_provider/             a uuidv7 for each entry
      rpc_planet_rule_sets/         Keeper, from planet.v1.InternalService/GetRuleSetNames
      rpc_antibot_rule_sets/        Keeper, from antibot.v1.InternalService/GetRuleSetNames
      rpc_bonuses_rule_sets/        Keeper, from bonuses.v1.InternalService/GetRuleSetNames
      rpc_boxes_rule_sets/          Keeper, from boxes.v1.InternalService/GetRuleSetNames
      rpc_quizzes_rule_sets/        Keeper, from quizzes.v1.InternalService/GetRuleSetNames
      rpc_missions_rule_sets/       Keeper, from missions.v1.InternalService/GetRuleSetNames
      rpc_rule_set_plays/           planet.v1, antibot.v1, boxes.v1, bonuses.v1, quizzes.v1 and missions.v1
                                    InternalService/PlayRuleSet
      usecases/add_entry_usecase/     audit_add_entry/
      usecases/edit_entry_usecase/    audit_edit_entry/
      usecases/delete_entry_usecase/  audit_delete_entry/
      usecases/play_schedule_usecase/ the turn at now, called until every module plays it; a battle's set to planet and
                                    the offers once its battle took its map; Runner (gamemaster-schedule)
        log_play_schedule/          logs each turn told, and a failure
    season/                         Number, Origin, Draft, Season, Window, Calendar (Added, Edited, Deletable, With,
                                    Windows, RunningAt, NextAfter, Finales); Finale, Window.FinaleStartsAt;
                                    Cutoff (Is), DayNumber, Day, Window.Days; the Store port and its contract suite
      inmemory_season_store/        the Store in a map, behind the testing tag
      postgres_season_store/        the Store over gamemaster.seasons and season_finales
      rpc_planet_resets/            planet.v1.InternalService/ResetMap
      usecases/play_resets_usecase/ a season after season 0 starts on a blank map, called until planet answers and kept
                                    (reset_seasons), once scoring answered the book before it and no arena battle before
                                    it waits for its map (Plan.ResetAt); a step of play_maps_usecase
        log_play_resets/            logs each reset done or refused, and a failure
      usecases/add_season_usecase/     audit_add_season/
      usecases/edit_season_usecase/    audit_edit_season/
      usecases/delete_season_usecase/  audit_delete_season/
    moments/                        BookID, RoundID (BookOf, DayRoundOf, FinaleRoundOf, BattleRoundOf, SeasonOf, NamedOf),
                                    Battle, Book (Tiebreak, FinaleBattle), Plan (DueAt, BookAt, DayAt, BattleAt, DaysOf,
                                    BattleOf, FinaleAt, FinalesAfter, RoundEnded, BookClosed, Clashes, Judged, ResetAt),
                                    Planner (Plan, With), Kept, ArenasKept, Known (what was called and answered),
                                    Command, Action, Key, Answer, ErrRefused, Calls (each call answered, and when one
                                    that failed is made again), Moment (SeasonStarted, DayStarted, BattleStarted,
                                    DayEnded, BattleEnded, SeasonEnded), ToldDay, MissedRound, MissedBook; the Store and
                                    Events ports, the store's contract suite
      inmemory_moment_store/        the Store in maps, behind the testing tag
      postgres_moment_store/        the Store over gamemaster.scored_rounds, closed_books, missed_rounds, missed_books,
                                    opened_rounds, reset_seasons, told_days, told_battles and told_seasons; Kept reads the
                                    first six in one statement
      momentmessage/                DebriefOf and EventOf: a moment in gamemaster.v1's words
      outbox_moment_events/         Events, into the gamemaster outbox
      rpc_scoring_books/            each command as a call of scoring.v1.InternalService, and its answer
      rpcrefusal/                   FailedPrecondition and InvalidArgument as moments.ErrRefused
      usecases/play_plan_usecase/   reads the plan once a tick and hands it to the battle's judge, scoring and the
                                    starts, in that order; Runner, named (gamemaster-plan, gamemaster-maps)
        log_play_plan/              logs a plan that could not be read
      usecases/play_maps_usecase/   reads the plan once a tick and hands it to the reset, then the arenas: the calls that
                                    swap planet's map, in a runner of their own
      usecases/play_scoring_usecase/ each command due, called in order until scoring answers it, each close's answer
                                    kept right after the call with its moment; a step of play_plan_usecase
        log_play_scoring/           logs each answer and refusal, and a failure
      usecases/tell_starts_usecase/ the season, the day and the battle that run, each told once as it starts, and a
                                    day again when its end moved; a step of play_plan_usecase
        log_tell_starts/            logs each season, day and battle told, and a failure
    arenas/                         the battles fought on a blank map: Store (battle_modes, opened_arenas,
                                    closed_arenas) and its contract suite, ArenasKept in one statement; the rules are
                                    the plan's (Mode, Judgement, ArenaCommand in moments)
      inmemory_arena_store/  postgres_arena_store/
      rpc_planet_arenas/            whether a set makes an arena battle (GetRuleSet), and OpenArena and CloseArena, on
                                    planet.v1.InternalService
      usecases/judge_battles_usecase/ judges the battle that runs, once; a step of play_plan_usecase; log_judge_battles/
      usecases/play_arenas_usecase/ each arena command due, called in order until planet answers it, each answer kept
                                    right after the call; a step of play_maps_usecase
        log_play_arenas/
    arenanight/                     a test alone: an arena battle second by second, planet slower than the call, boots in
                                    the middle
    finalnight/                     a test alone: season 0's last day and its Final Battle, second by second
    gamemasterv1controller/              AdminService and GamemasterService (bags), NewCacheInterceptor
      get_schedule_handler/schedule_query/   PostgresQuery: every entry, every finale, and what plays now
      add_entry_handler/  edit_entry_handler/  delete_entry_handler/
      get_seasons_handler/seasons_query/   PostgresQuery: every season, by number, planned and with its window
      add_season_handler/  edit_season_handler/  delete_season_handler/
      get_turn_handler/turn_query/  PostgresQuery: the turn now, the battles to come, the seasons, the day and the last
                                    debrief, in the players' words
      listen_for_events_handler/    the stream: the turn, the timeline and the debrief, then each change, and heartbeats
        inprocess_turn_feed/        reads them each second while a stream follows them; log_turn_reader
      get_battle_handler/battle_query/  PostgresQuery: the set and the times a battle plays, for the promo module
      schedulemessage/              DraftOf, KindOf, and Refusal: the code of each refusal
      seasonmessage/                DraftOf, ScheduledOf, SeasonOf and Refusal, for the seasons
```

## An entry

**An entry is a rule set, a kind, a description, a start, an end, a priority and its points' times**, kept in
`gamemaster.schedule_entries`. Each has an end: one that never ended could never be stopped.

**The times are how many times a day's points a battle scores** (`schedule.Times`, column `times`): 1 to 10 for a
battle, 0 for a plain entry, which scores nothing; anything else is refused with the draft's other reasons
(`ErrInvalidEntry`), and postgres checks it too. Migration `20261028130000_entry_times` gave every battle kept 3: the
only one planned was the Final Battle, worth three days.

**The kind is what the entry is to the players** (`schedule.Kind`, the postgres enum `entry_kind`): `battle`, which
the game client gives a war-like look, or `plain`, a change of the rules with no look for them (a quieter antibot bound for a
day). Only a battle is a round, or on the timeline. The set's name is the operator's word and never crosses to the players; the kind is the published
language the client reads (see [The game client](#the-game-client)). A kind nobody knows is refused
(`ErrUnknownKind`). The `halloween` kind went on 2026-11-10 (`20261110150000_drop_halloween_kind`): the one entry of
that kind, over since 2026-10-31, plays on as a plain one. More kinds will come: each is a value of the enum, in the proto and in postgres, and a word the
client interprets.

**The description is the entry's words for the players** (`schedule.Description`): what its rules are, in plain
text, which the client shows behind the battle chip ("Triple points. A bonus box every minute."). The client cannot
know a set's values, so the operator writes them. At most `MaxDescription` (300) characters, counted in runes; a
longer one is refused with `ErrLongDescription`, among the draft's other reasons. It may be empty.

**At any time the game plays a season's finale while one runs, else the running entry with the highest priority**
(`Schedule.TurnAt`). **A finale is above the priority scale**: it outranks every entry, whatever its priority, so no
entry can take the Final Battle's rules away (a plain entry may overlap it, and waits under it; a battle may not, see
below). The schedule hears the finales from the calendar (`Schedule.With(calendar.Finales()...)`), each a set, words
and a window. A tie between entries goes to the entry made last (`made_at`, then the id). An entry runs from its start
to just before its end. With nothing running, `default` plays, as a plain turn. `Schedule.SinceAt` is when the turn at
a time began: the last start or end, of an entry or a finale, that changed it.

**A turn is the entry that plays, its set, its kind, its description and its window** (its start and its end, in UTC,
zero when none runs). A finale's turn is kind battle with the zero entry and `Finale` set. An entry is a turn of its own
even when it plays the set already playing, so it is called again.

## Only an entry to come changes

- **An operator adds an entry, or edits or deletes one that has not started** (`Entry.Changeable`). A start must be
  after now, an end after the start, the name a set's, and the description short enough (`Draft.check`, every reason
  at once, each reason found by `errors.Is`).
- **A running entry changes only by ending sooner, or by its points and its words** (`Entry.Edited`, the owner,
  2026-11-14 and 2026-11-28): `EditEntry` with every value the same but an end after now and before the one kept
  (`ErrInvalidEntry` otherwise), or with every value the same but its times or its description (`rescored`, checked as
  any battle's: `ErrInvalidEntry`); any other change is `ErrStarted`. New times reach the battle's round in scoring
  until it is scored (see [Calling scoring](#calling-scoring)). Never later: the battle's arena and the day after it were planned on its end. A battle ended early
  is exempt from the cutoff rule once it started (`Plan.Clashes`), and the day it ran in gives the rest of itself to the
  day after (`endedEarly`, which counts only a battle that started, see [A battle and the
  days](#a-battle-and-the-days)). Otherwise, to fix a running entry, the operator adds an entry at a higher priority.
  There is no override button and no call that changes which set plays at once; a save of the set in force changes its
  values at once (see [Rules](rules.md#the-operator)). Why: Capital Siege of 2026-11-14 was won at 19:54 and ran empty
  to 21:00.
- **An edit keeps the entry's id and its `made_at`**, so it keeps its place in a tie.
- **A battle fits between the season's days** (`Plan.Clashes`, `FailedPrecondition`; see [A battle and the
  days](#a-battle-and-the-days)): a new or edited entry is judged in the plan with it (`Planner.With`), in place of the
  one kept. A plain entry is never judged, and may overlap anything.
- **A new or edited entry must name a set one module keeps at least** (`schedule.Playable`): the module asks each, in
  its own words, which sets it keeps (`GetRuleSetNames` on its internal service). A set one module keeps saves, and
  each module that keeps none of it plays its own `default` (see [A set a module lacks](#a-set-a-module-lacks)). A
  name no module keeps is a typo: the refusal names each module (`planet keeps no rule set of this name: "rusj"`).
  **An antibot that is off** serves no route (`Unimplemented`): it keeps no set, and is left out of the refusal
  (`schedule.ErrNoSets`). Scoring keeps no sets: a battle's times are the entry's. Until 2026-12-02 every module had to
  keep the set.
- Each change is logged at Warn by its audit decorator (`admin schedule entry added`, `edited`, `deleted`, or
  `refused`, with the set, the kind, the description, the times and the priority).

## A set a module lacks

**A module asked to play a set it keeps none of plays its own `default`**, keeps the choice as the schedule made it,
and answers the call as played, with `played: "default"` (the owner, 2026-12-02). One rule for every module, in
`cprules.PlayUseCase`: so a set made for one module's battle (planet's arena, say) needs no copy in the five others.

- **The gamemaster hears it**: `rpc_rule_set_plays` reads each answer's `played`, and `log_rule_set_plays` says at Warn
  which modules play their default for the schedule's set (`modules play their default for the schedule's set`,
  `set`, `modules`).
- **The choice is kept as asked**: a set of that name made later plays at the module's next replay (a save of any of
  its sets), or at the next call of the schedule.
- **A set kept that cannot play is still refused** (`FailedPrecondition`): a broken set is a mistake to mend, not a
  name to fall back from. The module plays on with its set, its log and the gamemaster's say so at Error, and the
  schedule calls again each minute while it refuses (see [Calling the turn](#calling-the-turn)).
- **At boot, a kept choice whose set is gone plays `default` too** (deleted by hand since): the schedule's next call
  says what plays, and `default` is the set the module plays whenever none is chosen, so nothing new is trusted. A
  kept set that cannot play, or a `default` that cannot, still refuses the boot.
- **The backoffice says it, as no warning**: each entry that has not ended names the modules that will play their
  default for it ("missions: default"), from each module's `GetRules`; a set no module keeps (an entry saved before the
  rule) is the one warning left. Its "X does not play Y" counts a module that plays its default for a set it keeps none
  of as playing it.
- **The risk the owner took** (2026-12-02): a battle set made only in planet runs with the missions on, since the
  missions' `default` is on; the same holds for every module's `default` (the boxes come, the quizzes come). A battle
  that wants the missions off needs a set of its name in the missions with `off` set, made before it starts.
- Until 2026-12-02 the module refused a set it kept none of (`FailedPrecondition`) and played on with the set before,
  and the backoffice warned on each entry whose set a module lacked.

## Calling the turn

**`play_schedule_usecase` runs every second** (`gamemaster-schedule`): it reads the entries that end after now
(`Store.Unended`) and takes the turn at now. **It calls the turn when it changes, and once at each boot**, when it
remembers none: a module may have kept a stale set. **It calls until every module plays it**: a call with no answer, or a
set refused (one that cannot play), is made again a minute later with the same `decided_at` (see [The gamemaster as a
reconciler](gamemaster-reconciler.md)), so a module that refused its set plays it once the set is mended. Once all
answered, the turn is not called again. `log_play_schedule` logs each turn a module played at Warn (`the schedule
plays`, `set`, `entry`).

**Planet plays a battle's set only once the battle took its map** (2026-11-10): while the battle is not judged, or is an
arena battle whose arena planet has not answered opened (`Planner.SetWaits`, `Plan.SetWaits`), the antibot alone is
called (`PlayAntibot`) and planet and the offers keep the set before: a battle's boxes come with its map. Planet is called as soon as the wait ends, with the turn's
decision time, and that is logged as a turn played too. Only a battle's turn is asked, and only until planet played it.
See [Arena battles](arenas.md#the-order).

**Level-triggered, with nothing written.** The runner keeps the last turn, its decision time and which module played
it in memory; a crash is followed by the boot's call. The clock decides, so no transaction holds the call.

**`rpc_rule_set_plays` calls each module, in its words** (`Play`, the antibot, then planet, then the boxes, the bonuses
module, the quizzes and the missions, or `PlayAntibot` alone while planet's set waits): `planet.v1.InternalService/PlayRuleSet{rule_set,
decided_at}`, `antibot.v1`'s, `boxes.v1`'s (2026-11-15), `bonuses.v1`'s (2026-11-11), `quizzes.v1`'s (2026-11-13) and
`missions.v1`'s (2026-12-02): a
minute at most for the antibot's, since it restates its bans under a new set, and a minute for the others together. `decided_at` is the runner's now when the turn changed, or at the boot, and stays the same when
the turn is called again. Scoring plays no rule set: a battle reaches it as a round (see [Calling
scoring](#calling-scoring)).

## Playing it

Planet, the antibot, the boxes, the bonuses, the quizzes and the missions do the same thing, each with its own
`cprules.PlayUseCase` (see [Shared](shared.md)):

- **The latest decision wins** (`cprules.Choice.Overrules`): a call decided at or before the one kept changes nothing, so
  a call made again, or an older one, is harmless, and answered as played.
- **A newer one reads its set, keeps the choice, and enforces it** in the atomic pointer (`cprules.InForce`). The choice
  is kept in each module's `rule_set_choice` (one row), in the module's own schema.
- **At boot each module plays the choice it kept**, and `default` until it was told one. A kept choice whose set is gone
  plays `default`; one whose set cannot play refuses the boot, as a broken `default` does.
- **A set the module does not keep plays `default`**, the choice kept and the call answered with `played: "default"`
  (see [A set a module lacks](#a-set-a-module-lacks)). **A set kept that cannot play is refused** (`FailedPrecondition`,
  from `play_rule_set_handler` on its internal service): the rules in force stay, the choice is not kept, the log says
  so, and the schedule calls it again within a minute.
- **A choice that cannot be kept** (postgres down) fails the call (`Internal`), and the schedule calls again a minute
  later.
- The antibot also tells planet every running ban again under each set it takes (`bans.Book.Restate`). A failed
  restatement fails the call, and the call made again restates them.

**A save of the set in force takes over at once**: each module's `SaveRuleSet` keeps the set, then plays the set chosen
last again (`Execute`), which enforces the new values. A save of another set plays when the schedule plays it.

## The operator

`gamemaster.v1.AdminService`, on the console and admin listeners (see [Operator tools](admin.md)), and the backoffice's
Rule schedule page (see the backoffice's [Ops](../../backoffice/docs/ops.md)):

- **`GetSchedule`** is a query (`schedule_query`): every entry (the past ones too), by start, each with its kind and
  its description; `finales`, every season's finale with its window (changed on its season only); and `playing`: the
  set, the kind, since when, the entry that plays (empty when none runs; the kind is plain then), and `finale_season`,
  the season whose finale plays, read as the season running now.
- **`AddEntry`**, **`EditEntry`**, **`DeleteEntry`**: an entry that cannot be scheduled (a description past 300
  characters included), or a kind the wire does not name (`ENTRY_KIND_UNSPECIFIED` included), is `InvalidArgument`, a
  set a module lacks or an entry that started `FailedPrecondition`, an unknown id `NotFound`. The kind crosses the
  wire as `gamemaster.v1.EntryKind` (`schedulemessage.DraftOf` reads it, `KindOf` writes it, and a kept kind this build
  does not know fails the read).

## The seasons

**The gamemaster owns game time: the entries, the battles, the days and each season's start and end** (the owner,
2026-10-27). Scoring only counts points in the books and rounds it is told to open and close, and owns no clock. All
calls go one way, gamemaster to scoring; scoring never asks back.

- **A season is planned as a break and a length** (`season.Season`), kept in `gamemaster.seasons` (`number`,
  `break_before`, `length`, two intervals), apart from the entries: it has a lifecycle of its own. It may have one
  finale (see [The finale](#the-finale)).
- **The seasons are a chain, appended to** (the owner, 2026-10-28): each starts its break after the end of the one
  before, and ends its length later (`Calendar.Windows`). So none can overlap, and **moving the running season's end
  moves every season after it**. The break is the time no season runs: no book is open and no day runs. **A season after season 0 starts on a blank
  map**: planet is told to reset it (see [The map reset](map-reset.md)). Freezing the
  map during it is a rule set the schedule plays over the break, not a fact of the season.
- **Season 0's break counts from `season.Origin`, 2026-10-08 00:00 UTC**, so its days keep the numbers scoring gave
  them: day 1 ended 2026-10-08 21:00, when rounds shipped (#360). Migration `20261028120000_seasons` seeds it with no
  break and a length of 23 days 23 hours: it ends 2026-10-31 23:00 UTC, scoring's former YAML end.
- **Numbers count up from 0, and the gamemaster gives the next one** (`Calendar.Added`), after the last season.
- **The rules are the calendar's** (every reason found by `errors.Is`): a length above none and no break below none
  (`ErrInvalidSeason`); an added or edited season to come starts after now, so a break after a season that ended long
  ago must be longer; **a season that started keeps its break** (`ErrStarted`); **one that ended is not edited**
  (`ErrEnded`); **an end moves only to a time after now**. Only the last season, before it starts, is deleted
  (`ErrNotLast`): numbers keep counting with no gap, and scoring never heard of it.
- **The operator** calls `GetSeasons` (each season's break, length, finale, window, and its days by `Window.Days` at
  the daily cutoff, which the backoffice's Timeline draws; and `daily_cutoff`, the cutoff itself, so the backoffice
  says when days end in the operator's own time and warns of a battle off it), `AddSeason{break_before, length,
  finale}`, `EditSeason` and `DeleteSeason` on `gamemaster.v1.AdminService`, from the backoffice's Seasons page; each
  change is logged at Warn by its audit decorator (`admin season added`, `edited`, `deleted`, or `refused`, with the
  finale's fields). A refusal is `InvalidArgument`, `FailedPrecondition` or `NotFound` (`seasonmessage.Refusal`). An
  edit sends the whole plan: an edit with no finale removes it.

## The finale

**A season may declare one finale: its last battle, the Final Battle** (the owner, 2026-10-28). It is the only battle
that ends a season. Before, a battle was the finale when its end equalled the season's: moving the end earlier made a
running battle the finale by accident, and moving it later dropped the planned one. The owner rejected identity by
times. Now the fact "ends season S" is the season's own.

- **A finale is a length, a rule set, a description for the players and its `times`** (`season.Finale`). **Its window
  is computed, never typed**: from the season's end minus its length to the season's end (`Window.FinaleStartsAt`). So
  it follows any move of the end. A season with none has the zero `Finale`.
- **It is kept with its season, in `gamemaster.season_finales`** (`season` → `seasons.number`, cascade on delete;
  `length`, `rule_set`, `description`, `times`): one row per season that has one, so no season row holds an empty
  finale. `postgres_season_store` saves both in one statement.
- **Its rules** (every reason found by `errors.Is`): a length above none and at most the season's, a set's name, a
  description of at most 300 characters and times 1 to 10 (`ErrInvalidSeason`); **once it started, the season's end
  and the finale's length and set stay** (`ErrFinaleStarted`, `FailedPrecondition`), **and its times and description
  still change until the season ends** (`Finale.sameBattle`; the owner, 2026-11-28, after season 1's finale went to
  ×10 an hour before it and its players asked for ×3 back once it ran): its round in scoring takes the new times (see
  [Calling scoring](#calling-scoring)); a finale that is added, changed otherwise or moved starts after now; **its set is one planet, the antibot, the boxes, the bonuses, the quizzes and the missions keep** (`schedule.Playable`, `FailedPrecondition`); **it fits
  between the days like any battle** (see [A battle and the days](#a-battle-and-the-days)): it starts at the season's
  last cutoff, or the season ends at a cutoff, and no battle overlaps it. It is judged on the season's add and edit with
  every battle that has not ended, and on every battle added or edited.
- **It is a battle on the same path as an entry's** (`moments.Battle` with `EndsSeason`, the zero entry): a round of
  the season's book, `season-N/finale` (`FinaleRoundOf`, read back by `NamedOf`), worth its times, numbered by start
  among the season's battles; its set plays over its window above every entry (see [An entry](#an-entry)). It is in the
  `Timeline` with `ends_season` and no entry id, and the `Turn` carries `ends_season` while it plays.
- **`EndsSeason` is true for the finale alone.** A battle entry that runs past a season's end is still cut there, but
  is no finale. With a finale, no battle can run past the end: it would overlap.
- **The tiebreak is the finale, or none** (`Book.Tiebreak`). A day is never the tiebreak, even one that ends with the
  season: a season with no finale closes with no tiebreak round, and scoring ranks by points and rounds won.

## The days

**A day is a round of its season's book, scored at the daily cutoff** (`gamemaster.dailyCutoff`, a time of day in UTC,
from 0s to under 24h: `season.Cutoff`; 21h in production). **Day K of a season ends at the K-th cutoff after the
season's start, and starts at the cutoff before it**, or at the season's start for day 1 (`Window.Days`). A day that
ends exactly at the season's end is its last. **No day runs from the season's last cutoff to its end**: season 0's day
24 ends 2026-10-31 21:00, and from then to 23:00 only the Final Battle runs.

## A battle and the days

**No two rounds of a book overlap** (the owner, 2026-10-29): a player always knows which one snapshot scores the map,
and two are never scored at once. Before, a battle ran inside a day and both scored from the map, each at its own end.

- **A battle takes its time from the start or the end of a day** (`moments.NewPlan`): a day ends when a battle that runs
  at its end starts, and starts when a battle that runs at its start ends. A battle 18:00 to 21:00 scores day K at
  18:00 and itself at 21:00; a battle 21:00 to 23:00 scores day K at 21:00, itself at 23:00, and day K+1 runs from
  23:00 to the next 21:00. So something is scored at every cutoff. `today` is unset while a battle runs, and the
  `DayStarted`, the `DayEnded`, the debrief and `GetSeasons` tell the day as it is cut: a battle added or moved during
  a day moves its end, which `DayStarted` tells again. A flag's mission counts nothing while a battle runs: no day, no
  flag mission. A player's missions know no day: the battle's set says whether they run (see [Missions](missions.md)).
- **`Plan.Clashes(now)`** judges every battle that has not ended, the finale included, and names each one that breaks
  a rule (every reason found by `errors.Is`, `FailedPrecondition`):
  - it starts or ends at the daily cutoff (`ErrOffCutoff`): a battle across a cutoff would score nothing at it;
  - it overlaps no other battle, nor the finale (`ErrOverlap`);
  - it leaves each day some time (`ErrDayTaken`): a battle of a day or more, or two that meet inside one day, are
    refused.
- **A battle that starts in a break is no round**, so it takes nothing from a day and is not judged. A battle that has
  ended is not judged either: an entry kept before the rule stays as it was planned.
- **A battle ended early** (its end moved sooner while it ran, see [Only an entry to come
  changes](#only-an-entry-to-come-changes)) starts and ends inside one day: that day ends as it starts, as before, and
  **the day after starts as it ends**, before its cutoff (`endedEarly`). Capital Siege from 19:00 to 21:00, ended at
  20:10: day K scored at 19:00, the battle at 20:10, its arena closed, and day K+1 opened and told from 20:10 to the next
  21:00 (pinned second by second in `arenanight`). The arena's end moves with it (`MoveArenaEnd`, since 2026-12-07), so
  its end freeze starts 8 s before the new end: see [An arena that finishes early](#an-arena-that-finishes-early).
- **The plan tells one ended early by its start: a battle inside a day that started by now** (`moments.NewPlan` takes
  now; the `Planner` reads it from its clock, `turn_query` and `seasons_query` from theirs). An end moves sooner only
  while the battle runs, so under the rule no other battle that started lies inside a day, and whether its round opened
  does not matter: an arena battle whose arena planet refused never opens its round, and is the likeliest to be ended
  early. **A battle to come that lies inside a day leaves the day whole**, its days at their cutoffs: `Clashes` refuses
  one at a save, but a schedule kept from before the rule may hold one. If it then starts, it is cut as one ended
  early. From 2026-11-14 to 2026-11-15 (#807) every battle inside a day cut it, a battle to come too, so `today` ended
  at its start before it ran.
- **An entry changes only before it starts, but for an earlier end**, so every day edge it moves is still to come:
  scoring hears a day's end only in its `CloseRound`.

## An arena that finishes early

**Designed 2026-12-07, PRs 2 and 3 of [An arena that finishes before its end](arenas.md#the-prs-in-order); both built
2026-12-07.** Planet decides that an arena's game is over and tells `planet.v1.ArenaFinished{arena_id, finished_at}` (PR 1,
built). The gamemaster learns no reason and no knock-out: it ends the battle.

- **PR 2, the arena's end follows the battle's (built)**: each pass, `play_arenas_usecase` sends planet the battle's
  real end, the sooner of the entry's end and the season's end, when it differs from the end planet answered it keeps
  (`planet.v1.InternalService/MoveArenaEnd{arena_id, ends_at}`, the end kept in `opened_arenas.ends_at`). Planet takes
  only a sooner end; one within the freeze or past freezes the map at once. It is the one path of every early end: an
  operator's `EditEntry`, a season end moved, and a finish. **No `frozen` entry is needed around an early end any more**
  (see [Arena battles](arenas.md#gamemaster-the-arena-battles-internalgamemasterinternalarenas)).
- **PR 3, the finish ends the battle (built)**: the gamemaster's first subscription, to `ArenaFinished`
  (`arena_finished_subscriber`, group `gamemaster-arena-finishes`), handed to `end_finished_battle_usecase`. It moves
  the running battle's entry end to `finished_at` + `gamemaster.arenaFinishGrace` (30 s unset), by the same rule as
  `EditEntry`'s early end (`Entry.Finished` over `endedSooner`):
  - it ignores an arena that is not the battle running now (one closed already: a finish and a close can meet), a
    finale's, and no battle at all;
  - it only ever moves the end sooner: an entry that ends by then already, a finish heard twice, or one the operator
    ended first, is left as it is;
  - a finish heard after its grace passed ends the battle now, the earliest end the schedule allows. An early end at
    now is allowed to `EditEntry` too since 2026-12-07 (before, only after now).
  After that, all plays as an end moved by `EditEntry`: the reconciler's `MoveArenaEnd`, `BattleEnded`, scoring,
  `CloseArena`, and the day after from the battle's end (`endedEarly`, see [A battle and the days](#a-battle-and-the-days)).
  `arenanight` pins both shapes: a battle 20:00 to the 21:00 cutoff finished at 20:30, and one from the cutoff 21:00 to
  22:00 finished at 21:30; each closes 30 s later and day K+1 opens at its end, with no gap and no overlap, and
  `Clashes` accepts the moved end. The finale has no entry to move: a finale arena that finishes runs to its end, frozen.

## The ids

The gamemaster's format; scoring treats each as an opaque string (`moments`):

- the book of season N: `season-N` (`BookOf`, read back by `SeasonOf`);
- day K of season N: `season-N/day-K` (`DayRoundOf`);
- a battle's round: its entry's uuid, as a string (`BattleRoundOf`). `NamedOf` reads a round id back to a day or an
  entry; anything else, `season-0/own-1` included, names nothing (`ErrUnknownRound`).

## One plan a tick

**`play_plan_usecase` runs every second** (`gamemaster-plan`): it reads the plan once (`moments.Planner.Plan`: the
seasons, the entries that end after `season.Origin`, what scoring and planet answered in one read, and the arena battles
in one read: four reads) and hands it to three steps, in this order: the battle's judge (`judge_battles_usecase`),
scoring (`play_scoring_usecase`), then what starts (`tell_starts_usecase`). **`play_maps_usecase` runs beside it**
(`gamemaster-maps`), on a plan of its own: the reset (`play_resets_usecase`), then the arenas (`play_arenas_usecase`).
Until 2026-11-10 each step had its own runner and read the plan itself, about 24 reads a second on a pool of 2; until
2026-11-11 the five steps ran in one runner.

- **The map swaps have a runner of their own** (2026-11-11): an arena's open or close and the reset swap planet's map, a
  call of seconds, and a call cut by its timeout is made again a minute later. On their own runner they hold back no
  other step. What one runner waits on from the other is kept in postgres, and read in the next tick's plan.
- **A battle the judge judged is in the plan of the steps after it** (`Plan.Judged`), as a plan read after the
  judgement was kept would be: the battle's round opens in the tick that judges it, and nothing is read back. The judge
  asks planet whether the set makes an arena battle, a read of milliseconds.
- **A step that fails stops none after it.** It logs its own failure and tries again at the next tick. A plan that cannot
  be read runs no step; `log_play_plan` logs it (`failed to plan the books`).
- **Each call has a timeout**: 10 seconds for scoring's, 30 for a map swap, a minute for a rule set, 2 seconds for the
  judge's read. A runner's steps run one after the other, so a call holds its runner up to its timeout.
- The rule schedule (`gamemaster-schedule`) keeps its own runner: it reads the entries and the seasons, and the plan
  only while a battle's set waits.
- **The tick is a reconciler**: each step calls only what the plan says is due, given what scoring and planet
  answered, until it is answered. See [The gamemaster as a reconciler](gamemaster-reconciler.md).

## Calling scoring

**`moments.Plan` is every book**: one per season, its days, and its battles: each entry of kind battle with times of 1
or more that **starts while the season runs**, a round of that book cut at the season's end, and the season's finale,
all numbered by start among the season's battles (a tie goes to the entry made first, then the finale). A battle that
starts in a break is no round. **A book's tiebreak** is its finale's round, or none (`Book.Tiebreak`).

**`play_scoring_usecase` runs every second**, a step of [the tick](#one-plan-a-tick): it takes the plan of the books
and calls scoring with each command due (`Plan.DueAt`), **in order, until scoring answers it** (`moments.Calls`; see
[The gamemaster as a reconciler](gamemaster-reconciler.md)). The runner keeps each call answered (`moments.Key`, its
action and ids) in memory, and each close's answer in postgres.

- `OpenBook{book_id: season-N, starts_at}` while the season runs; `CloseBook{book_id, ends_at, tiebreak_round_id}` once
  it ended.
- `OpenRound{round_id, book_id, times, starts_at, from_nothing, ranking}` while a day (times 1) or a battle (the entry's
  times) runs; `CloseRound{round_id, ends_at}` once it ended. **The plan names how scoring places the round's countries**
  (`Command.Ranking`): a day on its rank on the ground held plus its rank on the ground gained
  (`RankedByHeldAndGain`), so holding ground pays; a battle, the finale and an arena battle included, on the countries
  whose players fought in it, by the ground held and the tiles taken (`RankedByFighters`, from 2026-11-12): a country
  that held its capital and never fought scores nothing, and one eliminated after fighting still scores (see
  [Scoring](scoring.md#the-rules)). **A battle whose set plays the knock-out** (`capitals.knockOut`, today Capital
  Siege) is placed on survival first (`RankedByKnockOut`, from 2026-11-21): the flags still standing at its end, then
  the ones knocked out, the last one out first. The judge reads it from the set as the battle starts, with its mode,
  and keeps it in the judgement (`Judgement.KnockOut`, `battle_modes.knock_out`), so the round opens with the same
  ranking after a boot or an edit of the set. A battle judged before keeps `false`. `rpc_scoring_books` says it in
  scoring's words, `scoring.v1.Ranking`, and an open with no ranking it knows is an error that calls nothing.
- **An open is only called while what it opens has not ended**: a round that already ended is never opened, since
  scoring would score it from today's map. **An open's times are part of its call** (`moments.Key`): a battle or a
  finale whose times change while it runs is opened again with the new ones, and scoring's round, kept, takes them
  until it is scored. A boot opens each running round with the times it plays, which changes nothing in scoring. **A close is due for every ended round and book scoring has not answered**:
  scored or missed for a round, closed or missed for a book, and every round of an answered book (`Plan.settled`). So a
  boot after downtime closes what ended meanwhile, and no longer every round since season 0.
- **In order**: by time, and at one instant OpenBook, CloseRound, OpenRound, then CloseBook. A call scoring did not
  answer stops the tick, and it and every one after it wait for its next try, a minute later: a book is never closed
  before its rounds are answered, nor a round opened before its book.
- **Each close's answer is kept right after the call**: a round scored in `scored_rounds` and a book closed in
  `closed_books`, each with its moment in the gamemaster outbox, in one transaction, the moment recorded **only when the
  answer is new**; a round or book missed in `missed_rounds` or `missed_books`, and told nobody. An answer that cannot be
  kept is no answer: the close is called again a minute later, and scoring answers it again.
- **Level-triggered**, like the schedule: the clock and the answers decide, and a boot calls again what is due.
  `log_play_scoring` logs each answer at Warn (`scoring answered`), each refusal at Error.
- **With the arena battles kept** (`Plan.With`), **a battle's round opens once the battle is judged**, in the same tick, and an
  arena battle's round once planet answered its arena opened, with `from_nothing`; **no round or book opens while an arena battle that ended before it has its arena open**
  (`Plan.Waits`). See [Arena battles](arenas.md).
- **A moved season end** moves its book's close, its days (a day may start now, from the old last cutoff), its battles'
  cut and its finale, which keeps its length before the new end. **A day that opened keeps running when the end moves
  before its cutoff**: it is cut at the season's end (`Window.CutDay`), closed just before the book, and no day opens
  after it; it breaks no tie. A running battle entry is cut at the new end the same way, and is no finale. The runner
  keeps each round it opens in `opened_rounds` before it calls the open, so a boot still knows the cut day.

## Telling what starts

**The gamemaster tells each season, day and battle as it starts, so no other module keeps a clock of its own** (the
owner, 2026-10-29: missions had its own cutoff, which only happened to match `dailyCutoff`). `tell_starts_usecase` runs
every second, the last step of [the tick](#one-plan-a-tick): it takes the plan of the books and what runs now, and in one transaction keeps each in its
table and, **only when it is new** (or a day whose end moved), records its event in the outbox, in this order:

- the season that runs (`Plan.BookAt`), kept in `told_seasons` (`book_id`):
  `gamemaster.v1.SeasonStarted{season, book_id, starts_at, ends_at}`, **once**: a moved end tells nothing;
- the day that runs (`Plan.DayAt`), kept in `told_days` (`round_id`, `ends_at`):
  `gamemaster.v1.DayStarted{season, day, round_id, book_id, starts_at, ends_at}`, and **again when its end moved**: a
  moved season end that cuts the day, or a battle added or moved during it, tells it again with the new end;
- the battle that runs (`Plan.BattleAt`), an entry of kind battle that is a round of the season's book or the season's
  finale, kept in `told_battles` (`round_id`): `gamemaster.v1.BattleStarted{season, number, entry_id, times,
  ends_season, round_id, starts_at, ends_at}`, **once**; as in `BattleEnded`, `ends_season` is the finale's alone, and
  its `entry_id` is empty. A battle that starts in a break is no round, and is not told.

**A day that starts after an arena battle is told once the map from before the arena battle is back** (`Plan.DayAt` waits as
the opens do; see [Arena battles](arenas.md)), so the flag missions draw on the world's map played again.

**Level-triggered**: a boot tells what runs if it was never told, late (so the first boot with `told_seasons` tells the
season that runs then); **never what ended**: a season, a day or a battle that started and ended while the server was
down is not told. No day runs between two seasons, nor from a season's last cutoff to its end, nor while a battle runs,
so no day is told then. `log_tell_starts` logs each one told at Info (`season told` with its `book`, `day told` and
`battle told` with their `round`; each with `starts_at` and `ends_at`), and a failure at Error (`failed to tell what
starts`). The flag missions hear `DayStarted` (see [Flag missions](flagmissions.md)); the missions did until 2026-12-02. Migration `20261102120000_told_battles_and_seasons`
adds the two tables and the outbox's `gamemaster.v1.BattleStarted` and `gamemaster.v1.SeasonStarted`.

## What scoring's answers tell

**A round scored and a book closed are told to the other modules in the game's words**, from the gamemaster outbox,
relayed by `cpoutbox.NewRelay` (`gamemaster-outbox`), once each (see [Calling scoring](#calling-scoring)):

- `gamemaster.v1.DayEnded{season, day, round_id, ended_at}` for a day;
- `gamemaster.v1.BattleEnded{season, number, entry_id, times, ends_season, round_id, ended_at}` for a battle;
  `ends_season` is the finale's alone, and its `entry_id` is empty;
- `gamemaster.v1.SeasonEnded{season, book_id, ended_at, finale_round_id, finale_battle}` for a book; `finale_battle` is
  the `BattleEnded` of the season's finale, unset with none (and `finale_round_id` empty then).

They carry ids, not numbers: whoever needs the points reads scoring by id. **A round or book missed** (scoring never
opened it) is kept once (`missed_rounds`, `missed_books`, migration `20261110160000_missed`) and records nothing:
nothing scored it, so the players are told nothing. The close is answered: the gamemaster closes it no more, and what
waited for it goes on (see [The gamemaster as a reconciler](gamemaster-reconciler.md)). Until 2026-11-11 these answers
were scoring's events (`RoundScored`, `BookClosed`, `RoundMissed`, `BookMissed`), heard by four subscribers.

## What another module asks

**`gamemaster.v1.InternalService/GetBattle(battle_id)`, on the internal listener, is what a battle plays: its rule set
and its points' `times`**, for the promo module's teaser (see [Promo](promo.md)): `battle_id` is the id the timeline
names the battle by, an entry's id or `season-N/finale` for a season's finale (`moments.NamedOf`). It answers the
entry's set and times when the entry is of kind battle, the finale's when the season has one, and NotFound for anything
else: a plain entry, an entry not kept, a day, a season with no finale. The set's name stays among the modules: the
client asks promo by the battle's id, and promo never answers the name. `battle_query`'s test pins each case on postgres.

**`gamemaster.v1.InternalService/GetTimeline`, on the internal listener, is the battles to come** (2026-11-09): the
timeline's `battles`, as `GetTurn` and the stream carry them to the players (by start, the seasons' finales among them,
in the players' words: no set's name), for the promo module's `ListTeasers`, which the teasers job reads to post a
battle's teaser a day or so before it. `get_timeline_handler` reads them through the turn's own query (`turn_query`), so
a module sees exactly the battles the players see coming.

## The game client

**`gamemaster.v1.GamemasterService`, on the public router, is what the client reads to give a battle its look, to
count down to the next one, and to play a debrief.** Its `Turn` is the kind of the running entry (plain when none runs),
its `description` (empty when none runs), `since` when the turn began (unset before any entry), `ends_at`, when the
running entry ends (unset when none runs), `entry_id`, and for a running battle that is a round, `round_id` and
`times`. **While a season's finale plays**, the turn is kind battle, its description, its window, `round_id`
`season-N/finale`, its `times` and `ends_season`, with no `entry_id`; which finale is the season running now
(`Plan.FinaleAt`). **Never the rule set's name**: the query (`turn_query`) reads the entries and the seasons and computes the
turn, the plan and the timeline by the domain's rules, and answers in the published language only.

**The `Timeline` is the battles to come**, next to the turn: each entry of kind battle that has not started
(`Schedule.BattlesAfter`) and each season's finale that has not started (`Plan.FinalesAfter`), by start, a tie going to
the entry made first then the finale, as a `Battle`: its entry id (empty for a finale), its start, its end, its
description, its `times`, its `round_id` when it is a round, and `ends_season` for a finale alone. **Never a plain entry**: a quiet antibot change stays the operator's. An entry to come
may still be moved or deleted; the stream sends each change within a second, so a countdown is fixed at once (the user
lifted the rule "no entry to come crosses", 2026-10-27). **The timeline carries the seasons and the day too**:
`current`, the season that runs (unset between two), `next`, the first that has not started, each a
`Season{number, starts_at, ends_at, book_id, finale_round_id}` (the finale's round empty for a season with none),
`ended`, every season over, by number (`Calendar.EndedBy`), for the client's Hall of Fame, and `today`, the day in
progress (`Day{number, starts_at, ends_at, round_id}`; unset between two seasons and from a season's last cutoff to its
end).

**The `Debrief` is the last moment scoring scored**: the latest row of `scored_rounds` and `closed_books` by its end, a
book first at one time (it closes after its rounds), as the `DayEnded`, `BattleEnded` or `SeasonEnded` the outbox
recorded for it; unset before any, and for a moment the plan no longer knows.

**`ListenForEvents` is how the client follows them: no polling.** A `GamemasterEvent` is a `oneof` of `turn`,
`timeline`, `debrief` and `heartbeat`, as the other live streams (see [The live streams](live-streams.md)). The stream
sends the turn, the timeline and the debrief (when there is one) as its first events, then each one again only when it
changed, within a second, and a heartbeat every `httpServer.streamHeartbeat` meanwhile. So the client needs no read at
the entry's end: when the entry ends, or one above it starts, the next turn arrives and the look changes then (and the
battle that started leaves the timeline); `ends_at` is for a countdown. `inprocess_turn_feed` is the source: a runner
(`gamemaster-turn`) that, while at least one stream follows, reads them each second through `turn_query` and hands them
to every stream when any differs from the last one read; the handler sends the part that changed. A new stream gets the
last read at once, and the first one after nobody followed waits for a fresh read. A failed read is logged by
`log_turn_reader` and the next second's read sends. Nobody following, it reads nothing. The handler returns when its
context ends, so the drain ends it cleanly.

**`GetTurn` is the same turn, timeline and debrief as a cached GET**, for a reader that does not follow the stream. It
is `NO_SIDE_EFFECTS`, so Connect sends it as an HTTP GET, and `gamemasterv1controller.NewCacheInterceptor` sets
`Cache-Control: public, max-age=5, s-maxage=5` on the answer (the map's pattern, see [The map load](map-load.md)):
an answer read within five seconds of a change may still say the turn before it.

**`GetSeasonTotals(season)` is what the players did on the map during a season that ended**, for the Hall of Fame's
numbers: planet's `LedgerTotals` (takes, strikes, spreads, encloses, bombs, shields, fortifies, accounts) over the
season's window, asked through `planet.v1.InternalService/GetLedgerTotals` (`season_totals_query`). NotFound for a
season that has not ended (`season.ErrNotEnded`), so the public can name no other window. **A sealed season's
totals are the ones kept in `gamemaster.season_totals`**: the `gamemaster-totals` runner (`keep_totals_usecase`,
`log_keep_totals`, at boot and every 10 minutes) asks planet once for each sealed season with none kept, oldest first,
and keeps the answer as protojson (`totals ->> 'takes'` in psql; the first kept stays). Sealed is the same rule as the
replays': the next season's map was reset (`moments.Plan.Sealed`). So the season's rows can then leave planet's ledger
([The ledger's archive](ledger-archive.md)). An ended season not kept yet, the break before the next reset among them,
is still asked of planet: it reads the window alone, between its positions on the primary key
(`postgres_ledger_positions`, see [Inside the planet module](planet-module.md)), once per season and process
(`singleflight`, a caller that leaves does not stop it, 2 minutes at most). The cache interceptor lets a browser keep
the answer a day.

**`GetSeasonReplay(season, finale)` is the map during a season that ended, or during its finale**, for the client's
season map: every 30 minutes over the season, every 10 seconds from the finale's start (`Window.FinaleStartsAt`) to the
season's end. It is read from a snapshot built once ([below](#an-ended-seasons-replay)).

## An ended season's replay

**An ended season never changes, so its replay is built once** (the owner, 2026-11-30): a revert stops at the current
season (see [Operator tools](admin.md#manual-bans-findplayers-topplayers-banplayer-unbanplayer-revertplayer-inspectplayer)),
and each part of an ended season (the season, and its finale if it had one) is a snapshot on R2 that
`GetSeasonReplay` streams.

- **A season is sealed once planet reset the map of the season after it** (`moments.Plan.Sealed`, from
  `reset_seasons`): until then the last reset is the ended season's, and a revert still reaches it. A part with no
  snapshot is NotFound, as a season that has not ended and a finale it did not have: the page shows no replay. Season 1
  ended 2026-11-28 21:00 and season 2's reset came at 21:15, so a replay waits for the break and its build.
- **Each part is built once, one at a time, outside any request** (`build_replays_usecase`, its runner
  `gamemaster-replays`, at boot and every 10 minutes): each part of a sealed season with no snapshot, oldest first, the
  season then its finale (`replays.DueOf`). It asks planet's `InternalService/GetMapHistory` (`rpc_planet_histories`),
  which reads its whole ledger for one caller at a time, 10 minutes at most from its turn, with an hour per part; writes
  the answer to R2 (`s3_replay_bucket`, under `gamemaster/season-replays/`, with the shared `cps3`); and keeps its key
  in `gamemaster.season_replays` (season, part, key), once: the first kept stays. A part that fails waits for the next
  run, and the parts after it too. `log_build_replays` logs each part built at Warn, a failure at Error.
- **The snapshot's format is the backend's alone**: `GetSeasonReplayResponse` as protobuf, gzipped. The bucket's
  prefix is private (`media.clickplanet.lol` does not serve it), so the client reads the wire's contract and nothing
  else. If the proto changes one day, the backend rewrites its snapshots.
- **It is copied to the caller as it comes, never decoded nor held whole** (`get_season_replay_handler`): the handler
  reads the key (`season_replay_query`), opens the object (`cps3.Bucket.Open`) and copies it through. A caller that
  takes gzip (every browser) gets the bytes as they are, `Content-Encoding: gzip`, with their length; any other gets
  them gunzipped as they come. `Cache-Control: public, max-age=86400, s-maxage=86400` and `Vary: Accept-Encoding`: a
  browser keeps it a day.
- **It speaks Connect's unary protocol itself**, because a Connect handler marshals its whole answer in memory, then
  compresses it into another buffer, for each request: a season's replay is tens of MB. So the handler reads the
  request (a GET as the page sends it, `encoding=proto`, base64 or not, or a POST of `application/proto`, uncompressed;
  JSON is refused, `InvalidArgument`) and writes each error with connect's `ErrorWriter`.
  `gamemasterv1controller.NewGamemasterServiceHandler` routes its path to it and the rest of the service to the
  generated handler. No interceptor runs on it, so it is outside the error net: it logs what is not the caller's
  fault as the net does (`rpc failed`) and answers `internal error`. The wire, `GetSeasonReplayRequest` and
  `GetSeasonReplayResponse`, did not change.
- **Off** (`gamemaster.replays.enabled` false), nothing is built and every replay is NotFound.

**Until 2026-11-30 the gamemaster asked planet for a part at its first read after each boot and after each revert,
and kept it in memory** (`season_replay_query`, `GetMapHistory`'s `kept_forgetting` and `kept`). On 2026-11-29 four
parts were built at once and the box ran out of memory for 20 minutes (see [A revert erases the takes it
forgot](revert-erasure.md#the-caches)).

## Tests

The rule is pinned by `schedule_test.go` (priorities, ties, the end, since when, two entries of one set, the turn's
kind, its window, the battles after a time and their order) and `entry_test.go` (only an entry to come changes, every
reason, a kind nobody knows, a battle's times 1 to 10 and a plain entry's none). `schedule.StoreContractSuite` runs on
the memory and postgres stores. `finale_test.go` pins the finale's window, its rules, an end that stays once it started,
and a moved end that moves it. `season`'s tests pin the calendar's rules and the days (season 0's day 1 ends 2026-10-08
21:00, day 24 2026-10-31 21:00, none from 21:00 to 23:00), and `season.StoreContractSuite` runs on both stores.
`moments`' tests pin the ids read back, a day cut by a battle at its end and one at its start, a battle ended early that
gives the rest of its day to the day after, a battle to come inside a day that leaves it whole until it starts, the
battle that runs at a time (the finale included), the battles that fit (season 0's Final Battle, battles at a cutoff, a
plain entry under the finale, a battle that ended) and each clash; `moments.StoreContractSuite` (each round and book
kept once, each season and battle told once, a day told again when its end moves) runs on both stores. The entry and
season use cases' tests pin a battle over the finale refused, a moved battle judged in place of the one kept, and a
finale at no cutoff refused.

The replays: `moments`' plan test pins a season sealed once the map after it is reset; `replays`' test each part of a
sealed season due once, oldest first, and none for a finale a season did not have; `build_replays_usecase`'s each part
built once, one after the other, none before the reset, and a part planet did not answer built at the next run;
`season_replay_query`'s postgres and bucket suite a part kept read back as `GetSeasonReplayResponse`, the first kept
staying; `get_season_replay_handler`'s the real Connect client by GET (as the page asks) and by POST, a caller that
takes no gzip, a part not built (NotFound), a failure that names no cause and a JSON request refused; and
`gamemasterv1controller`'s that the service routes `GetSeasonReplay` to it and the rest to Connect.

The totals: `keep_totals_usecase`'s each sealed season's totals kept once, oldest first, none before the next reset, and
a season planet did not answer asked at the next run; `postgres_totals_store`'s each season kept once, the first
staying, readable in psql; `season_totals_query`'s a sealed season answered from the table without asking planet, and
an ended one not kept asked of planet once.

**`finalnight`'s test is the safety net for Sat 31 Oct**: season 0 as the migrations seed it, from the start of day 24
to after 23:00, second by second through `play_schedule_usecase`, `play_plan_usecase`, `play_maps_usecase` and a fake
scoring that answers each call at once: planet and the antibot are told `rush` at
21:00 and `default` at 23:00 and nothing else; `CloseRound season-0/day-24` then `OpenRound season-0/finale × 3` at
21:00, `CloseRound season-0/finale` then `CloseBook season-0` tiebreak `season-0/finale` at 23:00; and the outbox
holds `DayEnded` day 24, then `BattleEnded` (`ends_season`), then `SeasonEnded` with that finale.
`postgres_season_store`'s test pins the seed: season 0's finale, rush × 3, 31 Oct 21:00 to 23:00.

**`play_scoring_usecase`'s test is the Final Battle night** too: `CloseRound season-0/day-24` then `OpenRound
season-0/finale × 3` at 21:00, the closes at 23:00, nothing in between, and a boot at 23:05 that sends nothing, since
scoring answered each close. It also pins a moved season end that moves the finale, a day cut by a season end moved before its cutoff
(its close then the book's, no tiebreak, again after a boot before scoring answered), a running battle entry cut the same way and no finale, a
boot mid-day (the book and the running day opened, the ended days closed), a close called again each minute until
answered with the book held back, an answer that cannot be kept called again, a refusal not called again, the Final
Battle and the season's end each recorded once, a missed day told nobody, and nothing before any season.
`play_schedule_usecase`'s test pins a finale's set played over its window and above an entry at the highest priority.
`rpc_scoring_books`' test pins each command in scoring's words, each answer, and which codes are refusals for good;
`rpc_rule_set_plays`' that every module plays the set, that the antibot alone leaves planet and the offers on theirs,
and that the offers' refusal is the schedule's too.

`tell_starts_usecase`'s test pins a season and a battle each told once as it starts, and not again on the next tick nor
after a second boot; the Final Battle told with `ends_season`, no entry id and its number among the season's battles; a
boot after a battle ended that tells the day after it and not the battle; a boot between two seasons that tells nothing
of the season that ended; and a failed keep that tells nothing. It keeps the day's tests: a boot tells the day that runs
once, the next day at the cutoff, none after the season's last cutoff, and a day cut by a moved season end told again
with its new end, while its season is told once.

`turn_query`'s test pins the public read while a battle runs (its id and round among it), after the last one ended and
before any, the timeline (a battle to come in the players' words with its times, round and finale, no plain entry, none
once started), the seasons with their books, today (whole before a battle inside it starts, from the battle's end once
it ran), and the debrief (none before any, a day, then the season's end after the round that ends with it);
`cache_interceptor_test.go` pins the GET and its header. `inprocess_turn_feed`'s test pins the feed (a stream gets the
turn once read, another at once, each change to every stream, a battle added, edited or deleted sent, a new debrief
sent, a turn that holds not sent again, nothing read with nobody following, a failed read) and
`listen_for_events_handler`'s the stream (the turn, the timeline then the debrief first, only the part that changed
after, the heartbeat, the feed left when the stream closes, a clean end when the feed closes). The runner's test pins a
call at boot and at each change, none once every module played it, and a call with no answer made again a minute later
with the turn's decision time. The smoke test
`TestLastABattleOfTheScheduleIsPlayedByPlanetTheAntibotAndTheOffersAndScoredByScoring` adds a battle entry that ends at
the next cutoff on the console listener, waits for the modules to play it and scoring to open its round, reads its kind
and its end on the public listener, and opens the stream, whose first event is it. It runs last, by its name: its battle
takes the rest of today, and the other smoke tests need a day. The suite's season 0 ends at 23:00, so its 2 h finale
starts at the cutoff.

## A freeze over the break between two seasons

The map is frozen over a break the way any set plays (see [A frozen map](rules.md#a-frozen-map)):

1. Ops → Game rules: Copy `default`, name it `frozen`, tick "Frozen: the map takes no play". Save.
2. Ops → Box & quiz rules: in the boxes' sets and in the quizzes' sets, Copy `default`, name it `frozen`, tick
   "Frozen". Save. In what a box or a right answer holds, Copy `default` and name it `frozen`: it has no Frozen of its
   own, but every module keeps the set's name. Production's `frozen` came across frozen from planet's on 2026-11-11 (see
   [The bonuses](bonuses.md#where-the-sets-came-from)), the quizzes' from the offers' on 2026-11-13 and the boxes' on
   2026-11-15. A set there not frozen still offers boxes and quizzes, and refuses them when taken, through planet's
   freeze.
3. Ops → Anti-bot rules: Copy `default`, name it `frozen`. Save.
4. Ops → Rule schedule: add a plain entry `frozen` from the season's end to the next season's start, priority 1. It
   starts as the Final Battle ends, so it overlaps no finale.

At the next season's start the freeze ends, the season opens its book and day 1, and **the map is reset** (see
[The map reset](map-reset.md)).
