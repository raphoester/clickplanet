# Flag missions (`internal/flagmissions/`)

**Every flag has one mission a day, which all its players do together, and which gives the flag season points.** It
reads the gamemaster's days (`DayStarted`), planet's facts (`TilesTaken`, `ShieldsStruck`, `GetTerritories`,
`GetCountrySizes`, `GetAllegianceOf`) and scoring's season table (`scoring.v1.InternalService/GetTable`), and commands
scoring to grant points (`scoring.v1.GrantPoints`), over Redis, as scoring asks planet what each country holds: neither
ever imports, calls or hears the flag missions. It tells each mission done (`FlagMissionDone`) to whoever listens: the
announcements, which show it in the chat. Its public route, `/flagmissions.v1.FlagMissionService/*`, is listed in
`deploy/vps/caddy/Caddyfile`, as every service's is.

**A module of its own since 2026-12-02**: it was the missions module's `flagmissions` package. The flag's missions and
the players' own change for different reasons (from 2026-10-25 to 2026-12-02, 17 commits touched only the flags'
files, 11 only the players', none both), and the flag's need the gamemaster's days while the players' do not: see
[Why it left the missions module](#why-it-left-the-missions-module).

```
internal/flagmissions/
  module.go                         Config (database, redis), NewModule
  internal/
    days/                           DayID, BookID, Day (a day the gamemaster told: its round's id, its season's book, its
                                    start and its end), ErrNoDay; GroupsOf (a batch's facts by day and by flag, each
                                    day read once); the Store port and its contract suite, TestingDayAt
      postgres_day_store/           the Store over days
      inmemory_day_store/           the same port in a map, behind the testing tag
      usecases/keep_day_usecase/
    flagmissions/                   Take and Strike, Order (TakeIn, BreakShields), MissionID, Day (a flag's day), Done,
                                    Draw, World, Ground and Holding (the map it is drawn on), LedgerMark, Standing (the
                                    season's table) and its Standings port, ErrUnsettled, Briefing; the Store port and
                                    its contract suite
      postgres_flag_day_store/      the Store over flag_days and flag_missions
      inmemory_flag_day_store/      the same port in a map, behind the testing tag
      rpc_planet_world/             what each flag holds and each ground's size, from planet.v1.InternalService
      rpc_planet_allegiance/        the flag an account pledged, from planet.v1.InternalService/GetAllegianceOf
      rpc_scoring_standings/        the table of the day's season, from scoring.v1.InternalService/GetTable, kept a second
      scoringgrant/                 a flag mission done as the scoring.v1.GrantPoints command
      flagmessage/                  a flag mission as flagmissions.v1.FlagMission, GetFlagMission's answer, and a flag
                                    mission done as the flagmissions.v1.FlagMissionDone event
      redis_outbox_sender/          what the outbox relay sends with: the points as commands, FlagMissionDone as an event
      inprocess_flag_feed/          wakes the account's open streams when its flag's mission moved, in this process
      usecases/record_flag_take_usecase/  record_strike_usecase/  get_flag_mission_usecase/
                listen_for_events_usecase/
    rules/                          Rules, the numbers a flag's mission is drawn with, one document the operator edits;
                                    the Store port; ErrInvalidRules
      postgres_rules_store/         the Store over rules, and the flagmissions.Sizings each draw reads
      usecases/save_rules_usecase/  audit_save_rules/
    flagmissionsv1controller/       FlagMissionService and AdminService (bags), the session interceptors, the caller
      get_flag_mission_handler/  listen_for_events_handler/  list_flag_days_handler/flag_days_query/
      get_rules_handler/rules_query/  save_rules_handler/
    subscribers/                    day_started_subscriber/  flag_tiles_taken_subscriber/  shields_struck_subscriber/
                                    log_subscriber/
    migrations/
```

- **A day is the gamemaster's**, never a clock of the module's own (the owner, 2026-10-29: two cutoffs that happen to
  match are brittle). The gamemaster tells each day as it starts, `gamemaster.v1.DayStarted` (`flagmissions-days`,
  `day_started_subscriber`, `keep_day_usecase`), and the module keeps it in `days` (`day_id`, the round's id such as
  `season-0/day-22`, `book_id`, the book of its season in scoring such as `season-0`, `season` and `number`, its place
  among the season's days, `starts_at`, `ends_at`): a day told again, when a moved season end cut it, keeps its new end.
  **A fact counts in the day told that runs at its time** (`days.Store.DayAt`). **No day, no flag mission**: between
  two seasons, from a season's last cutoff to its end, and while any battle runs, a take or a strike counts nothing and
  `GetFlagMission` answers none. **After an arena battle, the day is told only once the map from before it is back**
  (see [Arena battles](arenas.md)), so the draw reads the world's map played again. **A fact can come before its day**:
  the day and the facts come on separate streams, so a take of the first second or so of a day may find no day yet
  and count nothing.

## The mission

**One mission a day for the whole flag, the same for each of its players: done once, it gives the flag 3 to 10 season
points, the more the less the flag has won in the season so far.** Every player of the flag counts on it. A new concept with its own lifecycle (a
day and a flag), so it has its own package and store (`flagmissions`), and since 2026-12-02 its own module.

- **`Draw(day, flag, world, yesterday)` is the mission**, seeded by the day and the flag: **its kind**, evenly between
  the ones the map allows: `TakeIn{Ground, Goal}`, tiles taken for the flag on a big ground (`World.GroundsOf`, the
  grounds a player's mission is drawn on, by the same floors), or `BreakShields{Flag, Goal}`, shields of a rival broken (`World.RivalsOf`, drawn by
  the ground it holds, so the leaders share the heat). A map with neither gives a day with no mission.
- **A rival has the shields for its goal** (`shielded`): the shields standing on its tiles at the draw
  (`World.ShieldsOf`, planet's `GetTerritories`) are the goal or more. With no rival that has them, the day is a
  conquest: a shield goal cut to the few a rival has would ask next to nothing (Seychelles had 3), where a conquest
  always has a ground with room on today's map. Until 2026-11-17 a rival was drawn whatever its shields: Poland, which
  took and broke 41,000 the day before, was told to break 12,370 of Seychelles' shields on season 1's day 17, while
  Seychelles held 18,272 tiles and 3 shields (the owner: "there's a bug to fix here").
- **Its numbers are the operator's** (see [The rules](#the-rules)): the goal's part of the day before, the least goal,
  the most goal, and the points for the season's leader and for a flag with no season points, a `Sizing` that
  `Briefing.Of` reads at each draw and hands to `Draw`. The formulas stay in code; below, the numbers are those of 6 Nov 2026.
- **Its points come from what the flag won in the season beside the leader** (`pointsOf`, the owner's choice,
  2026-11-16: the flag missions are there to give the underdogs their chance, so the leaders of the season's race get
  less): most − (most − fewest) × the flag's season points ÷ the leader's, rounded, from the table of the day's season
  at the draw (`Standing`, scoring's `GetTable` on the day's `book_id`, `rpc_scoring_standings`). With 10 and 3, the
  leader gets 3, a flag with half its points 6, a flag under 1/14 of them 10; on a season's first day nobody has points
  and every flag gets 10. The table counts every round scored and every grant, flag missions included, so a flag that
  keeps winning them is worth less the next days. A flag's size on the map counts no more: the biggest flag that has won
  little is worth much (the owner chose replacing the size over taking the lower of the two). A book scoring has not
  opened yet (a season's first day can be told before the gamemaster's open reached scoring) is a table with no points.
  From 2026-11-05 to 2026-11-16 the points came from the flag's tiles beside the biggest flag's, from the map at the
  draw: Ireland, the biggest on the map, got 3 every day while Poland, taking 26,000 tiles a day, got 7, and Germany
  got 10 on season 1's day 14. Until 2026-11-05 the points were drawn 3 to 10 evenly: in Season 1's first five days the
  flags holding 5% of the map or more won 57 points from missions, the flags under 0.5% won 13.
- **The draw waits for the rounds before its day to be scored**, up to two minutes into the day (`settleWithin`): a
  flag draws at its first take of the day, often in the first second, when the gamemaster may not have closed the day
  before or a battle between yet, and the table would lack up to 25 × the round's times points. Scoring's table names
  the book's rounds open (`open_round_ids`), and a table with one open but the day's own is not settled: `Briefing.Of`
  draws nothing and answers `ErrUnsettled`, so the take or the strike is told again (2 s later, then 4, 8…), and
  `GetMissions` answers no flag mission yet. Each of those reads and takes told again asks for a draw, so the table
  scoring answered is kept a second (`keptFor`) and answers them all. Two minutes in, the day is drawn from the table as it is: a fact that
  fails 8 times, about four minutes, is dropped (`redis.maxDeliveries`), and a scoring stuck closing a round must not
  cost the flags their takes. Grants of other flags' missions done earlier in the day count in the table a later draw
  reads; they move the leader by 10 at most.
- **A ground has room for its goal** (`conquest`): its room is its tiles the flag does not hold (`Ground.Open`), and the
  ground is drawn evenly among those with room for the goal, so a busy flag is sent to Russia, Antarctica, the US, China,
  Canada, Brazil or Australia, and a quiet one anywhere big. With none, the ground with the most room, and the goal cut
  to it, rounded down to 10. Until 2026-11-02 the ground was drawn among all seventeen whatever the goal: France was
  told to take 8,000 tiles in Sudan, which has 3,536 (the owner: "this is ridiculous"). **That day was drawn again**:
  migration `20261102070000_redraw_conquests` deleted the conquests not done of the day that ran on 2 Nov at 06:00 UTC,
  so each of those flags drew again with the room at its next take or read, from 0 progress, keeping what its day had
  counted (the owner's choice: tile missions only, and tomorrow's goal sized from the whole day). A conquest done kept its
  points, and a shield mission, which the bug never touched, stayed.
- **The goal is 30% of what the team did to other flags the day before**, all on the one target, so a busy flag gets a
  big goal and a small one a small one (`goalOf`): 30% of the tiles of other flags its players took and of all the
  shields they broke (`Day.attacks`), anywhere and on anyone, for either kind, at least 250 (`leastGoal`) and at most
  5,000 (`mostGoal`), rounded down to 10. A tile of another flag taken and a shield broken are a click on another flag
  each, so both kinds ask the same. **A blank tile taken sizes nothing**: until 2026-11-30 every tile taken counted, and
  after Season 2's first day, a land rush on a blank map, day 2 asked Poland for 22,070 tiles in the USA for 3 points
  (none done), Turkey for 34,410 of Italy's shields for 4, Italy for 21,330 tiles in India for 5 and Hungary for 12,200
  shields for 6 (the chat: "take 21k tiles in India for 5 points what the hell", "Leave its impossible").
  **The most goal cuts a goal no team finishes**: late in Season 1 the big flags got 24,000 to 26,000 tiles, and the
  strongest team's best day finished about 8,440. It cuts the goal before the draw looks for a ground with room for it
  (`conquest`) and a rival with the shields for it (`shielded`), so a cut goal finds more of both; it is the least or
  more, so a goal is never under the least. The least is about ten minutes of one player's clicks, near a small flag's whole day,
  and is for a flag that did little the day before and for a season's first day. **The goal follows the team, not one
  player**: a flag of one player gets a goal of a third of one player's day. A flag puts some 5 to 10% of its day on
  one drawn ground by itself (France on Russia, 7% from 3 to 6 Nov), so 30% is done when its players go for it.
  Until 2026-11-06 it was half of the same kind only, at least 100 tiles or 30 shields: a flag that took open land
  broke few shields, so its shield goal stayed tiny, and the day after a battle every flag got the least (France: 30 of
  Sweden's shields for 9 points; the owner: "STUPIDLY EASY"). Until 2026-11-05 the goal was 50% for 3 points to
  100% for 10, at least 1,000 to 2,000 tiles or 300 to 600 shields: a flag under 0.5% of the map finished 2% of its
  140 days in Season 1's first five, its median goal 1,570 tiles while all its players took 180 to 360 a day (the user:
  "easier to reach for underdogs"). Until 2026-11-01 a mission gave 1 to 3 points (the owner: "1 to 3 is ridiculous").
  Until 2026-10-29 it was 20% to 40%, at least 300 tiles or 100 shields, and the first day after the deploy every flag
  got "break 150 shields" for 2 points (the owner: "the WHOLE TEAM works for it").
- **A flag's day counts what all its players did** (`Day`): every take for it (`takes`), the takes of a tile another
  flag held (`takes_from_flags`, from each tile's `previous` in `TilesTaken`, as a player's `TakeFrom` reads it; a blank
  tile and the flag's own are none) and every shield it broke (`strikes`), the last two for the next day's goal, and the
  mission's progress, one counter from 0. **A day kept before the count existed counted no takes from flags**: migration
  `20261130125756_goals_from_flags` added `takes_from_flags` with none (NULL, `TakesFromFlagsUncounted`), such a day
  counts none after it, and the goal drawn from it is 30% of all the tiles it took and its shields, as before, at most
  `mostGoal`. That is the day open at the deploy for each flag whose day was kept before it (at its first take, shield
  broken or read): a part counted would size the next goal from part of a day, and every take, cut to the most, is
  what the flag did at worst. A flag day kept after the deploy counts them from its start. **`Briefing.Of(day, flag)`
  draws once and keeps it**, at the flag's first take, shield broken or read of the day, from the map then, the
  season's table then and the day before (`days.Store.DayBefore`, the day before it in its season, `number` − 1); a season's first day has none, so its
  goal is the least. **A battle between two days does not break the chain**: it takes its time from a day (see
  [A battle and the days](gamemaster.md#a-battle-and-the-days)), so the day before ends before the day starts. Until
  2026-11-06 the day before was the day that ended as this one started, so the day after a battle had none: on
  season 1's day 6, after a battle from 20:00 to 21:00, every flag got the least goal, 100 tiles or 30 shields (the
  owner: "STUPIDLY EASY"). Migration `20261106120000_day_numbers` numbered every day kept from its id. The store's first `KeepDay` wins. **A day kept with
  no mission is drawn again** at its next take, strike or read, and `KeepDay` gives it the first mission kept after,
  with the counts it already kept: that is how an operator's fix redraws a day, by deleting its `flag_missions` row
  (2026-11-02). Only a map with nothing to aim at draws no mission, and today's map always has a big ground the flag
  does not hold, so this costs no read of the map per take. `OfPlayer` is the day of the flag the account plays now
  (`GetAllegianceOf`), none with no flag.
- **Counted from two facts, each in its own group**: `TilesTaken` (`missions-flag-takes`, `flag_tiles_taken_subscriber`,
  `record_flag_take_usecase`), and `ShieldsStruck` (`missions-flag-strikes`, `shields_struck_subscriber`,
  `record_strike_usecase`), the shields a click, a spread, an enclose or a bomb broke: `country` is the flag that
  broke them, each tile's `owner` the shield's. A bomb strikes its own flag's shields too, and they are no shield
  broken. **Both come in batches**, as the player's takes do: each flag's facts of a batch in one call, grouped by the
  day each ran in (`days.GroupsOf`), the flag's day read once (`Briefing.Of`), and one transaction per day and flag
  that folds `WithTake` or `WithStrike` over them and records what they finished once. **A fact told twice counts
  once**: each kind keeps a ledger mark (`flagmissions.LedgerMark`: `counted_takes_below` and `counted_takes_below_index`,
  `counted_strikes_below` and `counted_strikes_below_index`), since a spread's takes and a bomb's strikes share one
  position, and the parts of a big one too. Until 2026-10-29 a strike was a `ClickTried` whose outcome was `STRUCK`:
  only the tile clicked counted, never a spread's, an enclose's or a bomb's (the owner found it the day it shipped).
- **The fact that finishes it gives the points, once** (`Day.WithTake`, `WithStrike`, `Done`): in the transaction
  that counts it, the use case records `scoring.v1.GrantPoints` in the flag missions' outbox (`scoringgrant.Of`): the mission's id
  as `grant_id`, the flag, the points, and the fact's time (`Done.At`, not the batch's last) as `granted_at`, so
  scoring counts them in the books open then. `flagmissions-outbox` sends it with the events.
- **And tells it, once** (`flagmessage.Done`): in the same transaction, `flagmissions.v1.FlagMissionDone`, the flag, the
  mission as `GetMissions` shows it, done (`flagmessage.Mission`, the one encoder of a flag mission), and the fact's time
  as `done_at`. The chat hears it and announces it in the world and in the flag's room (see the chat's
  [Announcements](chat.md#announcements)); the flag missions never learn who listens. Through the outbox because it is told
  once: a lost publish would never be told again. Migration `20261105200000_flag_mission_done` added it to
  the missions module's `outbox_event`.
- **`FlagMissionService/GetFlagMission` answers `flag_mission`**, the mission of the flag the caller plays now: its id,
  its points, `done`, and its kind (`take_in` with the tiles taken, `break_shields` with the shields broken). None with
  no flag, no day, no mission that day, or while the draw waits for the season's table. Until 2026-12-02
  `missions.v1.MissionService/GetMissions` answered it beside the player's own (field 5, `reserved` now).
- **The player hears it on a stream of its own** (`FlagMissionService/ListenForEvents`, `stream FlagMissionEvent`):
  the caller's flag mission as `GetFlagMission` answers it as the stream opens, then again after each take or strike
  of the caller is counted, a second apart at most (`listen_for_events_usecase.DefaultGap`), and a `heartbeat` every
  `httpServer.streamHeartbeat`. `record_flag_take_usecase` and `record_strike_usecase` wake the account the take or
  the strike names (`inprocess_flag_feed`, `subscribers.AccountOrNone`: a fact with no account wakes nobody). The
  page follows it beside the missions' stream (see the frontend's [Missions](../../frontend/docs/missions.md)).
- **Kept in `flag_days`** (`day`, the day's id, `flag`, `takes`, `takes_from_flags`, `counted_takes_below`, `counted_takes_below_index`, `strikes`,
  `counted_strikes_below`, `counted_strikes_below_index`) and **`flag_missions`** (`mission_id`, `kind` of the enum `flag_mission_kind`, the kind's
  own fields in `payload`, `points`, `progress`, `done`): a day with no mission has no row there. They name no account, so `PlayerForgotten` leaves them.

## The rules

**The numbers a flag's mission is drawn with are one document in postgres, edited from the backoffice** (Ops → Mission
rules) or by the connector (`flagmissions_save_rules`), not constants in the code (the owner, 2026-11-06: "we should be able to handle
this directly from the backoffice"). `flagmissions.v1.Rules`, the goal's
percent of the day before (1 to 100), the least goal (10 or more), the most goal (the least or more, since 2026-11-30),
and the points for the season's leader (1 or more) and for a flag with no season points (that to 100); until 2026-11-16
the same two numbers were for the biggest flag on the map and a flag holding no tile.

- **One document, no sets and no schedule**: unlike planet's and the antibot's rules, nothing switches it, since a
  battle runs between two days and no mission runs then. `rules` holds one row (`singleton`), the document as
  protojson, seeded by the missions module's migration `20261106180000_rules` with the numbers the code held (30, 250,
  3, 10). Until 2026-12-02 it was `missions.v1.Rules`, which held them under `flagMissions`: migration
  `20261202103800_from_missions` keeps what it held at the top. Migration
  `20261130125756_goals_from_flags` adds `mostGoal` 5,000 to the document kept, whatever its other numbers: a document
  with no most goal cannot play, so the migration must write one, and 5,000 is the most chosen with it.
  `flagmissions.TestingSizing()` is the same, and `TestTheMigrationSeedsTheNumbersTheCodeHeld` compares them.
- **`GetRules`** reads it (`rules_query`). **`SaveRules`** replaces it whole (`save_rules_usecase`): `rules.RulesOf`
  checks every number with `flagmissions.SizingOf`, and a refusal names each, by its name in the proto
  (`goalPercent is 0, and must be 1 to 100`), as `InvalidArgument`. `audit_save_rules` logs each save
  and refusal at Warn with the document.
- **A save plays at the next draw**: `Briefing.Of` reads the document from postgres when it draws a flag's day, which is
  once a day per flag, so most flags draw with the new numbers the next day; a day already drawn keeps its mission. A
  document postgres keeps that cannot play (edited by hand) fails the draw, and the fact is told again.

## The operator's reads

**What the game gave the flags and how far their players took it, to tune the goals and the points from numbers, not
guesses** (the owner, 2026-11-06: "find good numbers rather than guess day after day"). `flagmissions.v1.AdminService`,
on the console and admin listeners like every admin service, so each method is a tool of the connector too
(`flagmissions_list_flag_days`, `flagmissions_get_rules`, `flagmissions_save_rules`, see [Claude as a
connector](connector.md)). The players' own missions are the missions module's `GetMissionTotals` (see
[Missions](missions.md#the-operators-reads)).

- **`ListFlagDays(since, until)`** (`flag_days_query`): each day told that **started** in the window, oldest first, with every flag's day in it, the flag's mission as
  `GetMissions` shows it (`FlagMission`: target, goal, progress, points, done) and what all its players did
  (`tiles_taken`, every tile, blank ones too; `tiles_taken_from_flags`, those another flag held, unset for a day that
  counted none; `shields_broken`; the last two are what the next day's goal is drawn from). A window of 7 days at most: a day of
  every flag is about 15 KB of JSON, and a tool's answer must stay readable. The payload of each kind is read again in
  the query; `TestEveryKindTheStoreKeepsReadsAsItsPlayersSeeIt` keeps each through `postgres_flag_day_store` and asks
  for what `flagmessage.Mission` encodes.
- **It does not keep when a flag mission was done**: `flag_missions` has no time. The chat's announcement has it.

## Why it left the missions module

**The module dependency graph put the missions below the gamemaster for the flags' days alone**
(`cmd/api/modules_test.go`, [the context map](context-map.md)): a player's mission needs no day once it comes one after
another (the owner, 2026-12-02), and the coins, which pay for a player's missions done, could then not keep rule sets
the gamemaster plays (`gamemaster → coins → missions → gamemaster`). So the flags' missions, which need the days, left.
The players' missions keep the name players know them by, the proto package (`missions.v1`: `MissionsDone`,
`MissionsPaid`, `MissionKind`) and their tables, so no listener of a player's missions changed.

- **What moved, and how nothing was lost**: migration `20261202103800_from_missions` moves `flag_days`,
  `flag_missions`, the enum `flag_mission_kind` and `rules` from the missions schema (`ALTER … SET SCHEMA`: rows,
  indexes and constraints with them; a database with no missions schema makes them), keeps the rules' document at the
  top, and copies `mission_days` into `days`, which the missions module keeps for its players until they leave the
  days. `20261202103900_outbox` moves each `scoring.v1.GrantPoints` and `missions.v1.FlagMissionDone` the missions
  outbox had not sent into its own, in order, the event under its new name: `flagmissions.v1.FlagMissionDone` has
  `missions.v1.FlagMissionDone`'s fields and numbers, so its payload reads the same. Both run before any runner starts,
  so no relay sends one twice; scoring grants once per `grant_id` and the announcements show a line once per fact id
  anyway.
- **The groups kept their names**: `missions-flag-takes` and `missions-flag-strikes` read on from where they were, and
  each flag's day keeps its ledger marks, so a take or a strike counts once. `flagmissions-days` is a new group: it
  reads `events:gamemaster.v1.DayStarted` from its start, and a day told again keeps its new end.
- **The announcements read the old stream first** (`cpredis.SubscribeMoved`, `chat-announcements-flag-missions`
  from `events:missions.v1.FlagMissionDone`), so a mission done just before the deploy is still shown.
- **The wire is a hard switch** ([A server restart reloads the page](../../../docs/reload-on-restart.md)): the page reads
  the flag's mission from `FlagMissionService` and follows its stream beside the missions'. The page first, then the
  server.
- **The connector's tools are renamed**: `missions_list_flag_days`, `missions_get_rules` and `missions_save_rules` are
  `flagmissions_list_flag_days`, `flagmissions_get_rules` and `flagmissions_save_rules`; a session started before the
  deploy still lists the old ones.
- **After the deploy**: `XGROUP DESTROY events:missions.v1.FlagMissionDone chat-announcements-flag-missions` once it
  read what it left there, then `DEL events:missions.v1.FlagMissionDone`.
