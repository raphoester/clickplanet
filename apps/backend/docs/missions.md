# Missions (`internal/missions/`)

**A player's missions come one after another: up to 3 open at once, a new one drawn as soon as one is done or lapsed,
until the account finished 5 in the last 24 hours. Each pays XP once done, and coins by its kind.** No day: since 2026-12-02 the missions
know no gamemaster (the owner: "a player gets a new mission as soon as they finish one"). How many are open, how many
an account finishes in a day and whether missions run at all are the missions' own rule sets, which the gamemaster
plays by name, so a battle's set can turn them off (see [The rules](#the-rules)). Each flag's mission of the day, which
gives the flag season points, is the flag missions' (see [Flag missions](flagmissions.md)).
It reads planet's facts (`TilesTaken`, `BombLanded`, `ShieldPlaced`, `Fortified`, `GetTerritories`,
`GetCountrySizes`, `GetAllegianceOf`), the boxes' (`BoxClaimed`, planet's `BonusClaimed` until 2026-11-11 and the bonuses module's until 2026-11-15), the quizzes' (`QuizAnswered`, the offers' until 2026-11-13), and player's
word on an account (`PlayerSignedIn`, `PlayerForgotten`, `GetAccounts`). It tells what it did (`MissionsDone`,
`MissionsPaid`) to whoever listens: progression, which turns the missions done into XP, and the coins, which pay them in coins (see
[Coins](coins.md)). Missions grants no charge (see
[Missions pay XP](#missions-pay-xp)).
Its public route, `/missions.v1.MissionService/*`, is listed in `deploy/vps/caddy/Caddyfile`, as every service's is.

```
internal/missions/internal/
  missions/                         AccountID, Fact (one type per kind) and Counted, MissionID,
                                    Order (one type per kind), Mission, Draw, World and Ground, Slate (an account's
                                    missions drawn: Due, WithFact, WithPayments, NextAt, Statuses), Lapse, Window,
                                    Since, Rules and Part (the rule sets' values), Briefing; Kind and Done (what an
                                    account has done in all, by kind); the Store port and its contract suite
    postgres_mission_store/         the Store over missions.drawn_missions and mission_marks;
                                    records.go is the jsonb format of a mission, one payload per kind
    inmemory_mission_store/         the same port in maps, behind the testing tag
    rpc_planet_world/               what each flag holds and each ground's size, from planet.v1.InternalService
    rpc_planet_allegiance/          the flag an account pledged, from planet.v1.InternalService/GetAllegianceOf
    rpc_player_accounts/            whether an account is signed in, from player.v1.InternalService/GetAccounts (2s timeout)
    payroll/                        pays each mission done once: the payments and MissionsPaid, in one transaction
    donemessage/                    what an account has done in all as the missions.v1.MissionsDone event
    inprocess_missions_feed/        wakes the account's open streams when its missions changed, in this process
    usecases/record_fact_usecase/  get_missions_usecase/  pay_signed_in_usecase/  forget_account_usecase/
              listen_for_events_usecase/  retell_missions_done_usecase/ (audit_retell_missions_done/)
  rules/parts/                      the missions' one part of a rule set (cprules)
  missionsv1controller/             MissionService, AdminService and InternalService (bags), the session interceptors,
                                    the caller, missionmessage
    get_missions_handler/  listen_for_events_handler/  get_mission_totals_handler/totals_query/
    retell_missions_done_handler/  get_rules_handler/rule_sets_query/  save_rule_set_handler/
    play_rule_set_handler/  get_rule_set_names_handler/rule_set_names_query/  get_rule_set_handler/rule_set_query/
  subscribers/                      tiles_taken_subscriber/  bonus_claimed_subscriber/  quiz_answered_subscriber/
                                    bomb_landed_subscriber/  shield_placed_subscriber/  fortified_subscriber/
                                    player_signed_in_subscriber/  player_forgotten_subscriber/  missions_paid_subscriber/
                                    log_subscriber/
  migrations/
```

- **An account's missions are a slate** (`missions.Slate`): every mission drawn to it, numbered in the order drawn
  (`drawn_missions.number`), when it was drawn, how far it went, when it was done and whether it was paid. A mission is
  **open** until it is done or **lapses**, 24 hours after it was drawn (`Lapse`): a rival gone from the map or a ground
  taken whole would hold a slot forever. A lapse costs nothing, and the next mission takes its place.
  - **What is due** (`Slate.Due`): the rules' `open` (3) less the missions open, and never more than the account may
    still finish: `maxDonePerDay` (5) less the missions it finished in the last 24 hours (`Window`, a rolling window: no
    clock of the missions' own) and the ones open. None while the rules are off. With 3 done, 2 are open; with 4, 1.
    `NextAt` is when the oldest of 5 done is 24 hours old, and a mission may be drawn again.
  - **Drawn at a read or a fact** (`Briefing.Of`): what is due is drawn for the flag the account plays then
    (`rpc_planet_allegiance`), from the map then (`rpc_planet_world`), and kept under its number: the store's first
    `Keep` of a number wins, so two reads racing draw one mission. An account that never pledged a flag is drawn none.
    The stream reads the slate again after each fact, so a mission done brings the next within a second.
  - **The cap is kept by the draw, and every mission open counts** (`Slate.WithFact`): a fact counts on each mission
    open at its time, done or not. Since `Due` draws no mission the account may not finish, an account finishes at most
    `maxDonePerDay` in any 24 hours. A mission open past the cap (a cap lowered, or a mission the day migration left
    open) is finished too: a player never sees a mission it cannot finish. Until 2026-12-02 the cap was in `WithFact`:
    the draw filled 3 open whatever was done, and once 5 were done the ones open showed but counted nothing, which the
    players read as missions broken. A fact told after a read drew a mission counts on it too, though it happened a
    moment before: only a lapse ends a mission.
  - **Read since two days** (`missions.Since`): a mission drawn earlier can be neither open, nor finished in the window,
    nor paid any more, so a slate reads 48 hours of rows and the number of the last one ever drawn.
- **Why a cap of 5 and 3 open** (the owner, 2026-12-02): a day had 4 or 5 missions and levels and XP were paced on that.
  From season 1's day 26 to season 2's day 4, 150 to 210 accounts a day were drawn missions, 85 to 133 finished one, and
  1 to 5 finished all of them: about 1.9 done per account that finished one. The hard ones (take 300 to 600 tiles on a
  ground, 7% done; a bomb) held the pace, not the count. 5 keeps the top players' pace; the middle earns more, since a
  mission done no longer ends its day. Both are knobs.
- **A battle may turn them off** (`off` in its set): no fact counts and nothing is drawn; the missions open stay, with
  their progress, and still lapse 24 hours after their draw. `GetMissions` answers `paused`. A set that keeps them on in
  an arena counts the arena's facts as the world's: a take for the flag is a take for the flag on any map, and a mission
  drawn on the arena's map names a flag or a country, which the world's map has too; a target gone from it lapses.
  **The missions play a battle's set with planet** (`rpc_rule_set_plays`), once the battle took its map, as the boxes
  and the quizzes do: see [Arena battles](arenas.md#the-order).
- **Until 2026-12-02 a player's missions were drawn once a day, the gamemaster's day** (`DayStarted`, `mission_days`,
  a brief of 4 or 5 per day and account, `mission_sheets`, `mission_progress`, `mission_payments`), and no day ran
  between two seasons or while a battle ran. Migration `20261202104500_one_after_another` made each brief's missions
  rows of `drawn_missions`, numbered per account by their day and their place in the brief, drawn as their day started
  (season 0's first rows, of days the gamemaster never told, on 2026-10-07 21:00 UTC); a mission done is done as its day
  started, so the missions of the day that ran count against the cap until about its end, and its missions open lapse
  then. The furthest mark of each kind an account's days kept became its `mission_marks`, and the old tables were
  dropped. `MissionsDone` reads `drawn_missions` since, with every mission done before, so its totals only grew.
- **The rules are objects**: a `Mission` is an id and an `Order`, and nothing else.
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
  - **`Draw(account, number, flag, world, open)` is one mission**, seeded by the account and its number, so each
    player's missions are its own and the same draw names it the same; the flag only says what is a rival and whose
    ground is whose. **Two in three take tiles, the third is a feat** (`takesOutOf`, `takesWeight`, as a day of 4 or 5
    had three of tiles), each drawn evenly among its kinds that none open is (`apart`): with every kind open, a take.
    **Every goal is drawn from its span**, in steps of 10 tiles (`span`, `draw.goal`): take 120 to 240 tiles (two
    to four banks) for the flag; take 80 to 160 tiles from a rival, a flag holding 1,000 tiles (`rivalAtLeast`),
    drawn by the ground it holds (`draw.ranked`): a flag holding a third of the map is the target of a third of the
    players' missions, so the leaders share the heat and a small rival gets its turn (with no rival, twice that for the
    flag); take 300 to 600 tiles on a ground of 3,000 tiles or more (`groundAtLeast`) that is not the flag's and of which
    1,000 tiles or more are not the flag's (`openAtLeast`), seventeen countries on today's map (with none, the same
    for the flag). The three floors are `earth-1`'s tiles: on another board, as much ground (`World.atLeast`, the board
    planet's territories name; see [Sized from the board](board-scale.md)), and the goals stay. **The feats**
    (`draw.feats`): catch 3 to 6 boxes, answer 2 to 4 quizzes right, bring 1 to 3 tiles to 10 shields (`wallShields`,
    planet's `charges.shield.perTile`), fortify 20 to 60 tiles, drop 1 or 2 bombs on a big ground, and take 40 to 80
    tiles from a rival on a ground where it holds 300 tiles or more (`raidAtLeast`, the ground drawn evenly among every
    rival's). A world with no ground or no such rival leaves the bomb or the raid out. **No goal reads a day's
    measures**: the spans are fixed, and the map is read at the draw; the flags' goals are sized from the day before
    (see [Flag missions](flagmissions.md)). **The draw knows no level**: a player below
    the bomb's or the shields' rung ([Levels](levels.md#the-unlocks)) can be drawn a bomb or a shield mission it
    draws no charge for while the bonuses' gates are on; a charge held still counts. The goals are sized for a player who
    clicks and plays the boxes: a box and a quiz come every 4 to 8 minutes, a bomb is 1 in 14 of them, a shield box
    holds 5 to 20. Until 2026-12-02 a day's brief was the bank, a rival and a ground, then one or two feats. Until
    2026-10-28 the extras were more rivals and grounds, and a day had 3 to 5 missions, all of
    tiles. The goals were a fixed 60, 40 and 200 until 2026-10-26, when a
    top player finished all three in ten minutes. Until 2026-10-27 every flag aimed at the one leader, so everyone
    attacked the same flag, and a flag could be sent to a ground it already held whole. The world is planet's
    (`GetTerritories`: what each flag holds, how many tiles of it on each country's land, and the shields on its
    tiles; `GetCountrySizes`, `clicks.Borders.CountrySizes`).
  - **A mission pays XP: its goal times its kind's rate.** The rates are progression's (see
    [What a mission pays](levels.md#what-a-mission-pays)); the draw draws no reward. See
    [Missions pay XP](#missions-pay-xp).
  - **A mission is named by its `MissionID`**, a UUID the draw derives from the account and its number (`drawnID`),
    so the same draw names it the same; a mission drawn in a day's brief before 2026-12-02 keeps the id derived from its
    day, its account and its place.
  - **A mission is a row** (`drawn_missions`): its id, account, number, `kind` (the enum `mission_kind`) and
    `payload`, the kind's own fields (`{"flag", "goal"}` for `take_for`, `{"goal"}` for `catch_boxes`), `drawn_at`,
    `progress`, `done_at` (unset while not done) and `paid`. A new kind is a value of the enum and its cases in the
    store and the encoder.
  - **`GetMissions` answers each mission in its kind's own message** (`missionmessage`, `Slate.Statuses`): the ones
    the account finished in the last 24 hours, then the ones open, in the order drawn, and `paused` while the rules
    are off, `next_at_unix_ms` once the account finished its most (`ends_at_unix_ms`, the day's end, is `reserved`). What
    every mission has is its id, its reward, `done`, `paid` and, while open, `lapses_at_unix_ms`; what it asks is a `oneof`, a message per kind with its own
    fields, its goal and how far it went. A client skips a kind it does not know, so a new kind
    reaches an old client as nothing. The reward is a `oneof` too: `xp`, with no amount (the page computes it, see
    [Missions pay XP](#missions-pay-xp)); `charges`, field 1, is `reserved`.
  - **A fact counts on every mission it fits, whatever flag it is for** (`Slate.WithFact`): after a change of flag the
    missions' rivals and grounds still count, and its tiles for the old flag stop; the next missions are drawn for the
    new flag. The client never names the flag. **Progress is counted from planet's events and the
    offers'**, one subscriber each (`missions-progress` for `TilesTaken`, `missions-boxes`, `missions-answers`,
    `missions-bombs`, `missions-shields`, `missions-fortifies`; the boxes and the answers read what planet's streams of
    them still held first, `cpredis.SubscribeMoved`), all through `record_fact_usecase`, up to each goal, in one transaction
    per account under `pg_advisory_xact_lock`, with nothing written once nothing changed. A wrong answer, and a
    bomb, a shield or a fortify with no account, is dropped by its subscriber. **The takes come in batches**
    (`cpredis.SubscribeBatch`: up to 100 ledger events, each with every tile it took): `tiles_taken_subscriber` hands
    each account's takes of a batch to one call, under its own timeout; the use case groups them by account, tops each
    account's slate up once at the batch's last time (`Briefing.Of`), and folds `WithFact` over them, each at its own
    time, in one transaction. Each other fact is a batch of one. Until 2026-11-07 each take was a `TileTaken` of its own, in a
    transaction of its own: an Africa was 51,253 of them (see
    [Giant pockets, measured](enclose.md#giant-pockets-measured-2026-11-07)). **Not from the ledger**: `ledger_events`
    has no time index, and an account's takes since a mission was drawn would read every take it ever made. **A fact told
    twice counts once**: Redis delivers at least once, and the account keeps a mark per kind (`missions.Counted`, the
    `mission_marks.counted_*` columns): the ledger position after the last bomb, shield and fortify it counted, the
    time of the last box and right answer, so one at or below its mark counts nothing. A take's mark is the position
    and index past the last take counted (`missions.LedgerMark`: `counted_takes_below`, `counted_takes_below_index`):
    the takes of a spread or an enclose share one position, and each has its own index, which goes on across the parts
    of an enclose of more than 4,096 tiles. A batch that fails is handled again one event at a time, and the mark skips
    what it counted. Each kind has its own mark because each comes on its own stream, in no order with the others. Two
    boxes or answers of one account in the same microsecond count once.
  - **A mission done is paid at once, with no claim** (`payroll.Pay`, `Slate.WithPayments`). The fact that finishes it
    writes the payment (`drawn_missions.paid`) in the transaction that counts it, and grants nothing: the XP is
    progression's, from `MissionsDone`. A batch of takes pays once: its transaction compares what is due before its
    takes and after them.
  - **The payment is told**: the payroll records `missions.v1.MissionsPaid`, how many missions the account was paid in
    all (`Store.PaidInAll`, a count of the missions paid, under the account's lock), these included, with the payments:
    both are kept, or neither and the fact is told again. `progression` keeps it for the Missions title track. A running
    total, not one event per mission: told twice or late it changes nothing, and the first one brings every payment
    before it. The outbox holds the events, and its relay tells them (`missions-outbox`); it held the flag missions'
    commands and events too until 2026-12-02, which moved to theirs.
  - **What was done is told apart from what was paid** (`missions.v1.MissionsDone`): the fact that finishes one or more
    missions records, in its transaction and before the payroll, how many missions the account has done in all and, by
    `MissionKind`, how many and their goals summed (`Store.DoneBy`, `missions.Done`, `donemessage`). A mission is done
    once its progress reaches its goal, every kind's rule, when the slate sets its `done_at`, which `DoneBy` and
    `totals_query` read. **A guest's missions are told too**, at once: paying waits for a sign-in, telling does
    not, and whether a guest's mission is worth anything is the listener's call (the owner, 2026-11-16, when the player
    level's first slice was reviewed). Missions knows no XP: what a mission done is worth, and to whom, is the
    rewarder's word, as bonuses decides what a box or a right answer pays.
    `MissionsPaid` stays the payment's own fact, which the Missions title track counts. Totals again, so twice, late or lost
    changes nothing, and missions done before the event existed reach the listeners by `RetellMissionsDone` (see
    [The missions done, told again](#the-missions-done-told-again)). Progression hears it
    (`progression-stats-missions-done`) for the level's XP; its Missions title track still counts `MissionsPaid`.
  - **The player hears its progress and its payments on a stream, with no read** (`MissionService.ListenForEvents`,
    `stream MissionEvent`). The stream sends the caller's missions as `GetMissions` answers them (`missions`, `missionmessage.Missions`)
    as it opens, then again after each fact or batch of takes of the caller is counted, and a `heartbeat` every
    `httpServer.streamHeartbeat`. **A fact wakes the stream once its transaction is committed**, a batch once each
    account it names, after all its transactions (`record_fact_usecase`). The flag's mission has a stream of its own
    since 2026-12-02 (see [Flag missions](flagmissions.md#the-mission)). **A stream
    sends at most one read a second** (`listen_for_events_usecase.DefaultGap`): every take moves a mission, and a run of
    clicks would read the missions once per take; what changes during the wait is in the read after it. **A rule set
    played sends them again at once** (`InForce.Watch`): a battle's set pauses them on every open page. That is what
    the game's progress line reads (see the frontend's [Missions](../../frontend/docs/missions.md)). A payment wakes it
    too: missions hears its own `MissionsPaid` (`missions-streams`, `missions_paid_subscriber`), so the missions are read once
    the payment is committed: the card comes about 2 to 4 s after the act that finished the mission, whatever its kind.
    `inprocess_missions_feed` wakes each open stream of the account; changes told while a stream reads them are one
    more read, not one each. Delivery is at most once, and a stream that opens again starts from the whole slate. Until
    2026-11-05 only a payment woke the stream, and progress came with the read 2 s after a run of clicks.
    Until 2026-11-03 the client read `GetMissions` after each run of clicks and 3 s later, and nothing after a box, a
    quiz, a shield or a bomb: a mission those finished showed paid only after the next run of clicks, up to a minute
    later (the owner: "it's perceived as a bug"). The stream needs an account: `NewStreamSessionReader` reads the token,
    since the unary session interceptor does not wrap streams, and a stream with none is refused `Unauthenticated`.
  - **A guest's progress counts and is kept, and its payment waits for sign-in** (its XP does not, see
    [Missions pay XP](#missions-pay-xp)). `payroll` asks player whether the account
    is signed in (`rpc_player_accounts`, `player.v1.InternalService/GetAccounts`, which says what auth says: an
    account player does not answer is not signed in) only when a take finishes a mission. `player.v1.PlayerSignedIn`
    (`missions-signed-in`, `pay_signed_in_usecase`), which player tells at every sign-in and link, pays the missions
    done that were drawn in the last two days (`missions.Since`), so a guest who signs in within them gets them; one
    older stays unpaid, as a day that ended unpaid did. A sign-in to an account linked long ago, or a switch of the
    browser to another account, pays what is due on the account signed in to, which is nothing unless a payment
    failed.
  - **Missions speaks player's language, not auth's.** Until 2026-11-04 it asked auth (`auth.v1.InternalService/GetAccount`,
    `rpc_auth_accounts`) and heard `auth.v1.SignedIn` (`missions-sign-ins`) and `auth.v1.AccountDeleted`
    (`missions-accounts`). `player.v1.PlayerCreated` was not enough to pay on: player tells it once per profile, and
    not when no name could be drawn, while a sign-in paid every time. Why the new groups miss no sign-in and no
    deletion is in [Player](player.md#the-deploy-that-moved-the-others-to-players-events).
  - **`GetMissions` and `ListenForEvents` are `Identified`**, and say which missions are paid. `player.v1.PlayerForgotten`,
    which player tells for every account auth deletes, deletes the account's missions and marks (`missions-forgotten`).

## Missions pay XP

**A player's mission pays XP, its goal times its kind's rate, and coins, its goal times its kind's coin rate.**
Progression owns the XP rates and counts the XP from `MissionsDone` (see [What a mission pays](levels.md#what-a-mission-pays));
the coins module owns the coin rates and pays the coins from the same event (see [Coins](coins.md)), a kind at 0 coins
paying XP alone. Missions knows no XP and no coin, and grants no charge. It ships in the reveal set, with the level on the page (see [The reveal](levels.md#the-reveal)): before it,
nothing showed the XP, and missions paid charges too. A flag's mission still gives season points (see [Flag
missions](flagmissions.md)).

- **On the wire**, a mission's reward is `MissionReward.xp {}`, with no amount. The page reads the rates once from
  progression's `GetLevel.mission_rates` (`xp` for every `per` of the goal) and shows goal × xp ÷ per, floored, the
  server's integer math.
- **A brief drawn before the deploy pays XP like any other.** A mission is an id and an order, so the store reads an
  old brief's orders and leaves its `reward` key: what it does not do, it pays in XP, never the charge it was drawn
  with. A mission done before the deploy was paid its charge, and counted XP too, as every mission done has since
  `MissionsDone`.
- **A guest's sign-in still pays its missions done** (`pay_signed_in_usecase`): the payments and `MissionsPaid`,
  which the Missions title track counts, and no charge. The XP does not wait for it: progression counts a guest's
  missions done once the account links, any day.
- **The charge code is gone**: the purses, the draw of rewards, `Reward`, `planetgrant` and the charge on the wire.
  The reveal deploy's relay sent each `planet.v1.GrantCharges` the binary before left in the outbox, and the next
  deploy dropped the type from the outbox (`20261117104231_no_grant_charges`, which deletes a row still there): the
  outbox cannot keep one now. Planet still handles the command (`apply_grant_handler`), though nothing sends it now.
- **A rollback is a revert of the reveal set.** The briefs drawn while it ran have no `reward`: the code before reads
  them as a charge of no kind, planet refuses its grant (`ErrUnknownKind`) and the old page skips the mission, for the
  rest of that day. The next day's briefs pay charges again.

## The operator's reads

**What the game gave and how far the players took it, to tune the goals from numbers, not guesses** (the owner,
2026-11-06: "find good numbers rather than guess day after day"). `missions.v1.AdminService`, on the console and admin
listeners like every admin service, so each method is a tool of the connector too (`missions_get_mission_totals`,
`missions_get_rules`, `missions_save_rule_set`, see [Claude as a connector](connector.md)). The totals read the UTC days
that **started** in the window, oldest first, and are a query (see [Reads are queries](queries.md)); until 2026-12-02
they read the gamemaster's days, which ran from 21:00 UTC. The flags' days are the flag missions' `ListFlagDays` (see [Flag
missions](flagmissions.md#the-operators-reads)).

- **`GetMissionTotals(since, until)`** (`totals_query`): each UTC day, the accounts drawn a mission that day and the
  ones that finished one of them, and by `MissionKind` how many missions were drawn, started, done and paid, their
  goals and their progress summed. Counts, not rows: a day is about 700 missions, too many for a tool's answer.
  `finished_all` is `reserved`: a slate is never all done. `TestEveryKindIsCountedDoneAndPaidAsTheSlateSaysItIs` keeps
  one of each kind through `postgres_mission_store`. A window of 31 days at most.

## The rules

**The missions keep rule sets of their own**, named like planet's and played by name by the gamemaster beside planet's,
the antibot's, the boxes', the bonuses' and the quizzes' ([The gamemaster](gamemaster.md)), with planet: a battle's set
once the battle took its map. `default` holds every value, another set only what it changes (`cprules`, the quizzes'
pattern: `missions.rule_sets`, `rule_set_choice`). `missions.v1.Rules`, each value named by its path:

- `off` — no fact counts and no mission is drawn; the missions open stay, and `GetMissions` answers `paused`
- `maxDonePerDay` — the most missions an account finishes in any 24 hours: 1 to 50, 5 in `default`
- `open` — how many missions an account has open at once: 1 to 9, 3 in `default`

**Where the sets came from**: migration `20261202104600_rule_sets` seeds `default` and a set of each name planet keeps,
so the schedule finds every set it plays; a set a battle entry or a season's finale plays turns the missions off
(`{"off": true}`), as no mission ran in a battle until then, and every other plays default's (`{}`). A set made later
in planet and not here plays the missions' `default`, on (see [A set a module lacks](gamemaster.md#a-set-a-module-lacks)):
a battle that wants them off needs a set of its name here with `off` set. The backoffice edits them on its Mission
rules page, and its schedule page says "missions: default" on each entry whose set the missions keep none of. `GetRules` and `SaveRuleSet` are on
`missions.v1.AdminService`, `PlayRuleSet`, `GetRuleSetNames` and `GetRuleSet` on its `InternalService`; each set taken
is logged at Warn (`mission rules in force`), each save too (`admin mission rule set saved` or `refused`).

**Why rule sets and not a document**: the owner wants missions in a battle to depend on its mode (2026-12-02), and the
gamemaster plays modes by name. The arrow is then `gamemaster → missions`, which a module that pays for a mission done
and keeps its own rule sets (the coins, #1048) may stand under too: until 2026-12-02 missions heard the gamemaster's
days, and `gamemaster → coins → missions → gamemaster` was a cycle `TestTheModulesDependOnEachOtherWithNoCycle` refused.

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

## The deploy that took the days away (2026-12-02)

- **A hard switch** ([A server restart reloads the page](../../../docs/reload-on-restart.md)): `GetMissionsResponse`
  lost `ends_at_unix_ms`, and the stream's event is `missions`, not `day` (field 1 both). The page first, then the
  server.
- **Nothing is paid twice or lost**: the migration keeps every mission's id, progress and payment, and `MissionsDone`'s
  totals read the same missions done; the payroll pays a row once (`paid`). The groups that count the facts kept their
  names and their marks moved with the accounts, so a fact told again after the deploy counts once.
- **After the deploy**: `XGROUP DESTROY events:gamemaster.v1.DayStarted missions-days`, the group nobody reads now. The
  gamemaster calls the missions' `PlayRuleSet` at its boot, so they play the set in force within a second.
