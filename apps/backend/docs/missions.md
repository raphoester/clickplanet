# Missions (`internal/missions/`)

**Every player has four or five missions a day of its own, and each pays XP once done.** Each flag's mission of the
day, which gives the flag season points, is the flag missions' since 2026-12-02 (see [Flag missions](flagmissions.md)).
It reads planet's facts (`TilesTaken`, `BombLanded`, `ShieldPlaced`, `Fortified`, `GetTerritories`,
`GetCountrySizes`, `GetAllegianceOf`), the boxes' (`BoxClaimed`, planet's `BonusClaimed` until 2026-11-11 and the bonuses module's until 2026-11-15), the quizzes' (`QuizAnswered`, the offers' until 2026-11-13), the
gamemaster's days (`DayStarted`), player's
word on an account (`PlayerSignedIn`, `PlayerForgotten`, `GetAccounts`). It tells what it did (`MissionsDone`,
`MissionsPaid`) to whoever listens: progression, which turns the missions done into XP. Missions grants no charge (see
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
    inprocess_day_feed/             wakes the account's open streams when its day changed, in this process
    usecases/record_fact_usecase/  get_missions_usecase/  pay_signed_in_usecase/  forget_account_usecase/
              listen_for_events_usecase/  retell_missions_done_usecase/ (audit_retell_missions_done/)
  missionsv1controller/             MissionService and AdminService (bags), the session interceptors, the caller,
                                    missionmessage
    get_missions_handler/  listen_for_events_handler/  get_mission_totals_handler/totals_query/
    retell_missions_done_handler/
  subscribers/                      tiles_taken_subscriber/  bonus_claimed_subscriber/  quiz_answered_subscriber/
                                    bomb_landed_subscriber/  shield_placed_subscriber/  fortified_subscriber/
                                    day_started_subscriber/  player_signed_in_subscriber/  player_forgotten_subscriber/
                                    missions_paid_subscriber/  log_subscriber/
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
    before it. The outbox holds the events, and its relay tells them (`missions-outbox`); it held the flag missions'
    commands and events too until 2026-12-02, which moved to theirs.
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
    account it names, after all its transactions (`record_fact_usecase`). The flag's mission has a stream of its own
    since 2026-12-02 (see [Flag missions](flagmissions.md#the-mission)). **A stream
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
nothing showed the XP, and missions paid charges too. A flag's mission still gives season points (see [Flag
missions](flagmissions.md)).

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

## The operator's reads

**What the game gave and how far the players took it, to tune the goals from numbers, not guesses** (the owner,
2026-11-06: "find good numbers rather than guess day after day"). `missions.v1.AdminService`, on the console and admin
listeners like every admin service, so each method is a tool of the connector too (`missions_get_mission_totals`, see
[Claude as a connector](connector.md)). It reads the days told that **started** in the window, oldest first, and is a
query (see [Reads are queries](queries.md)). The flags' days are the flag missions' `ListFlagDays` (see [Flag
missions](flagmissions.md#the-operators-reads)).

- **`GetMissionTotals(since, until)`** (`totals_query`): each day's briefs, the accounts that finished one mission and
  all of them, and by `MissionKind` how many missions were drawn, started, done and paid, their goals and their
  progress summed. Counts, not rows: a day's briefs are about 700 missions, too many for a tool's answer. A mission is
  done once its progress reaches its goal, every kind's rule, written again in SQL;
  `TestEveryKindIsCountedDoneAndPaidAsTheSheetSaysItIs` keeps one of each kind through `postgres_mission_store` and
  asks for what `Sheet.Statuses` says. A window of 31 days at most.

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
