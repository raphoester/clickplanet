# Missions (`internal/missions/`)

A player's missions, one after another: up to 3 open, a new one drawn as one is done or lapses, at most 5 done in any
24 hours. Each pays XP (progression's) and coins (the coins'). Each flag's mission of the day is the flag missions'
([Flag missions](flagmissions.md)).

## The slate

- **No day: a new mission comes as soon as one is done or lapses.** The 24 hours are a rolling window, so missions
  keep no clock and hear nothing of the gamemaster.
- **A mission lapses 24 hours after it is drawn**: a rival gone from the map, or a ground taken whole, would hold a
  slot forever. A lapse costs nothing.
- **The cap is kept by the draw, not by the count.** `Slate.Due` draws no mission the account may not finish, and every
  open mission counts each fact. When the cap was in the count, the missions past it showed but counted nothing, and
  players read that as missions broken. A mission open past the cap (a cap lowered) is finished too.
- **Why 5 done and 3 open**: the levels and the XP were paced on 4 or 5 missions a day, and 5 keeps the top players'
  pace. A player that finishes one does about 1.9, so the middle earns more now that a mission done no longer ends its
  day. Both are knobs.
- **Drawn at a read or a fact, for the flag the account plays then, kept under its number**: the store's first `Keep`
  of a number wins, so two reads that race draw one mission. An account with no flag pledged is drawn none.
- **A slate reads 48 hours of rows**: an older mission can be neither open, nor in the window, nor paid.

## The draw

- **A draw is seeded by the account and the mission's number**, so the same draw names the same mission and id.
- **Two in three missions take tiles; the third is a feat**, each kind drawn evenly among the kinds not open.
- **A rival is drawn by the ground it holds**: a flag that holds a third of the map is the target of a third of the
  missions, so the leaders share the heat and a small rival gets its turn. When every mission aimed at the one leader,
  everyone attacked the same flag.
- **Goals are drawn from fixed spans; no goal reads a day's measures.** Fixed goals were too easy: a top player
  finished all three in ten minutes. Tile goals come in steps of 10, which every coin rate's `per` divides.
- **The ground floors are `earth-1`'s tiles, scaled by the board** ([Sized from the board](boards-and-eras.md#sized-from-the-board)); the goals
  do not scale.
- **The draw knows no level**: a player below the bomb's rung can be drawn a bomb mission. A bomb held still counts.
- **A new kind is a new `Order` type, a value of the `mission_kind` enum, and its cases in the store and the
  encoder.** A page skips a kind it does not know, so a new kind reaches an old page as nothing.

## Counting

- **A fact counts on every open mission it fits, whatever flag it is for**: after a change of flag the old rivals and
  grounds still count.
- **Progress counts planet's, the boxes' and the quizzes' events, not the ledger.** `ledger_events` has no time index,
  and an account's takes since a draw would read every take it ever made.
- **Takes come in batches, one transaction per account per batch.** When each take was its own transaction, an enclose
  of Africa was 51,253 of them.
- **A fact told twice counts once**: the account keeps a mark per kind, since each kind comes on its own stream in no
  order with the others. Two boxes or answers of one account in the same microsecond count once.
- **A battle's rule set can turn missions off**: nothing counts and nothing is drawn; open missions keep their progress
  and still lapse.

## Missions pay XP

**A mission pays XP, its goal times its kind's rate, and coins, its goal times its kind's coin rate.** Missions knows no
XP and no coin: what a mission done is worth, and to whom, is the listener's word. Progression owns the XP rates
([What a mission pays](levels.md#what-a-mission-pays)), the coins own the coin rates ([Coins](coins.md)), and a kind at
0 coins pays XP alone. Missions grants no charge.

- **A mission done is paid at once, with no claim**, in the transaction of the fact that finishes it.
- **It tells two running totals: `MissionsDone` (done, by kind) and `MissionsPaid` (paid in all).** Told twice, late or
  lost changes nothing: a listener keeps the highest it heard, and the first event brings everything before it.
  Progression turns `MissionsDone` into XP and counts `MissionsPaid` for the Missions title track; the coins pay
  `MissionsDone`.
- **`MissionsDone` tells a guest's missions at once; the payment waits for a sign-in.** Whether a guest's mission is
  worth anything is the listener's call. Paying asks player whether the account is signed in, and
  `PlayerSignedIn` pays the missions done in the last 48 hours, so a guest who signs in within two days gets them.
  It pays on `PlayerSignedIn`, not `PlayerCreated`, which is told once per profile and not when no name could be drawn.
- **The wire carries `MissionReward.xp {}` with no amount.** The page reads the rates from progression's
  `GetLevel.mission_rates` and computes goal × xp ÷ per, floored, the server's integer math.
- **The charge rewards are gone.** Planet still handles a `GrantCharges` command, but nothing sends one, and missions'
  outbox can no longer hold one.

## The stream

- **`ListenForEvents` sends the whole slate after each fact, at most once a second**: every take moves a mission, and a
  run of clicks would read once per take.
- **It wakes after the transaction commits, and again on missions' own `MissionsPaid`**, so a mission done shows 2 to
  4 s after the act, whatever its kind. When only a run of clicks read the missions, a box, a quiz, a shield or a bomb
  showed its reward up to a minute late, and players read it as a bug.
- **A rule set played sends it again at once**, so a battle pauses the missions on every open page.
- **At most once**: a stream that opens again starts from the whole slate.

## The rules

**Missions keep their own rule sets (`off`, `maxDonePerDay`, `open`), which the gamemaster plays by name, with planet,
once a battle took its map.**

- **Why rule sets and not a document**: missions in a battle depend on its mode, and the gamemaster plays modes by
  name. That needs the arrow gamemaster → missions, so missions must hear nothing of the gamemaster: when they heard
  its days, gamemaster → coins → missions → gamemaster was a cycle. (The coins keep a document anyway, for a cycle
  through progression: see [Coins](coins.md#where-it-sits).)
- **A battle that wants missions off needs a set of its name here with `off`**: a set planet has and missions lack
  plays missions' `default`, on (see [A set a module lacks](gamemaster.md#a-set-a-module-lacks)).

## The operator's reads

**`GetMissionTotals(since, until)` answers counts by UTC day and kind, not rows**: a day is about 700 missions, too many
for a tool's answer. 31 days at most.

## The missions done, told again

**A new listener of `MissionsDone` that needs every account's totals must run `RetellMissionsDone`**: a group reads its
stream from the start only as long as the stream still holds the events.

1. Run it with `dry_run`: it counts the accounts it would tell.
2. Run it for real. It tells one `MissionsDone` per account with a mission done, through the outbox, and pays nothing.

The totals only grow and listeners keep the highest, so a second run changes nothing.
