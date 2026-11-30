# Missions (`internal/missions/`)

**Every player has four or five missions a day of its own, and each pays XP once done. Every flag has one more,
which all its players do together, and which gives the flag season points** (see [The flag's mission](#the-flags-mission)).
It reads planet's facts (`TilesTaken`, `BombLanded`, `ShieldPlaced`, `Fortified`, `ShieldsStruck`, `GetTerritories`,
`GetCountrySizes`, `GetAllegianceOf`), the boxes' (`BoxClaimed`, planet's `BonusClaimed` until 2026-11-11 and the bonuses module's until 2026-11-15), the quizzes' (`QuizAnswered`, the offers' until 2026-11-13), the
gamemaster's days (`DayStarted`), player's
word on an account (`PlayerSignedIn`, `PlayerForgotten`, `GetAccounts`), and scoring's season table
(`scoring.v1.InternalService/GetTable`), and commands scoring to grant points (`scoring.v1.GrantPoints`), over Redis, as
scoring asks planet what each country holds: neither ever imports, calls or hears missions. It tells what it did (`MissionsDone`, `MissionsPaid`, `FlagMissionDone`) to whoever listens:
progression, which turns the missions done into XP, and the chat. Missions grants no charge (see
[Missions pay XP](#missions-pay-xp)).
Its public route, `/missions.v1.MissionService/*`, is listed in `deploy/vps/caddy/Caddyfile`, as every service's is.

```
internal/missions/internal/
  days/                             DayID, BookID, Day (a day the gamemaster told: its round's id, its season's book, its
                                    start and its end), ErrNoDay;
                                    GroupsOf (a batch's facts by day and by account or flag, each day read once);
                                    the Store port and its contract suite, TestingDayAt (season 0's days, for tests)
    postgres_day_store/             the Store over missions.mission_days
    inmemory_day_store/             the same port in a map, behind the testing tag
    usecases/keep_day_usecase/
  missions/                         AccountID, Fact (one type per kind) and Counted, MissionID,
                                    Order (one type per kind), Mission, Brief, Draw, World and Ground, Sheet (an account's day), Briefing;
                                    Kind and Done (what an account has done in all, by kind);
                                    the Store port and its contract suite
    postgres_mission_store/         the Store over missions.mission_briefs, mission_sheets, mission_progress and mission_payments;
                                    records.go is the jsonb format of a mission, one payload per kind
    inmemory_mission_store/         the same port in maps, behind the testing tag
    rpc_planet_world/               what each flag holds and each ground's size, from planet.v1.InternalService
    rpc_planet_allegiance/          the flag an account pledged, from planet.v1.InternalService/GetAllegianceOf
    rpc_player_accounts/            whether an account is signed in, from player.v1.InternalService/GetAccounts (2s timeout)
    payroll/                        pays each mission done once: the payments and MissionsPaid, in one transaction
    donemessage/                    what an account has done in all as the missions.v1.MissionsDone event
    redis_outbox_sender/            what the outbox relay sends with: the points as commands, MissionsPaid,
                                    MissionsDone and FlagMissionDone as events
    inprocess_day_feed/             wakes the account's open streams when its day changed, in this process
    usecases/record_fact_usecase/  get_missions_usecase/  pay_signed_in_usecase/  forget_account_usecase/
              listen_for_events_usecase/  retell_missions_done_usecase/ (audit_retell_missions_done/)
  flagmissions/                     Take and Strike, Order (TakeIn, BreakShields), MissionID, Day (a flag's day), Done, Draw,
                                    Standing (the season's table) and its Standings port, ErrUnsettled, Briefing; the
                                    Store port and its contract suite
    postgres_flag_day_store/        the Store over missions.flag_days and flag_missions
    inmemory_flag_day_store/        the same port in a map, behind the testing tag
    rpc_scoring_standings/          the table of the day's season, from scoring.v1.InternalService/GetTable, kept a second
    scoringgrant/                   a flag mission done as the scoring.v1.GrantPoints command
    flagmessage/                    a flag mission as missions.v1.FlagMission (GetMissions answers it too), and a
                                    flag mission done as the missions.v1.FlagMissionDone event
    usecases/record_flag_take_usecase/  record_strike_usecase/
  rules/                            Rules, the numbers missions draws with, one document the operator edits; the Store
                                    port; ErrInvalidRules
    postgres_rules_store/           the Store over missions.rules, and the flagmissions.Sizings each draw reads
    usecases/save_rules_usecase/    audit_save_rules/
  missionsv1controller/             MissionService and AdminService (bags), the session interceptors, the caller,
                                    missionmessage
    get_missions_handler/  listen_for_events_handler/
    list_flag_days_handler/flag_days_query/  get_mission_totals_handler/totals_query/
    get_rules_handler/rules_query/  save_rules_handler/  retell_missions_done_handler/
  subscribers/                      tiles_taken_subscriber/  bonus_claimed_subscriber/  quiz_answered_subscriber/
                                    bomb_landed_subscriber/  shield_placed_subscriber/  fortified_subscriber/
                                    day_started_subscriber/  flag_tiles_taken_subscriber/  shields_struck_subscriber/
                                    player_signed_in_subscriber/  player_forgotten_subscriber/  missions_paid_subscriber/
                                    log_subscriber/
  migrations/
```

- **A day is the gamemaster's**, never a clock of missions' own (the owner, 2026-10-29: two cutoffs that happen to
  match are brittle). The gamemaster tells each day as it starts, `gamemaster.v1.DayStarted` (`missions-days`,
  `day_started_subscriber`, `keep_day_usecase`), and missions keeps it in `mission_days` (`day_id`, the round's id such as
  `season-0/day-22`, `book_id`, the book of its season in scoring such as `season-0`, `season` and `number`, its place
  among the season's days, `starts_at`, `ends_at`): a day told
  again, when a moved season end cut it, keeps its new end. **A
  fact counts in the day told that runs at its time** (`days.Store.DayAt`), and every row names its day by that id.
  **No day, no missions**: between two seasons, from a season's last cutoff to its end (the Final Battle), and while
  any battle runs (a battle takes its time from a day, see [A battle and the days](gamemaster.md#a-battle-and-the-days)),
  a fact counts nothing, `GetMissions` answers no mission and no end, and a sign-in pays nothing (the owner, 2026-10-29).
  **After an arena battle, the day is told only once the map from before it is back** (see [Arena battles](arenas.md)),
  so the draw reads the world's map played again.
  **A fact can come before its day**: the day and the facts come on separate streams, so a take of the first second or
  so of a day may find no day yet and count nothing (the owner chose it over asking the gamemaster each fact,
  2026-10-29). Migration `20261029110000_gamemaster_days` named every row kept before by its date as season 0's day,
  and `20261116211335_day_books` gave every day kept before the book of its season, `season-N` from its id
  `season-N/day-K`, as the gamemaster names them.
  **The rules are objects**: a `Mission` is an id and an `Order`, and nothing else.
  **An order is one kind of mission**, a type of its own with its own fields: `TakeFor{Flag, Goal}` (tiles for the
  flag), `TakeFrom{Flag, Goal}` (tiles another flag held), `TakeIn{Ground, Goal}` (tiles on a country's land),
  `TakeFromIn{Flag, Ground, Goal}` (tiles another flag held on a country's land), `CatchBoxes{Goal}`,
  `AnswerQuizzes{Goal}` (right answers), `BombIn{Ground, Goal}` (bombs that went off on a country's land; a bomb in the
  sea counts nothing), `ShieldTiles{Shields, Goal}` (tiles brought to `Shields` by the player's own placement: the
  placement that makes it `Shields` counts, so a tile struck back and filled again counts again; a fortify's shields do
  not count) and `FortifyTiles{Goal}` (each province the player made whole counts its tiles). It decides how a fact
  moves its progress (`advanced`, which reads only the facts of its kind) and when it is done (`done`). The progress of
  a mission is one counter from 0 that only its order reads. A new kind is a new type and its cases in the store and
  the encoder.
  - **`Draw(day, account, flag, world)` is the brief**, seeded by the day and the account, so each player's day has its
    own count and goals; the flag only says what is a rival and whose ground is whose.
    **Every goal is drawn from its span**, in steps of 10 tiles (`span`, `draw.goal`): 1. take 120 to 240 tiles (two
    to four banks) for the flag; 2. take 80 to 160 tiles from a rival, a flag holding 1,000 tiles (`rivalAtLeast`),
    drawn by the ground it holds (`draw.ranked`): a flag holding a third of the map is the target of a third of the
    players' days, so the leaders share the heat and a small rival gets its turn (with no rival, twice that for the flag);
    3. take 300 to 600 tiles on a ground of 3,000 tiles or more (`groundAtLeast`) that is not the flag's and of which
    1,000 tiles or more are not the flag's (`openAtLeast`), seventeen countries on today's map (with none, the same
    for the flag). The three floors are `earth-1`'s tiles: on another board, as much ground (`World.atLeast`, the board
    planet's territories name; see [Sized from the board](board-scale.md)), and the goals stay. **Then one or two feats** (`draw.feats`), since a day has 4 or 5 missions (`fewestMissions`,
    `mostMissions`), each kind once at most, drawn evenly: catch 3 to 6 boxes, answer 2 to 4 quizzes right, bring 1 to
    3 tiles to 10 shields (`wallShields`, planet's `charges.shield.perTile`), fortify 20 to 60 tiles, drop 1 or 2
    bombs on a big ground (drawn as the third mission's is, so it may be the same), and take 40 to 80 tiles from a
    rival on a ground where it holds 300 tiles or more (`raidAtLeast`, the ground drawn evenly among every rival's).
    A world with no ground or no such rival leaves the bomb or the raid out. **The draw knows no level**: a player below
    the bomb's or the shields' rung ([Levels](levels.md#the-unlocks)) can be briefed a bomb or a shield mission it
    draws no charge for while the bonuses' gates are on; a charge held still counts. The goals are sized for a player who
    clicks and plays the boxes: a box and a quiz come every 4 to 8 minutes, a bomb is 1 in 14 of them, a shield box
    holds 5 to 20. Until 2026-10-28 the extras were more rivals and grounds, and a day had 3 to 5 missions, all of
    tiles. The goals were a fixed 60, 40 and 200 until 2026-10-26, when a
    top player finished all three in ten minutes. Until 2026-10-27 every flag aimed at the one leader, so everyone
    attacked the same flag, and a flag could be sent to a ground it already held whole. The world is planet's
    (`GetTerritories`: what each flag holds, how many tiles of it on each country's land, and the shields on its
    tiles; `GetCountrySizes`, `clicks.Borders.CountrySizes`).
  - **A mission pays XP: its goal times its kind's rate.** The rates are progression's (see
    [What a mission pays](levels.md#what-a-mission-pays)); the draw draws no reward. See
    [Missions pay XP](#missions-pay-xp).
  - **`Briefing.Of(day, account)` draws once and keeps it**, at the account's first read or take of the day, for the
    flag it pledged then (`rpc_planet_allegiance`, planet's `GetAllegianceOf`); an account that never pledged one has
    no missions. The store's first `KeepBrief` wins, so two takes racing to draw an account's day read one brief, and a
    map or a flag that changes later never changes it. Until 2026-10-28 a day was drawn per flag, the same for each of
    its players, and locked to the flag of the account's first take: it added nothing.
  - **A mission is named by its `MissionID`**, a UUID the draw derives from the day, the account and its place in the
    brief (`drawnID`), so the same draw names it the same. Progress and payments point at it,
    and nothing caps how many missions a brief holds.
  - **A brief is one `jsonb` array per day and account** (`mission_briefs.missions`), the missions in the order drawn.
    Each is `{id, kind, payload}`; the payload is the kind's own fields (`{"flag", "goal"}` for `take_for`,
    `{"goal"}` for `catch_boxes`). A brief drawn while missions paid charges also keeps `reward`, the charge it paid,
    which nothing reads.
    A kind with other fields, or none, needs code and no migration. A kind the store does not know is an error.
  - **`GetMissions` answers each mission in its kind's own message** (`missionmessage`, `Sheet.Statuses`): what every
    mission has is its id, its reward, `done` and `paid`; what it asks is a `oneof`, a message per kind with its own
    fields, its goal and how far it went. A client skips a kind it does not know, so a new kind
    reaches an old client as nothing. The reward is a `oneof` too: `xp`, with no amount (the page computes it, see
    [Missions pay XP](#missions-pay-xp)); `charges`, field 1, is `reserved`.
  - **A fact counts on every mission it fits, whatever flag it is for** (`Sheet.WithFact`): after a change of flag the
    day's rivals and grounds still count, and its tiles for the old flag stop. A change of flag gets no second set,
    since an account has one day. The client never names the flag. **Progress is counted from planet's events and the
    offers'**, one subscriber each (`missions-progress` for `TilesTaken`, `missions-boxes`, `missions-answers`,
    `missions-bombs`, `missions-shields`, `missions-fortifies`; the boxes and the answers read what planet's streams of
    them still held first, `cpredis.SubscribeMoved`), all through `record_fact_usecase`, up to each goal, in one transaction
    per day and account under `pg_advisory_xact_lock`, with nothing written once nothing changed. A wrong answer, and a
    bomb, a shield or a fortify with no account, is dropped by its subscriber. **The takes come in batches**
    (`cpredis.SubscribeBatch`: up to 100 ledger events, each with every tile it took): `tiles_taken_subscriber` hands
    each account's takes of a batch to one call, under its own timeout; the use case groups them by the day each ran in
    (`days.GroupsOf`, each day read once), reads the brief once per day and account, and folds `WithFact` over them in
    one transaction. Each other fact is a batch of one. Until 2026-11-07 each take was a `TileTaken` of its own, in a
    transaction of its own: an Africa was 51,253 of them (see
    [Giant pockets, measured](enclose.md#giant-pockets-measured-2026-11-07)). **Not from the ledger**: `ledger_events`
    has no time index, and an account's takes since the day started would read every take it ever made. **A fact told
    twice counts once**: Redis delivers at least once, and the sheet keeps a mark per kind (`missions.Counted`, the
    `mission_sheets.counted_*` columns): the ledger position after the last bomb, shield and fortify it counted, the
    time of the last box and right answer, so one at or below its mark counts nothing. A take's mark is the position
    and index past the last take counted (`missions.LedgerMark`: `counted_takes_below`, `counted_takes_below_index`):
    the takes of a spread or an enclose share one position, and each has its own index, which goes on across the parts
    of an enclose of more than 4,096 tiles. A batch that fails is handled again one event at a time, and the mark skips
    what it counted. Each kind has its own mark because each comes on its own stream, in no order with the others. Two
    boxes or answers of one account in the same microsecond count once.
  - **A mission done is paid at once, with no claim** (`payroll.Pay`, `Sheet.WithPayments`). The fact that finishes it
    writes the payment (`mission_payments`) in the transaction that counts it, and grants nothing: the XP is
    progression's, from `MissionsDone`. A batch of takes pays once: its transaction compares what is due before its
    takes and after them.
  - **The payment is told**: the payroll records `missions.v1.MissionsPaid`, how many missions the account was paid in
    all (`Store.PaidInAll`, a count of `mission_payments` under the sheet's lock), these included, with the payments:
    both are kept, or neither and the fact is told again. `progression` keeps it for the Missions title track. A running
    total, not one event per mission: told twice or late it changes nothing, and the first one brings every payment
    before it. One outbox holds the flag missions' commands and the events, and `redis_outbox_sender` sends each on its
    own kind of stream.
  - **What was done is told apart from what was paid** (`missions.v1.MissionsDone`): the fact that finishes one or more
    missions records, in its transaction and before the payroll, how many missions the account has done in all and, by
    `MissionKind`, how many and their goals summed (`Store.DoneBy`, `missions.Done`, `donemessage`). A mission is done
    once its progress reaches its goal, every kind's rule, read from the account's briefs and `mission_progress` as
    `totals_query` reads them. **A guest's missions are told too**, at once: paying waits for a sign-in, telling does
    not, and whether a guest's mission is worth anything is the listener's call (the owner, 2026-11-16, when the player
    level's first slice was reviewed). Missions knows no XP: what a mission done is worth, and to whom, is the
    rewarder's word, as bonuses decides what a box or a right answer pays.
    `MissionsPaid` stays the payment's own fact, which the Missions title track counts. Totals again, so twice, late or lost
    changes nothing, and missions done before the event existed reach the listeners by `RetellMissionsDone` (see
    [The missions done, told again](#the-missions-done-told-again)). Progression hears it
    (`progression-stats-missions-done`) for the level's XP; its Missions title track still counts `MissionsPaid`.
  - **The player hears its progress and its payments on a stream, with no read** (`MissionService.ListenForEvents`,
    `stream MissionEvent`). The stream sends the caller's day as `GetMissions` answers it (`day`, `missionmessage.Day`)
    as it opens, then again after each fact or batch of takes of the caller is counted, and a `heartbeat` every
    `httpServer.streamHeartbeat`. **A fact wakes the stream once its transaction is committed**, a batch once each
    account it names, after all its transactions: `record_fact_usecase` for the player's missions,
    `record_flag_take_usecase` and `record_strike_usecase` for the flag's, with the account the take or the strike
    names (`subscribers.AccountOrNone`: a flag's fact with no account wakes nobody). **A stream
    sends at most one day a second** (`listen_for_events_usecase.DefaultGap`): every take moves a mission, and a run of
    clicks would read the day once per take; what changes during the wait is in the day read after it. That is what
    the game's progress line reads (see the frontend's [Missions](../../frontend/docs/missions.md)). A payment wakes it
    too: missions hears its own `MissionsPaid` (`missions-streams`, `missions_paid_subscriber`), so the day is read once
    the payment is committed: the card comes about 2 to 4 s after the act that finished the mission, whatever its kind.
    `inprocess_day_feed` wakes each open stream of the account; changes told while a stream reads its day are one more
    read, not one each. Delivery is at most once, and a stream that opens again starts from the whole day. Until
    2026-11-05 only a payment woke the stream, and progress came with the read 2 s after a run of clicks.
    Until 2026-11-03 the client read `GetMissions` after each run of clicks and 3 s later, and nothing after a box, a
    quiz, a shield or a bomb: a mission those finished showed paid only after the next run of clicks, up to a minute
    later (the owner: "it's perceived as a bug"). The stream needs an account: `NewStreamSessionReader` reads the token,
    since the unary session interceptor does not wrap streams, and a stream with none is refused `Unauthenticated`.
  - **A guest's progress counts and is kept, and its payment waits for sign-in** (its XP does not, see
    [Missions pay XP](#missions-pay-xp)). `payroll` asks player whether the account
    is signed in (`rpc_player_accounts`, `player.v1.InternalService/GetAccounts`, which says what auth says: an
    account player does not answer is not signed in) only when a take finishes a mission. `player.v1.PlayerSignedIn`
    (`missions-signed-in`, `pay_signed_in_usecase`), which player tells at every sign-in and link, pays the day's
    missions done, so a guest who signs in that day gets them; a day that ended unpaid stays unpaid. A sign-in to an
    account linked long ago, or a switch of the browser to another account, pays what is due on the account signed in
    to, which is nothing unless a payment failed. Missions asks the day when it hears the sign-in, as it did when it
    heard auth's.
  - **Missions speaks player's language, not auth's.** Until 2026-11-04 it asked auth (`auth.v1.InternalService/GetAccount`,
    `rpc_auth_accounts`) and heard `auth.v1.SignedIn` (`missions-sign-ins`) and `auth.v1.AccountDeleted`
    (`missions-accounts`). `player.v1.PlayerCreated` was not enough to pay on: player tells it once per profile, and
    not when no name could be drawn, while a sign-in paid every time. Why the new groups miss no sign-in and no
    deletion is in [Player](player.md#the-deploy-that-moved-the-others-to-players-events).
  - **`GetMissions` and `ListenForEvents` are `Identified`**, and say which missions are paid. `player.v1.PlayerForgotten`,
    which player tells for every account auth deletes, deletes the account's briefs, sheets, progress and payments
    (`missions-forgotten`).

## Missions pay XP

**A player's mission pays XP only: its goal times its kind's rate.** Progression owns the rates and counts the XP
from `MissionsDone` (see [What a mission pays](levels.md#what-a-mission-pays)); missions knows no XP and grants no
charge. It ships in the reveal set, with the level on the page (see [The reveal](levels.md#the-reveal)): before it,
nothing showed the XP, and missions paid charges too. A flag's mission still gives season points.

- **On the wire**, a mission's reward is `MissionReward.xp {}`, with no amount. The page reads the rates once from
  progression's `GetLevel.mission_rates` (`xp` for every `per` of the goal) and shows goal × xp ÷ per, floored, the
  server's integer math.
- **A brief drawn before the deploy pays XP like any other.** A mission is an id and an order, so the store reads an
  old brief's orders and leaves its `reward` key: what it does not do, it pays in XP, never the charge it was drawn
  with. A mission done before the deploy was paid its charge, and counted XP too, as every mission done has since
  `MissionsDone`.
- **A guest's sign-in still pays the day's missions done** (`pay_signed_in_usecase`): the payments and `MissionsPaid`,
  which the Missions title track counts, and no charge. The XP does not wait for it: progression counts a guest's
  missions done once the account links, any day.
- **The charge code is gone**: the purses, the draw of rewards, `Reward`, `planetgrant` and the charge on the wire.
  The reveal deploy's relay sent each `planet.v1.GrantCharges` the binary before left in the outbox, and the next
  deploy dropped the type from the outbox (`20261117104231_no_grant_charges`, which deletes a row still there): the
  outbox cannot keep one now. Planet still handles the command (`apply_grant_handler`), though nothing sends it now.
- **A rollback is a revert of the reveal set.** The briefs drawn while it ran have no `reward`: the code before reads
  them as a charge of no kind, planet refuses its grant (`ErrUnknownKind`) and the old page skips the mission, for the
  rest of that day. The next day's briefs pay charges again.

## The flag's mission

**One mission a day for the whole flag, the same for each of its players: done once, it gives the flag 3 to 10 season
points, the more the less the flag has won in the season so far.** Every player of the flag counts on it. A new concept with its own lifecycle (a
day and a flag), so it has its own package and store (`flagmissions`).

- **`Draw(day, flag, world, yesterday)` is the mission**, seeded by the day and the flag: **its kind**, evenly between
  the ones the map allows: `TakeIn{Ground, Goal}`, tiles taken for the flag on a big ground (`World.GroundsOf`, the
  grounds of the player missions), or `BreakShields{Flag, Goal}`, shields of a rival broken (`World.RivalsOf`, drawn by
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
  once**: each kind keeps a ledger mark (`missions.LedgerMark`: `counted_takes_below` and `counted_takes_below_index`,
  `counted_strikes_below` and `counted_strikes_below_index`), since a spread's takes and a bomb's strikes share one
  position, and the parts of a big one too. Until 2026-10-29 a strike was a `ClickTried` whose outcome was `STRUCK`:
  only the tile clicked counted, never a spread's, an enclose's or a bomb's (the owner found it the day it shipped).
- **The fact that finishes it gives the points, once** (`Day.WithTake`, `WithStrike`, `Done`): in the transaction
  that counts it, the use case records `scoring.v1.GrantPoints` in missions' outbox (`scoringgrant.Of`): the mission's id
  as `grant_id`, the flag, the points, and the fact's time (`Done.At`, not the batch's last) as `granted_at`, so
  scoring counts them in the books open then. `missions-outbox` sends it with the events.
- **And tells it, once** (`flagmessage.Done`): in the same transaction, `missions.v1.FlagMissionDone`, the flag, the
  mission as `GetMissions` shows it, done (`flagmessage.Mission`, the one encoder of a flag mission), and the fact's time
  as `done_at`. The chat hears it and announces it in the world and in the flag's room (see the chat's
  [Announcements](chat.md#announcements)); missions never learns who listens. Through the outbox because it is told
  once: a lost publish would never be told again. Migration `20261105200000_flag_mission_done` adds it to
  `outbox_event`.
- **`GetMissions` answers `flag_mission`**, the mission of the flag the caller plays now: its id, its points, `done`,
  and its kind (`take_in` with the tiles taken, `break_shields` with the shields broken). None with no flag, or no
  mission that day.
- **Kept in `flag_days`** (`day`, the day's id, `flag`, `takes`, `takes_from_flags`, `counted_takes_below`, `counted_takes_below_index`, `strikes`,
  `counted_strikes_below`, `counted_strikes_below_index`) and **`flag_missions`** (`mission_id`, `kind` of the enum `flag_mission_kind`, the kind's
  own fields in `payload`, `points`, `progress`, `done`): a day with no mission has no row there. They name no account, so `PlayerForgotten` leaves them.

## The rules

**The numbers missions draws with are one document in postgres, edited from the backoffice** (Ops → Mission rules) or
by the connector (`missions_save_rules`), not constants in the code (the owner, 2026-11-06: "we should be able to handle
this directly from the backoffice"). Only the flag mission's for now: `missions.v1.Rules.flag_missions`, the goal's
percent of the day before (1 to 100), the least goal (10 or more), the most goal (the least or more, since 2026-11-30),
and the points for the season's leader (1 or more) and for a flag with no season points (that to 100); until 2026-11-16
the same two numbers were for the biggest flag on the map and a flag holding no tile. A player mission's spans are still code; they would join the same document,
and what it pays is progression's.

- **One document, no sets and no schedule**: unlike planet's and the antibot's rules, nothing switches it, since a
  battle runs between two days and no mission runs then. `missions.rules` holds one row (`singleton`), the document as
  protojson, seeded by migration `20261106180000_rules` with the numbers the code held (30, 250, 3, 10). Migration
  `20261130125756_goals_from_flags` adds `mostGoal` 5,000 to the document kept, whatever its other numbers: a document
  with no most goal cannot play, so the migration must write one, and 5,000 is the most chosen with it.
  `flagmissions.TestingSizing()` is the same, and `TestTheMigrationSeedsTheNumbersTheCodeHeld` compares them.
- **`GetRules`** reads it (`rules_query`). **`SaveRules`** replaces it whole (`save_rules_usecase`): `rules.RulesOf`
  checks every number with `flagmissions.SizingOf`, and a refusal names each, by its name in the proto
  (`flagMissions: … goalPercent is 0, and must be 1 to 100`), as `InvalidArgument`. `audit_save_rules` logs each save
  and refusal at Warn with the document.
- **A save plays at the next draw**: `Briefing.Of` reads the document from postgres when it draws a flag's day, which is
  once a day per flag, so most flags draw with the new numbers the next day; a day already drawn keeps its mission. A
  document postgres keeps that cannot play (edited by hand) fails the draw, and the fact is told again.

## The operator's reads

**What the game gave and how far the players took it, to tune the goals and the points from numbers, not guesses**
(the owner, 2026-11-06: "find good numbers rather than guess day after day"). `missions.v1.AdminService`, on the
console and admin listeners like every admin service, so each method is a tool of the connector too
(`missions_list_flag_days`, `missions_get_mission_totals`, see [Claude as a connector](connector.md)). Both read the
days told that **started** in the window, oldest first, and both are queries (see [Reads are queries](queries.md)).

- **`ListFlagDays(since, until)`** (`flag_days_query`): each day with every flag's day in it, the flag's mission as
  `GetMissions` shows it (`FlagMission`: target, goal, progress, points, done) and what all its players did
  (`tiles_taken`, every tile, blank ones too; `tiles_taken_from_flags`, those another flag held, unset for a day that
  counted none; `shields_broken`; the last two are what the next day's goal is drawn from). A window of 7 days at most: a day of
  every flag is about 15 KB of JSON, and a tool's answer must stay readable. The payload of each kind is read again in
  the query; `TestEveryKindTheStoreKeepsReadsAsItsPlayersSeeIt` keeps each through `postgres_flag_day_store` and asks
  for what `flagmessage.Mission` encodes.
- **`GetMissionTotals(since, until)`** (`totals_query`): each day's briefs, the accounts that finished one mission and
  all of them, and by `MissionKind` how many missions were drawn, started, done and paid, their goals and their
  progress summed. Counts, not rows: a day's briefs are about 700 missions, too many for a tool's answer. A mission is
  done once its progress reaches its goal, every kind's rule, written again in SQL;
  `TestEveryKindIsCountedDoneAndPaidAsTheSheetSaysItIs` keeps one of each kind through `postgres_mission_store` and
  asks for what `Sheet.Statuses` says. A window of 31 days at most.
- **Neither keeps when a flag mission was done**: `flag_missions` has no time. The chat's announcement has it.

## The missions done, told again

**`RetellMissionsDone(dry_run)` tells `MissionsDone` for every account that has done a mission, so the listeners hear
the missions done before the event existed.** A one-off call on `missions.v1.AdminService`
(`missions_retell_missions_done` on the connector), run by hand once after the deploy that added the event.

- **What it does** (`retell_missions_done_usecase`): pages the accounts with at least one mission done, guests
  included, 500 at a time and in the order of their ids (`Store.DoneAfter`), and records one `MissionsDone` each in the
  outbox, as a fact that finishes a mission tells it (`donemessage`), a page per transaction. It grants and pays
  nothing. The answer is how many accounts it told; `dry_run` counts them and records nothing.
  `audit_retell_missions_done` logs each run at Warn.
- **Twice changes nothing.** The totals only grow, and a listener keeps the highest it heard: a second run, or a run
  beside a live fact whose higher totals land first, tells nothing new.
- **The cost**: one event per account with a mission done, which the relay sends 100 at a time, and one stats write each
  in progression.
- **Order**: after the deploy, with `dry_run`, then for real. It must run before a listener that reads the event is
  trusted (progression's level); a listener added after it reads the stream from its start, retold totals included,
  as long as the stream still holds them.
