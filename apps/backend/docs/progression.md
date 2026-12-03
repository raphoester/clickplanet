# Progression (`internal/progression/`)

**How far an account went: the tiles it took, the countries it took them for and from, its daily streak, what it did
with the bonuses, the titles it earned on each track, the title it wears, the season finales it fought, the badges
the page draws beside its name, its streak freezes, and its level, which the page does not draw yet ([Levels](levels.md)).** It makes no account and names nobody: [Player](player.md) says who an account is,
and tells progression when one becomes a player, leaves, comes back or is forgotten. Always on. Schema `progression`.
It was part of `player` until 2026-11-04.

```
internal/progression/internal/
  accounts/                         AccountID, Account (AccountOf): whether an account is linked and when it was made, as player
                                    tells it
    rpc_player_accounts/            the same of one account or a page, from player.v1.InternalService/GetAccounts (2s timeout)
  stats/                            Stats (StatsSnapshot), Streak, Day (DayOf, DayFrom), Counted, TakeMark, and the rules on them (TakeAt,
                                    MessageAt, BombAt, FortifyAt, BonusAt, RightAnswerAt, MissionsPaid, PlayDays, ForgivenDay); the
                                    freezes (freeze.go: FreezeRules and its Part, FreezeGrant, FreezeGrantID, FreezesGranted,
                                    Today, Stats.AsOf); the Store port and its contract suite
    postgres_stats_store/           the Store over progression.stats, under an advisory lock per account
    inmemory_stats_store/           the same port in maps, behind the testing tag
    usecases/record_stats_usecase/  — one change to an account's stats, then progression.v1.StatsChanged
    usecases/forget_stats_usecase/
    rpc_planet_play_days/           the UTC days each account of a page took a tile on, from planet.v1.InternalService/GetPlayDays (1 min)
    usecases/backfill_days_played_usecase/  — every account's days played counted again from planet's ledger, once;
                                    progression.v1.AdminService/BackfillDaysPlayed
      backfill_days_played_usecase/audit_backfill_days_played/  logs every backfill at Warn
    usecases/forgive_missed_day_usecase/  — one missed day counted on an account's streak; AdminService/ForgiveMissedDay
      forgive_missed_day_usecase/audit_forgive_missed_day/  logs every call at Warn, a refusal too
    usecases/grant_freezes_usecase/  — streak freezes given to one account by a grant id; AdminService/GrantFreezes
      grant_freezes_usecase/audit_grant_freezes/  logs every call at Warn, a refusal too
  titles/                           Title (one type per title), Rank, Track (Conquest, Devotion, Chatter, Defense, Bombs, Loot, Quiz, Missions, Fish),
                                    Place, Standing, Catalog (NewCatalog), Career (CareerOf), Careers (Of, PageOf),
                                    SeasonTitles (any season's ten, in season.go),
                                    Holdings, Reconciliation, Book (Shown, Unheld, Grant); the Store port and its contract suite
    postgres_title_store/           the Store over progression.titles
    inmemory_title_store/           the same port in maps, behind the testing tag
    inprocess_title_feed/           the titles each account was just granted, to its open streams, in this process
    usecases/award_titles_usecase/  forget_titles_usecase/
      award_titles_usecase/notifying_award_titles/  publishes what was granted to the feed
    usecases/reconcile_titles_usecase/  — every account the titles the rules give it, no more; progression.v1.AdminService/ReconcileTitles
      reconcile_titles_usecase/audit_reconcile_titles/  logs every reconciliation at Warn
    usecases/grant_season_top_usecase/  — a season's Top 1, 2 or 3 to one player, told to its streams; AdminService/GrantSeasonTop
      grant_season_top_usecase/audit_grant_season_top/  logs every call at Warn, a refusal too
  takes_by_country/                 a read projection, no domain: Take, Forgotten, Takes, Bound, Ledger, planet's messages
                                    decoded, and PostgresProjection (Count, TakeOff, Fill, UnfilledBounds, Forget) over
                                    progression.takes_by_country and its three bookkeeping tables, under an advisory lock
                                    per account
    rpc_planet_account_takes/       a page of accounts' takes before their bounds, from planet.v1.InternalService/GetAccountTakes (1 min)
    usecases/forget_takes_by_country_usecase/
    usecases/backfill_takes_by_country_usecase/  — every account's takes before the first one counted, from planet's
                                    ledger, once; progression.v1.AdminService/BackfillTakesByCountry
      backfill_takes_by_country_usecase/audit_backfill_takes_by_country/  logs every backfill at Warn
  levels/                           XP, Level, Record, Source (one type per XP source), MissionKind, MissionRate (one type per
                                    kind) and its exact Rate, Curve, Standing, Scale, Reconciliation; the Store port and its
                                    contract suite (docs/levels.md)
    postgres_level_store/           the Store over progression.levels
    inmemory_level_store/           the same port in a map, behind the testing tag
    inprocess_level_feed/           each raise, to the account's open streams, in this process
    usecases/raise_level_usecase/   — on StatsChanged: the level raised, told to the feed
    usecases/forget_level_usecase/
    usecases/reconcile_levels_usecase/  — every linked account the level its stats reach; AdminService/ReconcileLevels
      reconcile_levels_usecase/audit_reconcile_levels/  logs every reconciliation at Warn
  wearing/                          the title a player wears: WornOf, Wearable, Showcase (ShowcaseOf), Wardrobe; the Store port and
                                    its contract suite
    postgres_worn_title_store/      the Store over progression.worn_titles
    inmemory_worn_title_store/      the same port in maps, behind the testing tag
    usecases/wear_title_usecase/  forget_worn_title_usecase/
  finales/                          Fight (FightSnapshot), Fights (FoughtIn, PlacedIn), Result, Place, Fighter: who fought a season's
                                    finale, for which flag, and where it placed; the Store port and its contract suite
    postgres_fight_store/           the Store over progression.finale_fights
    inmemory_fight_store/           the same port in maps, behind the testing tag
    rpc_scoring_finales/            the table and the round's players, from scoring.v1.InternalService
    usecases/record_finale_usecase/ — on gamemaster.v1.SeasonEnded: the fights kept, then each fighter awarded
    usecases/forget_fights_usecase/
  nameplates/                       the Store port (Keep, Forget) and its contract suite: an account with a username, as
                                    player tells it
    postgres_nameplate_store/       the Store over progression.nameplates
    inmemory_nameplate_store/       the same port in maps, behind the testing tag
    usecases/keep_nameplate_usecase/  forget_nameplate_usecase/
  departures/                       Departure (Decided), Decision (Leaves, Returns): an account its player asked to delete,
                                    as player tells it; the Store port and its contract suite
    postgres_departure_store/       the Store over progression.departures, under an advisory lock per account
    inmemory_departure_store/       the same port in maps, behind the testing tag
    usecases/decide_departure_usecase/  forget_departure_usecase/
  usecases/listen_for_events_usecase/  — the caller's titles and levels, as it gets them: both feeds, one stream
  progressionv1controller/          ProgressionService and AdminService (bags), the session interceptor, the stream's session reader
    get_titles_handler/  wear_title_handler/  get_takes_by_country_handler/  get_badges_handler/
    get_progress_handler/  get_level_handler/  listen_for_events_handler/
    reconcile_titles_handler/  admin_get_progress_handler/  backfill_days_played_handler/  forgive_missed_day_handler/
    reconcile_levels_handler/  grant_season_top_handler/  backfill_takes_by_country_handler/  grant_freezes_handler/
    get_rules_handler/  save_rule_set_handler/   AdminService's own
      get_rules_handler/rule_sets_query/   PostgresQuery: every rule set as kept
      admin_get_progress_handler/admin_progress_query/   PostgresQuery: what progression keeps of one account, a guest's too
    get_titles_handler/titles_query/  get_badges_handler/badges_query/
    get_progress_handler/progress_query/  get_level_handler/level_query/
    get_takes_by_country_handler/takes_by_country_query/
                                    PostgresQuery: the response straight from SQL
    inprocess_title_catalog/        the Titles port of three queries: shown, worn and each track, from titles.Catalog
    inprocess_level_scale/          the level's port, from levels.Scale: each source's XP for the operator's GetProgress,
                                    the level kept on its bar and the missions' rates for the public reads
    progressionread/                what the queries share and that knows only the wire: StreakNow, FreezesNow, FrozenNow,
                                    Career, Record and RecordColumns
    caller/                         the account on the context, or Unauthenticated
    progressionmessage/             Title and Titles as progression.v1 messages, for the commands and the adapters
  subscribers/                      the edge for events, as the controller is for the wire
    tiles_taken_subscriber/  tiles_taken_by_country_subscriber/  takes_forgotten_subscriber/
    message_sent_subscriber/  bomb_landed_subscriber/  fortified_subscriber/  bonus_claimed_subscriber/
    quiz_answered_subscriber/  missions_paid_subscriber/  missions_done_subscriber/  stats_changed_subscriber/
    season_ended_subscriber/
    player_created_subscriber/  player_leaving_subscriber/  player_returned_subscriber/  player_forgotten_subscriber/
    log_subscriber/
  migrations/
```

## Why a module of its own

**`player` held identity and progress together, and the two point opposite ways.** Progress hears the whole game:
planet's takes, bombs, fortifies, boxes and quizzes, chat's messages, missions' payments, the gamemaster's season ends,
scoring's finales and planet's reverts. Identity is heard by the whole game: the chat, scoring, support,
the clips and the page ask player who a player is, and planet hears player make one. Together they made three cycles,
each through a part that is progression's now:

- **player ⇄ planet**: player asked planet for the countries a player took tiles for and from, and heard its takes; planet heard `player.v1.PlayerCreated`
  (the offers hear it since 2026-11-11, see [The offers](bonuses.md)).
- **player ⇄ scoring**: player asked scoring for a finale's table and fighters; scoring asks player who has a username.
- **player ⇄ chat**: player heard `chat.v1.MessageSent`; the chat asks player who posts.

**Split, identity is upstream of everything** (player hears auth alone), and progression is downstream: it speaks the
languages of bonuses, chat, gamemaster, missions, planet, player and scoring, and nothing but the browser and the operator speaks
its own. `cmd/api/modules_test.go` pins it: a module depends on another when its code imports the other's proto
package (it calls it, hears its events or sends it commands), `TestTheModulesDependOnEachOtherWithNoCycle`,
`TestNothingButTheBrowserAndTheOperatorTalksToProgression`, and `TestProgressionKnowsPlayerAndNotAuth`.

**Progression knows player, never auth: auth is player's detail.** It hears an account's sign-in, its deletion asked,
its return and its end in player's words (`PlayerCreated`, `PlayerLeaving`, `PlayerReturned`, `PlayerForgotten`), and
asks player, not auth, whether an account is linked and when it was made (`player.v1.InternalService/GetAccounts`). The
session token is the platform's: `cpbootstrap` hands every module one verifier (`props.Sessions`), which takes auth's
key, so progression's code never names auth.

## The wire

`progression.v1.ProgressionService` is public; Caddy routes `/progression.v1.ProgressionService/*`.

- **The caller is the account in the token.** `GetTitles`, `GetTakesByCountry` and `GetLevel` sit behind
  `NewSessionInterceptor` (`cpconnect.NewSessionInterceptor`, always enforcing) as `Identified`: they read only the
  caller's own, so the identity token resumed from the cookie is enough. `WearTitle` is `Attested`: it changes what
  the other players see, so it takes the click token. No token, a bad one, or one with no account is
  `Unauthenticated`. `progression_session_checks{verdict}` counts the verdicts. `GetBadges` and `GetProgress` need no
  token; `ListenForEvents` reads one (below). See [Sessions](sessions.md).
- **`GetTitles`** (`titles_query`) is the caller's showcase (the worn title, and the titles shown, which are the ones
  it can wear) and each track's steps and progress, with its stats as of today.
- **`WearTitle(title_id)`** (`wear_title_usecase`) answers the title now worn, which the page draws beside its own
  name at once. A title the caller does not show is `InvalidArgument` (`wearing.ErrNotWearable`).
- **`GetTakesByCountry`** is the caller's every country, for and against, from the projection (see [Takes by
  country](#takes-by-country)).
- **`GetLevel`** is the caller's level kept, on its bar, and what each kind of mission pays: see [Levels](levels.md#the-public-reads).
- **`GetBadges(account_ids)`** and **`GetProgress(account_id)`** are what anybody may read of a player: see [The
  badges](#the-badges) and [The public card](#the-public-card).
- **`ListenForEvents`** is the titles the caller earns and the levels it reaches, as it gets them: see [A title earned
  reaches the player at once](#a-title-earned-reaches-the-player-at-once).

`progression.v1.AdminService` is the operator's (see [Operator tools](admin.md)), on the console and admin listeners:

- **`ReconcileTitles`** (see [The reconciliation](#the-reconciliation)). It moved from `player.v1.AdminService` with no
  change of behaviour.
- **`BackfillDaysPlayed(dry_run)`** (see [The days played](#the-days-played)).
- **`BackfillTakesByCountry(dry_run)`** (see [The backfill](#the-backfill-of-the-takes-by-country)).
- **`ForgiveMissedDay(account_id, day, dry_run)`** (see [A forgiven day](#a-forgiven-day)).
- **`GrantFreezes(account_id, freezes, grant_id, dry_run)`**, **`GetRules`** and **`SaveRuleSet`** (see [Streak
  freezes](#streak-freezes)).
- **`GrantSeasonTop(season, place, account_id, dry_run)`** (see [Season titles](season-titles.md#the-seasons-best-players)).
- **`ReconcileLevels(dry_run)`** (see [Levels](levels.md#the-reconciliation)).
- **`GetProgress(account_id)`** (`admin_get_progress_handler`, `admin_progress_query`) is what progression keeps of
  one account, a guest's too: the stats as kept (a guest's streak too, which the game never shows), `messages_sent`,
  `days_played`, the freezes held and the days frozen as of today (`stats.freezes_held`, `stats.frozen_days`), the level kept (`level`, 0 for none), the XP its stats give by source (`xp`, a guest's too), the
  missions done by kind (`missions_by_kind`),
  the titles shown and the one worn, and **every** country it plays for and against (`takes_by_country_query`): the public
  card's cut to three is for the public wire. **It is zeros for an account it keeps nothing about, never
  `NotFound`**: whether the account is one is player's to say (`player.v1.AdminService/GetPlayer`). An id that is not
  an account is `InvalidArgument`.
  `no-store`. The back office asks both and composes the player's page (see the back office's
  [Player page](../../backoffice/docs/player-page.md)).

**The clients switched at once** (2026-11-04): player's `GetStats`, `GetTitles`, `WearTitle`, `GetFronts`,
`GetBadges` and `AdminService/ReconcileTitles` were removed, not kept for a transition, and a page reloads when the
backend restarts. `proto/player/v1/title.proto` moved to `proto/progression/v1/title.proto`, in package `progression.v1`.

## Who the others see: nameplates and departures

**Progression keeps its own copy of the two identity facts it needs**, each fed by player's events, so it never
reads player's tables (but once, at its first migration, below).

- **`nameplates`**: an account with a username. `player.v1.PlayerCreated` keeps one (`progression-nameplates`,
  `keep_nameplate_usecase`): an insert that ignores a second, so a delivery told twice changes nothing.
  `GetBadges` and `GetProgress` answer only an account with a nameplate: a guest shows no streak and wears no title
  anywhere, whatever it holds, and an account never named or unknown has nothing to show.
- **`departures`**: an account its player asked to delete. It is player's concept again, in progression's words:
  `player.v1.PlayerLeaving` decides it leaves (`progression-departures-leaving`) and `player.v1.PlayerReturned` that it
  returns (`progression-departures-returns`), both through `decide_departure_usecase`. **The latest decision wins**
  (`Departure.Decided`): the two come on two streams, in either order, and either may come twice. Player tells every
  decision, the ones its own departure no longer keeps too, so progression keeps the latest by `decided_at` whatever
  it hears first. A decision with no time is refused (`ErrNoTime`), so a broken event is buried rather than read as the
  oldest one. `GetBadges` and `GetProgress` leave a leaving account out, exactly as a deleted one: the page shows a
  player nobody can name as deleted. Nothing is deleted, so a return shows it again as it was. `GetTitles`
  and `GetTakesByCountry` (the caller's own) and the operator's `GetProgress` still read it.

## The stats

- **Stats come from `planet.v1.TilesTaken`** (`player-stats`), one event per ledger event, so a spread of seven is
  seven tiles: they share a position and each has its own index. The subscriber takes a batch at once
  (`cpredis.SubscribeBatch`) and records each account's takes of it in one write (`stats.Changes`), so an enclose of a
  continent is one write, not 51,000. A strike on a shield takes no tile and is never
  published. **The streak day is UTC**: a take on the day after `streak_last_day` extends the streak, a take on the
  same day changes nothing, a gap the freezes held cover runs it through the days missed, and a longer one starts it
  again at 1, and a late event older than the last day counts a tile and leaves the streak alone (`Stats.WithTake`, see
  [Streak freezes](#streak-freezes)). The reads take it as of today: a streak whose last day is before yesterday reads
  0 unless the freezes held cover the days missed, and `streak_best` keeps it. The rule is `Stats.AsOf`, and
  `progressionread.StreakNow` the same `CASE` in each query's SQL; `progressionread_test.go` pins the two together
  across UTC midnight.
- **The days played are the UTC days with at least one take**, the streak's days whether or not they follow each
  other (`progression.stats.days_played`, migration `20261115185223_days_played`): see [The days played](#the-days-played).
- **Messages sent come from `chat.v1.MessageSent`** (`player-stats-messages`), one event per message kept
  (`Stats.WithMessage`, `progression.stats.messages_sent`, player's migration `20261003140000_messages_sent`). Every message
  counts: the chat's own rate limit is the only bound. A message is no take, so it neither starts nor extends a
  streak, and a row made by a message alone has no `streak_last_day` (the column is nullable). It is not on the wire
  as a stat: the `Chatter` track's progress is where a player sees it. Counting started with that migration; messages
  sent before it are not replayed.
- **What a player did with the bonuses comes from planet's events and the offers'**, one counter each in `progression.stats` (player's
  migration `20261025120000_title_tracks`): `bombs_dropped` from `planet.v1.BombLanded` (`player-stats-bombs`,
  `Stats.WithBomb`), `tiles_fortified` from `planet.v1.Fortified` (`player-stats-fortifies`), the province's whole size
  (`Stats.WithFortify`), so a 1-tile island taken back and forth is worth one tile each time, `bonuses_claimed` from
  `boxes.v1.BoxClaimed` (`player-stats-bonuses`), a caught box (`Stats.WithBonus`), and `right_answers` from
  `quizzes.v1.QuizAnswered` when `correct` (`player-stats-quizzes`, `Stats.WithRightAnswer`). Those two were planet's
  until 2026-11-11, the answers the offers' until 2026-11-13 and the boxes the bonuses module's until 2026-11-15: each
  group reads what the stream before still held
  first (`cpredis.SubscribeMoved`, see
  [Telling other modules what happened](composite-layer.md#telling-other-modules-what-happened)). A bomb or a fortify with
  no account counts for nobody. None is a take, so none touches the streak, and none is on the wire as a stat: each is
  a track's progress. Counting started with that migration. Bombs and fortifies before it were brought in once from
  planet's ledger, on 2026-10-25, by an operator call since removed; boxes and quizzes before it are nowhere.
- **The fish fried come with the bomb**: `fish_fried` (migration `20261201120420_fish_fried`) adds each bomb's
  `BombLanded.fish` (absent, for a bomb on land, adds 0) in the same rule as the bomb (`Stats.WithBomb(position, fish)`),
  under the bomb's mark, so a bomb told twice fries its fish once. It is the exact sum, never rounded: a `bigint` is 8
  bytes whatever it holds, its top (9.2 × 10¹⁸) is about 7,000 times every fish in the sea, and a total kept to 3 digits
  would stop growing (at 12.3 trillion a 14-billion bomb rounds away). It is the `Fish` track's progress, not a stat on
  the wire. Counting started with that migration, with no backfill: the bombs between #1030's deploy (the first
  `BombLanded.fish`) and this one fried fish nobody counts.
- **The missions done come from missions' events**: `missions_done` (player's migration `20261028180000_missions_done`)
  from `missions.v1.MissionsPaid` (`player-stats-missions`, `Stats.WithMissionsPaid`). The event says how many
  missions the account was paid in all, and the stats keep the highest number heard: an event told twice or late
  changes nothing, a lost one is repaired by the next, and the first one an account hears brings every mission it was
  paid before, back to the first day of missions. A guest is paid only once it signs in, so a mission a guest finished
  and never signed in for does not count. It does not touch the streak, and it is not on the wire as a stat.
  **What was done, by kind, comes from `missions.v1.MissionsDone`** (`progression-stats-missions-done`,
  `Stats.WithMissionsDone`, the `missions_by_kind` jsonb column, migration `20261116092732_missions_by_kind`): a
  guest's too, paid or not, each kind's highest total heard. It is the level's XP from missions (see
  [Levels](levels.md#the-record)), never the Missions track's.
- **The groups kept player's names** when they moved: a group reads its stream from the start, so a new name would
  have counted every fact in the streams again (see [Telling other modules what
  happened](composite-layer.md#telling-other-modules-what-happened)).
- **One way to change the stats.** Each subscriber turns its event into a rule on `Stats` (`stats.TakeAt(position,
  index, at)`, `stats.MessageAt(at)`, `stats.BombAt(position, fish)`, …) and hands it to `record_stats_usecase`, which calls
  `Store.Record(account, change)` and then publishes `progression.v1.StatsChanged`. `Stats` is built from a
  `StatsSnapshot` (`Restore`) and saved from one (`TakeSnapshot`).
- **An event may come twice; it counts once.** The stats row keeps a mark per kind of fact (`stats.Counted`): the
  position and index past the last take (`stats.TakeMark`, `counted_takes_below` and `counted_takes_below_index`) and
  the position after the last bomb and fortify of the ledger it counted, and the time of the last message, box and
  right answer, to the microsecond. A fact at or before its mark was counted already, so a redelivery changes nothing
  (see [Idempotent receivers](composite-layer.md#idempotent-receivers)). A take is counted once the ledger flushed it,
  so the stats never count a take the ledger lost. Stats start the day `player`, which kept them then, was turned on:
  takes before are not replayed.
- **No memory copy: every call reads or writes postgres.** This is not the tile map's pattern on purpose. The map is
  in memory so a click never waits on the database; a take reaches this module over the event bus, so a click already
  never waits on it, and the calls are few (production is ~15 takes a second at peak). A memory copy would load every
  account that ever took a tile at boot, and cost a dirty set, a flush loop and a window a hard kill loses.
- **`Store.Record` is one transaction per call**, under `pg_advisory_xact_lock` on the account: read the stats, apply
  the rule, upsert. A call is one fact, or one account's takes of a batch. The rule stays in Go, and two calls never
  read the same stats. An advisory lock rather than
  `FOR UPDATE`, because a first take has no row to lock; `TestFactsEachSubscriberCountsAtOnceAreAllKept`, the
  subscribers writing one account at once, fails without it.

### The days played

**A day played is a UTC day with at least one take: the streak's day.** It is the first source of the player level to
come (XP slice 1), and nothing shows it to a player yet: only the operator's `GetProgress` answers it.

- **Live, `Stats.WithTake` adds one each time the streak's last day moves forward**: the first take, the next day, a
  day after a gap. A take on the same day adds nothing, and so does a late take older than the last day, as for the
  streak. A take counted already (its mark) adds nothing either, so a redelivery counts no day twice. No other fact
  adds a day.
- **The coins are told each new count** (since 2026-12-02: they sell flag time from a number of days played, see the
  coins' [Flag time for coins](coins.md#flag-time-for-coins)): `record_stats_usecase` records
  `coins.v1.KeepDaysPlayed{account_id, days_played, decided_at}` in progression's outbox, in the transaction that counts
  the day, only when the count rises (`stats.Coins`, `outbox_coins`), as the level tells the bonuses the unlocks. Nothing
  asks progression. The backfill tells nothing: an account's next day of play tells its whole count.
- **The days before the column are counted once, by hand: `progression.v1.AdminService/BackfillDaysPlayed(dry_run)`**
  (`backfill_days_played_usecase`, `audit_backfill_days_played` logs each call at Warn). It pages `progression.stats`
  (500 accounts, account order), asks planet the UTC days each account of the page took a tile on
  (`planet.v1.InternalService/GetPlayDays`, `rpc_planet_play_days`: the postgres ledger keeps every event since
  2026-09-16 with its account; the memory's 72h would not do), and applies `stats.PlayDays(days)` to each account
  through `Store.Record`, under the stats' lock: the days played become the days of the ledger up to the streak's last
  day, that day always counted, and never less than the best streak less the days forgiven and frozen nor than what is
  counted already. **A forgiven day is never counted**, even as the streak's last day (see [A forgiven day](#a-forgiven-day)),
  nor a frozen one.
  - **Only the days up to the last day, read under the lock**, so a day the live count counted is not counted twice;
    **the last day always**, so a take flushed between planet's read and the lock is not lost.
  - **The best streak less the days forgiven is a floor**: the stats count from 2026-09-17, and the ledger holds no
    account on the takes before it. A forgiven day can be in the best streak, so each one comes off it. The rest is an
    undercount for a handful of the oldest accounts.
  - **A reverted take still counts**, as `tiles_taken` never takes one back; a deleted account's takes are nobody's.
  - **An account the page shows unchanged is not written.** The answer is `{accounts, changed}`: every account read,
    and the ones whose days played went up. `dry_run` counts the same and writes nothing. A second run changes
    nothing, so a failed or interrupted one is simply run again.
  - **Run it once after the deploy that added the column, dry run first, off-peak**: each page is one grouped scan of
    its accounts' ledger rows (found through `ledger_events_account_kind`, the times read from the table). The
    connector's tool is `progression_backfill_days_played`.
  - **Run on 2026-11-15 around 20:30 UTC**, at peak hour, on the 4 GB droplet: 2,796 accounts, 2,742 changed, the dry
    run's numbers; a dry run after it changed none.

### A forgiven day

**The operator can forgive one UTC day an account missed, so its streak runs through it:
`progression.v1.AdminService/ForgiveMissedDay(account_id, day, dry_run)`** (`forgive_missed_day_usecase`,
`audit_forgive_missed_day` logs each call at Warn, a refusal too; the connector's tool is
`progression_forgive_missed_day`). It is for a player who lost a long streak to one missed day. The operator decides
each one; nothing calls it alone.

- **The rule is `Stats.WithForgivenDay(day, played, today)`.** The use case asks planet the days the account took a
  tile on (`rpc_planet_play_days`, the backfill's adapter, for the one account) and reads today from the clock. The run
  is counted back from the later of the streak's last day and the day, over the ledger's days, the days the streak
  holds, the days forgiven before and this one. The streak becomes the longer of it and the streak kept, and the best
  streak rises with it. Example: streak 2 (Nov 16-17), best 37 ending Nov 14, Nov 15 forgiven: streak 40, best 40.
- **The day after the last day is allowed** (the player missed yesterday and has not played today). It becomes the
  streak's last day, so the next take extends the streak. Any later day joins nothing.
- **A forgiven day is no take.** The days played, the tiles, the XP and every other stat stay. The stats keep the
  days forgiven (`progression.stats.forgiven_days`, `date[]`, migration `20261117103436_forgiven_days`) only so the
  backfill never counts one as played: the ledger has no take on it, but the streak and the best streak hold it.
- **Refused**, with the rule's sentence: an account with no stats (`NotFound`), today or a later day
  (`InvalidArgument`), a day forgiven or frozen already (`AlreadyExists`), a day played, a day that joins nothing to the streak
  (more than one day after the last day, or apart from its run), and an account that never took a tile
  (`FailedPrecondition`).
- **Through `record_stats_usecase`**, so `StatsChanged` fires and the titles, the level and the badges follow. The rule
  is asked again under the stats' lock (`stats.ForgivenDay`), where a refusal leaves the stats as they are.
- **The answer is the stats before and after** (`Stats`: the streak, its last day, the best streak, as kept) and every
  day forgiven. `dry_run` answers the same and writes nothing. No table of its own: the log line is the record.

## Streak freezes

**An account holds streak freezes, and a freeze is used on its own when the account misses a UTC day**: the player
has no choice. They are progression's, beside the streak: the count is a column of the stats row (`freezes_held`,
migration `20261201183141_streak_freezes`), so a take reads and uses them under the stats' lock.

- **The rule is `Stats.AsOf(day)`**, the streak as of a UTC day (`stats.Today`): the days missed are the days between
  the streak's last day and that day. While the freezes held cover them all, the streak lives through them, each one
  counts on it as a day of the streak, and as many freezes are used. A gap longer than the freezes held breaks the
  streak and uses none: the freezes stay for the next streak.
- **The write is the first take after the gap** (`Stats.WithTake`, through the same rule): it uses one freeze per day
  missed, keeps each one in `frozen_days` (`date[]`), and the streak runs through them to the take, as through a
  forgiven day; the best streak rises with it. A freeze used is not given back.
- **The reads apply it as of today, before that take**: `progressionread.StreakNow`, `FreezesNow` and `FrozenNow`, so a
  player who comes back after a covered gap sees its streak alive, the freezes left and the days frozen. The page shows
  "Streak saved!" from them (the frontend's [streak moment](../../frontend/docs/streak-moment.md)). They are on `Stats`
  (`freezes_held`, `frozen_days`: the days frozen on the streak as of today, the days missed since its last day too), in
  the public card's `GetProgress` and the operator's. The badges' and the tracks' streak read the same rule.
- **A frozen day is no take**: the days played, the tiles and the XP stay. The days played backfill takes the frozen
  days off its floor, and a frozen day is never forgiven (`ErrDayFrozen`).
- **No event of its own**: the take that uses them publishes `StatsChanged`, as any take, and nothing else hears a
  freeze used. The page reads it.
- **A grant gives freezes once by its id**: `Stats.WithFreezesGranted(grant, rules)`. A `FreezeGrantID` is its source's
  name, then the caller's id (`operator:gift-1`), so no two sources' ids meet. The ids granted are kept in the stats row
  (`freeze_grants`, `text[]`), so a grant told twice gives nothing the second time (`ErrGrantedAlready`). **A grant
  past the rules' freezes held is refused whole** (`ErrFreezesFull`), so a sale never pays for a freeze it would not
  keep. A grant of none is refused (`ErrNoFreezes`).
- **The operator's grant: `progression.v1.AdminService/GrantFreezes(account_id, freezes, grant_id, dry_run)`**
  (`grant_freezes_usecase`, `audit_grant_freezes` logs each call at Warn, a refusal too; the connector's tool is
  `progression_grant_freezes`), source `operator`, to test the freezes and give them before anything sells them.
  Through `record_stats_usecase`, so `StatsChanged` fires; the rule is asked again under the lock (`FreezesGranted`),
  and the stats read back say whether the grant is held. Refused: an account with no stats (`NotFound`), no freezes or
  a bad grant id (`InvalidArgument`), a grant id granted already (`AlreadyExists`), a grant past the cap
  (`FailedPrecondition`). The answer is the freezes held before and after; `dry_run` writes nothing.
- **The coins and the euros come later, as sources**: the coins module will sell a freeze through a command in
  progression's words (`progression.v1.InternalService/GrantFreezes`, a grant id per purchase, source `coins`), and a
  sale in euros later with source `euros`. Each is a `FreezeSource` and the same grant, with no change of the model.

### Progression's rule set

**The most freezes an account may hold is `streak.freezesHeld`, in progression's rule sets** (`progression.rule_sets`,
`progression.v1.Rules` as protojson, the `cprules` machinery of the boxes and the quizzes: see [Rules](rules.md)).
Migration `20261201183141_streak_freezes` seeds `default` with **2**. Its part is `stats.Part`
(`stats.FreezeRules`, at most 30). The operator reads them with `AdminService/GetRules` and changes one with
`SaveRuleSet` (`progression_get_rules`, `progression_save_rule_set`); a save of `default` plays at once.
**Progression plays `default`**: the schedule names none of its sets (no `PlayRuleSet`), since a cap held over days is
no battle's knob. A lower cap takes no freeze held back; it refuses grants until the account holds fewer.

## Titles

- **A title is an object, not a row of thresholds.** **Titles are a concept of their own** (`titles/`), beside
  `stats`, with their own `Store` port, contract suite and adapters. `titles` imports `stats`, `accounts` and `finales`,
  never the other way, so an account's stats know nothing of titles: the queries put the two together, as chat's history query
  puts a message and its author together. Each title is its own type implementing `titles.Title`: `ID()` (what the
  store keeps), `Name()` (what the card shows) and `EarnedBy(career)`, which is free to hold any rule. **Each title
  says how it was earned**, in the words the public card shows under its medal (`Standing.Feat()`): a title that stands
  alone is a `titles.Standalone`, with its own `Feat()` ("Joined before November 2026", "Played on Halloween 2026"); a
  rank's feat is its track's, at the rank's threshold (`Track.Feat`: "Took 1,000 tiles", "Dropped 1 bomb"), so the
  words of a track live in one place. A `titles.Career` is the account's `stats.Stats`, its `accounts.Account`: whether
  it is `Linked` and its `CreatedAt`, as player tells it (a guest with no date when nobody knows it), and the season
  finales it fought (`finales.Fights`, see [Season titles](season-titles.md)). `titles.Careers` reads the last two, for
  one account or a page. **A guest earns no title**: `Catalog.EarnedBy` answers nothing for a career whose account is
  not linked, whatever the titles say, so neither the worker nor the reconciliation writes a row for one. A guest has
  no username, so nobody could see its titles anyway; once it signs in, its next take earns them on its whole career,
  OG included. `catalog_test.go` pins each threshold, and that each id is unique and fits the table's `CHECK`. A rule
  that needs more than a `Career` holds widens `Career`, and whoever builds one.
- **Most titles are ranks on a track.** A `titles.Track` is an id, a name, its ranks in order, and
  `Progress(career)`, the number its ranks are measured on; a `titles.Rank` is a title with a `Threshold()`. `Conquest`
  is `Settler`, `Raider`, `Warlord`, `Conqueror` and `Warmaster` (100, 1,000, 10,000, 100,000 and 1,000,000 tiles
  taken; its progress is the tiles taken). `Devotion` is `Loyal`, `Devoted` and `Unbroken` (a best streak of 7, 30 and
  100 days, so a broken streak keeps its rank; its progress is the streak now). `Chatter` is `Talker`, `Chatterbox`,
  `Socialite` and `Icon` (10, 30, 100 and 1,000 messages sent; its progress is the messages sent). `Defense` is
  `Guard`, `Defender`, `Protector` and `Warden` (100, 1,000, 10,000 and 100,000 tiles fortified). `Bombs` is `Bomber`,
  `Blaster`, `Wrecker` and `Destroyer` (1, 10, 50 and 250 bombs dropped). `Loot` is `Looter`, `Hunter`, `Pirate` and
  `Captain` (10, 100, 500 and 2,500 boxes caught). `Quiz` is `Student`, `Expert`, `Professor` and `Genius` (10, 50, 250
  and 1,000 right answers; a guess is right one time in three, so a wrong answer counts nothing). `Missions` is
  `Rookie`, `Agent`, `Operative` and `Spymaster` (1, 25, 100 and 500 missions done; spy words, so no rank sounds like
  another track's). `Fish` is `Fisherman`, `Fish Killer`, `Fish Terminator` and `Sushi Boss` (1 billion, 100 billion, 1
  trillion and 10 trillion fish fried by the account's bombs at sea; a joke track, so a "Fish" ladder that grows more
  violent and a funny top, the owner's names of 2026-12-01). Its feat says the number in words ("Fried 1 billion fish",
  `inWords`), where the other tracks write the digits. `OG` stands alone: an account made before 2026-11-01 UTC (a zero date is not). So does `Halloween
  2026`: a tile taken on 2026-10-31 UTC, read as a streak that covers that day (`Streak.Covers`), so the take itself
  grants it, live. It is a **keepsake** (`titles.Keepsake`): a title for a moment that has passed, which the career
  stops showing once the streak breaks, so the reconciliation never revokes it. So do **each season's ten titles**
  (`titles.SeasonTitles(season)`, for any season: `Season N Gold`, `Silver`, `Bronze`, `Battle Top 1` to `3` and
  `Veteran` for the fighters of its Final Battle, `Season N Top 1` to `3`, keepsakes given by hand to its best three
  players; see [Season titles](season-titles.md)). No list holds them all: the catalog reads a career's seasons from
  its fights (`Fights.Seasons`) and a held id's season from the id (`season_<n>_…`). `titles.NewCatalog()` is the
  standalone titles, then each season's, the first season first, then the tracks, in the order they are shown
  (`TitlesOf(seasons)` lists them for the seasons named). **A new rank is a
  type added to its track**, a new track a type listed in the catalog: no migration, no proto change. `Conquest`'s
  names are army words, and a rank past `Warmaster` keeps to them (`Grand Warmaster`, then `Supreme Warmaster`);
  `Chatter`'s are social words; each track's names fit what it counts, and are words a player who learned English from
  games knows. The client draws a medal per id and the initial for an id it does not know, so a new title shows before
  the client has its art.
- **Only the highest rank of each track is shown.** `Catalog.Shown(held)` is the standalone titles held, then each
  season's titles held, then the highest rank held of each track, each as a `Standing`: the title and its `Place` (track, rank number, how many
  ranks). A lower rank stays held, so a stricter rule or a reconciliation never has to give one back.
- **Titles are kept** in `progression.titles` (`account_id`, `title`, `earned_at`), one row per title held.
  `titles.Book` (the store and the catalog) is what the use cases call: `Unheld` is what the career earns and the
  account does not hold, and reads nothing when the career earns nothing (a guest); `Grant` keeps them; `Shown` is
  what the catalog shows of the titles held. Each track's progress is `Catalog.Progress` (every rank, its threshold and
  whether it is held), which `titles_query` calls through `inprocess_title_catalog`.
- **Wearing a title is a concept of its own** (`wearing/`): holding a title and wearing one change apart, so the
  choice has its own port, its own table, its own adapters and its own forget. `wearing` imports `titles`, never the
  other way. A player's choice is kept in `progression.worn_titles` (`account_id`, `title`, `worn_at`), one row per
  account, by `postgres_worn_title_store`. `wearing.WornOf(shown, chosen)` is what is shown as worn: the choice when
  it is shown, the rank shown on its track when the choice is a rank of one, otherwise the first ranked title shown,
  then the first shown, and none for an account that shows no title. So a player who wore `Settler` wears `Raider` the
  moment it earns it, and nothing is rewritten when a rank is added or a title revoked. `wearing.Wardrobe` (the store,
  the titles shown through its `Titles` port, which `titles.Book` fills, and the catalog) is what the use cases call:
  `Showcase` is the worn title; `Wear` refuses a title that is not shown and keeps the choice.
  **The title worn is a badge**: `GetBadges` answers it by account, and the page draws it beside every name; no name
  carries it. `wearing.ShowcaseOf(catalog, held, choice)` is the same rule over what a query read: the one worn.
- **A listener grants them, not the stats' write.** `record_stats_usecase` publishes `progression.v1.StatsChanged`
  (stream `events:progression.v1.StatsChanged`) once a change is counted. The `player-titles` subscriber
  (`stats_changed_subscriber`, `award_titles_usecase`) reads the stats, then the career (`Careers.Of`: player's
  `GetAccounts` for the one account, linked and creation date; and the finales fought, one query), and grants what
  `Unheld` answers at the clock's time. It only grants: a title a rule no longer gives stays until the next
  reconciliation. A failure to ask player or to read the fights grants nothing for that fact. The same award runs for
  each fighter of a season's finale (see [Season titles](season-titles.md)). So a linked account made before November
  becomes `OG` at its first take after linking, whenever that take is; an account that never takes a tile and never
  posts gets no title. `Store.Grant` keeps the first `earned_at` of a title granted twice. An account with no stats
  (forgotten since) earns nothing. It reads the stats again rather than trusting the event, so a dropped
  `StatsChanged` only delays a title to the account's next fact.
- **A title earned reaches the player at once.** See [below](#a-title-earned-reaches-the-player-at-once).
- **`GetProgress` answers the titles shown and the one worn**, each as `{id, name, rank, feat}`
  (`progressionmessage.Titles`, `progressionmessage.Title`), `rank` set for a rank of a track: its id and name, its
  number and how many ranks the track has.
- **A title id is text, not an enum type**: a title is an object a deploy adds or drops with no migration (see
  [Durability](durability.md)).

### The reconciliation

**An operator reconciles the titles**: `progression.v1.AdminService/ReconcileTitles`, on the admin listener (see
[Operator tools](admin.md)), after a deploy that adds a title or changes a rule. Nothing runs it at boot.
`reconcile_titles_usecase` pages through `progression.stats` (the stats store's `StatsAfter`, 500 accounts at a
time, in account order); for each page it reads the careers (`Careers.PageOf`: player's `GetAccounts`, one call, and
the fights, one query) and their titles (`Store.Holdings`, one query), and `Catalog.ReconciliationOf` says what to
grant (earned, not held) and what to revoke (held, not earned: a guest's titles, a title a stricter rule no longer
gives, an id the catalog no longer has; never a keepsake). Then one `Grant` and one `Revoke` per page. It records
nothing of its own: a second run changes nothing, and a failed or interrupted one is simply run again. The answer
counts the titles `granted` and `revoked`. It runs beside the listener: a title the listener grants mid-run is one the
rules give, so the run never revokes it. `audit_reconcile_titles` logs every call at Warn. It never touches what a
player wears: a choice it makes unshowable is simply not worn, and `WornOf` falls back. A reconciliation grants
through the store, not the award, so it is never announced.

### A title earned reaches the player at once

**`ListenForEvents` is the caller's titles and levels, as it gets them.** `notifying_award_titles` wraps the award and
hands what it granted to `inprocess_title_feed`, keyed by account; `raise_level_usecase` hands each raise to
`inprocess_level_feed` itself (see [Levels](levels.md#raised-live)). The stream sits behind `NewStreamSessionReader`
(`cpconnect.NewSessionReaderInterceptor`, `Identified`): the token is read once, from the headers that open the stream,
and the account stays on the context while it is open. **A stream with no account is refused `Unauthenticated`**
(`caller.ErrNoAccount`): all it says is the caller's own. The handler runs `listen_for_events_usecase`, a use case of
the module rather than of a concept, since it follows both feeds into one stream:

- **A `heartbeat` at once** when the stream follows both feeds, which the page reads as the stream being live, then
  every `httpServer.streamHeartbeat` (see [The live streams](live-streams.md)).
- **A `title_earned` for each title of a grant that `Catalog.Shown` keeps**: a take that earns `Raider` and `Warlord`
  together says `Warlord`.
- **A `level_reached` for each raise**: the `Level` raised to, on its bar. The page ignores it until the reveal.
- **At most once.** Each feed drops for a stream 8 grants or raises behind (`subscriberBuffer`), and an account with no
  stream open hears nothing: its titles and its level are still kept.

The web client opens it only for a signed-in account, and opens it again when its token changes (see the frontend's
[Titles](../../frontend/docs/titles.md)). `TestAStreamWithAnAccountSaysItIsLiveThenSendsTheTitlesItEarns`,
`TestALevelReachedGoesToTheCallersStreamAsItsBar` and `TestAStreamWithNoAccountIsRefused` pin the handler. The use case
was `titles`' `listen_for_titles_usecase` until the levels joined it. Until 2026-11-04 the titles came on player's roster stream, to a
stream opened with a token.

## The badges

**`GetBadges(account_ids)` is what the page draws beside a page of names: each account's badges**, its streak as of
today and the title it wears (`progression.v1.Badge`). The browser keeps them by account id and draws them beside every
name it shows, wherever the name came from (the chat, the roster, a board, a card): see the frontend's
[Badges](../../frontend/docs/badges.md). It needs no token (the session interceptor does not list it: names and badges
are public), is `NO_SIDE_EFFECTS`, and answers `no-store`: the page is the cache, and an answer kept on the way could
undo what the page learns of its own badges. `get_badges_handler`, `badges_query`.

- **At most 100 ids a call** (`get_badges_handler.MaxAsked`), a repeated one counted each time; more is
  `InvalidArgument` (`ErrTooMany`) and reads nothing. An id that is not an account is `InvalidArgument`; none is an
  empty answer.
- **Only the accounts with a badge to show, once each, in the order asked.** Left out: an account with no nameplate (a
  guest, whatever it holds, one never named, an unknown or deleted one), one asked deleted (a departure leaving), and
  one with neither a streak today nor a title worn. So a caller reads a missing account as "nothing to draw" and never
  tells the reasons apart, and nothing hidden from the other players leaks.
- **The same title worn as the commands**: the held titles and the choice go through the `Titles` port
  (`inprocess_title_catalog.Worn`, `wearing.ShowcaseOf`), the rule `Wardrobe.Showcase` applies. A parity test
  (`TestEachBadgeIsWhatTheRulesShowBesideTheName`) runs the same rows through both. The streak is
  `progressionread.StreakNow`, a rule only the queries apply (see [The stats](#the-stats)).
- **It moved from player as it was.** It spoke only of streaks and titles, by account id, so only the guest rule
  changed: a guest is an account with no nameplate, where it was one with no profile.

## The public card

**`GetProgress(account_id)` is how far a player went, on its public card**, beside player's `GetPlayer`, which says who
it is (see [Player](player.md)): its stats as of today, the titles shown and the one worn, the top 3 countries of
each front, and the level kept, unset for none (see [Levels](levels.md#the-public-reads)). The page asks both, side by side (see the frontend's [Who is
playing](../../frontend/docs/who-is-playing.md)). `get_progress_handler`, `progress_query`.

- **It needs no token** (the session interceptor does not list it), is `NO_SIDE_EFFECTS`, and answers
  `public, max-age=10`, as `GetPlayer`.
- **`NotFound`** (`progress_query.ErrNotShown`) for an account the other players do not see: one with no nameplate (a
  guest, one never named, an unknown or deleted one) or one leaving. An id that is not an account, an empty one
  included, is `InvalidArgument`.
- **It never answers the account id**: the caller holds it.

## Takes by country

**The countries a player plays for and against are a read projection progression keeps from planet's facts**
(`takes_by_country/`, built 2026-11-30). It is no domain concept: no rule reads it, only the reads below. So it has no
domain package, no store port and no in-memory copy: the subscribers call `PostgresProjection`, which applies each fact
in SQL, and the queries read its table. Until then the caller's `GetFronts` asked planet `GetTakesByCountry`, which read
every event of the account at each call with no cache (chosen on 2026-10-08 over a table, since the ledger held the
facts); it timed out in the outage of 2026-11-29, and the seasons that end may leave the ledger. The call is
`GetTakesByCountry` since (the old name said where a fight happens, not what the rows hold).

- **`progression.takes_by_country`: per account and country, `taken_for`** (the tiles it took playing for that flag)
  **and `taken_against`** (the tiles it took from that flag). A tile nobody held, or one its flag held already, is taken
  from nobody.
- **Fed by `planet.v1.TilesTaken`** (`progression-takes-by-country`, `tiles_taken_by_country_subscriber`, a batch at
  once, each account's takes in one write): a click's take, and each tile a spread, an enclose, a virus or a mine took,
  as the stats count them.
- **A revert takes its takes off**: planet tells each event a revert forgot as `planet.v1.TakesForgotten` (see [A
  revert erases the takes it forgot](revert-erasure.md#told-to-the-other-modules)), and
  `progression-takes-by-country-reverts` (`takes_forgotten_subscriber`) takes its tiles off. A revert by account
  forgets every take of the account, so its countries go to nothing.
- **A deleted account**: `progression-takes-by-country-forgotten` deletes its rows (see [An account
  forgotten](#an-account-forgotten)).
- **Every change is a sum applied once by the identity of its fact, so the facts may come twice, late or in any
  order** ([the listeners' first rule](composite-layer.md#every-listener-takes-a-fact-twice-late-or-out-of-order)).
  No mark past the last fact counted, unlike the stats': a fact below one would be lost. Each write runs under an
  advisory lock per account.
  - **A take counts once by its ledger position and its first tile's index**: the insert into
    `takes_by_country_takes` that does nothing on a conflict answers the new ones, and only those are added.
  - **A forgotten event comes off once by its position** (kept in `takes_by_country_forgotten` for good). One told
    before its takes comes off at once, below zero, and the takes bring the count back when they come: the reads show
    only what is above zero.
  - **A take's id is kept for two days of the account's play** (48 hours, twice the longest the bus is to try a fact,
    see [How long a fact is tried](composite-layer.md#how-long-a-fact-is-tried)): a take more than 48 hours before the
    account's newest is not counted, and the ids before that leave `takes_by_country_takes`. A take from before it was
    counted already, or buried by the bus. So the table holds two days of takes per account, not its history.
- **The reads are one indexed read of `takes_by_country`** (`takes_by_country_query`): `GetTakesByCountry` (the
  caller's, `Identified`), the public card's top 3 (`GetProgress`) and the operator's every country
  (`AdminService/GetProgress`), most tiles first, then by country. No cache.
- **They are the total since the ledger has accounts, never a season's.** Decided on 2026-10-08, in season 0, when the
  two are the same. The card says which flags a player's tiles went to, so the flag beside its name on the Players
  board makes sense. No season's split is kept.
  Neither list adds up to `tiles_taken`, which counts from 2026-09-17 and never takes a reverted take back.
- **What it cannot see**: a `TilesTaken` the bus buried never counts, and its event's `TakesForgotten` takes it off
  anyway; a take more than 48 hours late is not counted.

### The backfill of the takes by country

**The takes before the first one `progression-takes-by-country` counted come from planet's ledger, once:
`progression.v1.AdminService/BackfillTakesByCountry(dry_run)`** (`backfill_takes_by_country_usecase`,
`audit_backfill_takes_by_country` logs each call at Warn; the connector's tool is
`progression_backfill_takes_by_country`).

- **It pages `progression.stats`** (500 accounts, account order), reads each account's bound in
  `takes_by_country_bounds` (`UnfilledBounds`), and asks planet the takes of each account not filled yet
  (`planet.v1.InternalService/GetAccountTakes`, `rpc_planet_account_takes`): below the first position counted live
  (`heard_from`), or up to the ledger's end for an account with none. Planet answers every take below the bound, a
  forgotten one too, by flag and by the flag it was taken from; each forgotten event below the bound, as
  `TakesForgotten` tells it; and the ledger's end.
- **Under the account's lock** (`Fill`): every take is added, then each forgotten event comes off once (one a revert
  told before is off already), and the account keeps the bound (`ledger_below`): a take below it that comes later is
  the ledger's. So the reverts before `TakesForgotten`, which no fact told, come off too.
- **An account that took a tile below its bound while planet read is skipped** (`takes_by_country.ErrHeardBelow`): the
  take came between the read and the lock, so the ledger counted it too. The next run fills it below its new first
  take.
- **A second run changes nothing**: a filled account is left as it is. The answer is `{accounts, filled, skipped}`.
  `dry_run` counts the accounts it would fill, asks planet nothing and writes nothing.
- **Run it once after the deploy, off-peak** (not 18:00 to 22:00 UTC), then again while it answers `skipped`: each
  page is one scan of its accounts' ledger rows, found through `ledger_events_account_kind` and each row read from the
  table for its position.
- **An account whose takes are all from 2026-09-16** has no stats row and is not read.

## An account forgotten

**`player.v1.PlayerForgotten` deletes everything progression keeps of the account**, one group per concept, each with
its own forget use case: `progression-stats-forgotten` (`forget_stats_usecase`), `progression-titles-forgotten`
(`forget_titles_usecase`), `progression-wearing-forgotten` (`forget_worn_title_usecase`),
`progression-finales-forgotten` (`forget_fights_usecase`), `progression-nameplates-forgotten`
(`forget_nameplate_usecase`), `progression-departures-forgotten` (`forget_departure_usecase`),
`progression-levels-forgotten` (`forget_level_usecase`) and `progression-takes-by-country-forgotten`
(`forget_takes_by_country_usecase`). Each deletes what is
left, which is nothing the second time. Player tells it for every account auth deleted, even one player kept nothing
about, since progression may keep its stats (a guest's takes). A fact that arrives after, from a token minted before
the delete, makes a new stats row; the token lives an hour at most. A grant that lands after the forget, from a take
or a reconciliation page read before it, leaves rows for an account that is gone, as a late take does for the stats.
Until 2026-11-04 they heard `auth.v1.AccountDeleted` (`player-titles-accounts`, `player-wearing-accounts`,
`player-finales-accounts`, and `player-accounts` for the stats).

## The groups

Every group progression subscribes with (see [Telling other modules what
happened](composite-layer.md#telling-other-modules-what-happened)):

| group | hears | does |
|---|---|---|
| `player-stats` | `planet.v1.TilesTaken` | counts the takes, a batch at once |
| `progression-takes-by-country` | `planet.v1.TilesTaken` | counts each account's takes by country, a batch at once ([Takes by country](#takes-by-country)) |
| `progression-takes-by-country-reverts` | `planet.v1.TakesForgotten` | takes a reverted event's takes off, a batch at once |
| `player-stats-messages` | `chat.v1.MessageSent` | counts the message |
| `player-stats-bombs`, `player-stats-fortifies`, `player-stats-bonuses`, `player-stats-quizzes` | `planet.v1.BombLanded`, `Fortified`, `boxes.v1.BoxClaimed` (`bonuses.v1.BonusClaimed` until 2026-11-15, read first), `quizzes.v1.QuizAnswered` (`bonuses.v1`'s until 2026-11-13, read first) | counts the bomb, the tiles fortified, the box, the right answer |
| `player-stats-missions` | `missions.v1.MissionsPaid` | keeps the missions paid in all |
| `progression-stats-missions-done` | `missions.v1.MissionsDone` | keeps each kind's missions done and their goals |
| `player-titles` | `progression.v1.StatsChanged` | grants the titles the stats now earn |
| `progression-levels` | `progression.v1.StatsChanged` | raises the level the stats now reach ([Levels](levels.md#raised-live)) |
| `player-finale-fights` | `gamemaster.v1.SeasonEnded` | records the finale's fights, then awards each fighter ([Season titles](season-titles.md)) |
| `progression-nameplates` | `player.v1.PlayerCreated` | keeps a nameplate |
| `progression-departures-leaving`, `progression-departures-returns` | `player.v1.PlayerLeaving`, `PlayerReturned` | keeps the latest decision |
| `progression-*-forgotten` (eight) | `player.v1.PlayerForgotten` | forgets what it keeps |

**Each event's write has a 5s timeout** (`subscribers.Timeout`; a season's end, a minute), so a stuck database cannot
hold a subscriber. **Errors are real errors**: absence is `ErrNoStats`, which the use cases answer as nothing to
count or grant; on a request a database error is the error net's `internal`; on an event it is counted in
`events_failed_total`, logged by `log_subscriber`, and the event tried again, then buried in `events:dead`.
**`StatsChanged` is published, not put in an outbox**: a lost one only delays a title or a level to the account's next
fact, and a reconciliation grants anything missed.

## The tables and their move

**`stats`, `titles`, `worn_titles` and `finale_fights` moved from schema `player` to `progression`** in
progression's first migration, `20261104190000_from_player`: `ALTER TABLE player.<table> SET SCHEMA progression` for
each that exists, so rows, indexes and constraints move and nothing is copied. Then `CREATE TABLE IF NOT EXISTS` makes
them in a database with no player schema (progression's own tests).

- **Why a move, not a copy then a drop**: one statement per table, in the migration's transaction, instant, keeping
  indexes and constraint names, and no second release to drop the old tables. No downtime beyond the usual restart.
- **On a fresh full database** player's old migrations still make the four tables, and progression, built after
  player in `cmd/api`, moves them.
- **The same migration makes `nameplates(account_id)` and `departures(account_id, leaving, decided_at)`** and fills
  them once from `player.profiles` and `player.departures`. **This is the only time progression reads player's
  tables**; player's events keep both from then. A group reads its stream from the start, so a `PlayerCreated` still
  in the stream is heard again, which the insert ignores.
- **Its down migration drops the nameplates and the departures**, and leaves the four tables in `progression`.
- **No foreign key to another schema**: the schemas are each module's own, and an event is how a fact crosses.
- **The pool closes after the subscribers stop** (`cppg.CloseAfter`), so what they read before the shutdown is still
  written.
- **`stats.StoreContractSuite`** (and each concept's suite) is the port's behaviour, run on the in-memory store and on
  postgres. The use cases are tested over the in-memory one.

## The deploy that split it

**By hand, once the release is out** (see [Telling other modules what
happened](composite-layer.md#telling-other-modules-what-happened)):

```bash
XGROUP DESTROY events:auth.v1.AccountDeleted player-titles-accounts
XGROUP DESTROY events:auth.v1.AccountDeleted player-wearing-accounts
XGROUP DESTROY events:auth.v1.AccountDeleted player-finales-accounts
DEL events:player.v1.StatsChanged
```

Then run `progression.v1.AdminService/ReconcileTitles` once. **The old `StatsChanged` stream is not drained**: a
`StatsChanged` was never in an outbox (a lost one only delays a title to the account's next fact), the old server's
shutdown reads what its group has left, and the reconciliation grants anything missed. The groups that kept their names
read on from where player stopped, on the same streams.
