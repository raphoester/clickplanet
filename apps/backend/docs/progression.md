# Progression (`internal/progression/`)

How far an account went: its stats, its streak and streak freezes, its titles and the title it wears, its takes by
country, the badges beside its name, and its level ([Levels](levels.md)). [Player](player.md) says who an account is.

## Why a module of its own

**`player` held identity and progress together, and the two point opposite ways.** Progress hears the whole game:
planet's takes, bombs and fortifies, the boxes, the quizzes, the chat's messages, the missions, the gamemaster's season
ends and scoring's finales. Identity is heard by the whole game. Together they made three cycles (player ⇄ planet,
player ⇄ scoring, player ⇄ chat). Split, player is upstream of everything and progression is downstream.
`TestTheModulesDependOnEachOtherWithNoCycle` and `TestProgressionKnowsPlayerAndNotAuth` pin it.

- **Progression knows player, never auth.** It hears an account's life in player's events and asks player
  `GetAccounts`. The session verifier is the platform's, so progression's code never names auth.
- **No foreign key to another schema**: an event is how a fact crosses.

## Who the others see: nameplates and departures

**Progression keeps its own copy of the two identity facts it needs, fed by player's events, and never reads player's
tables.**

- **`nameplates`: an account with a username** (from `PlayerCreated`). `GetBadges` and the public `GetProgress` answer
  only an account with one: a guest shows no streak and wears no title anywhere.
- **`departures`: an account asked deleted.** The latest decision by `decided_at` wins, since leaving and returning
  come on two streams, in any order, maybe twice. A decision with no time is refused. The public reads leave a leaving
  account out, exactly as a deleted one; nothing is deleted, so a return shows it again.

## Who may call what

- **`WearTitle` takes the click token (`Attested`); the caller's reads take the identity token (`Identified`).** A
  title worn changes what the other players see; a read shows only the caller's own.
- **`GetBadges` and the public `GetProgress` need no token**: names and badges are public.
- **`GetStats` is the caller's own stats, a guest's too, and never cached.** The public `GetProgress` hides a guest and
  is cached for 10 s, so it cannot tell the page whether its player is a newcomer. The page reads `tiles_taken` here
  to decide its first-visit guide ([guides](guides.md)).
- **The operator's `GetProgress` answers zeros for an account it keeps nothing of, never `NotFound`.** Whether an
  account exists is player's to say.

## The stats

- **The streak day is UTC.** A take the day after the last day extends the streak, a gap the freezes held cover runs
  through, and a longer gap starts it again at 1. A late event older than the last day counts a tile and leaves the
  streak alone.
- **The reads take the streak as of today**: a streak whose last day is before yesterday reads 0, unless freezes cover
  the gap. The rule is `Stats.AsOf` in Go and `progressionread.StreakNow`, the same `CASE` in each query's SQL.
  `progressionread_test.go` pins the two together across UTC midnight: change both or neither.
- **Each account's takes of a batch are one write**, so an enclose of a continent is one write, not 51,000.
- **A take, or a paid action on the world Void, against it or for it, advances the streak through play.** The Void's comes
  as Planet's [`VoidPlayed`](void.md#binding-the-world-adapter), once per account and UTC day: a player who spends a day
  only on the Void makes no take. A message, a bomb, a fortify, a box, a right answer and a mission each only
  move a counter for its track.
- **A fact counts once.** The stats row keeps a mark per kind of fact (the ledger position and index past the last
  take, the position after the last bomb and fortify, the time of the last message, box and right answer), and a fact
  at or before its mark was counted. A take counts only once the ledger flushed it, so the stats never count a take
  the ledger lost.
- **`missions_done` keeps the highest total heard from `MissionsPaid`** and feeds the Missions title track.
  **`missions_by_kind`, from `MissionsDone`, feeds only the level's XP**, a guest's too, paid or not (see
  [Levels](levels.md#the-record)).
- **`fish_fried` is the exact sum in a `bigint`, never rounded.** A `bigint` holds about 7,000 times every fish in the
  sea, while a total kept to 3 digits would stop growing once a bomb's fish round away. A bomb told twice fries its
  fish once, under the bomb's mark.
- **`void_strikes` keeps the highest lifetime total from Planet's [`VoidStruck`](void.md#binding-the-world-adapter).**
  This makes repeated and out-of-order deliveries harmless. Direct hits across invasions advance The Void
  title track and earn [XP](levels.md#what-gives-xp) without adding takes. The streak day is `VoidPlayed`'s to tell. The global hit count
  includes bonus damage and cannot reconstruct individual progress for earlier invasions.
- **The groups kept player's names** (`player-stats`, `player-titles`, …) when the module left player. A group reads
  its stream from the start, so a new name would count every fact in the streams again. Never rename a group.
- **No copy in memory: every call reads or writes postgres.** A take reaches progression over the bus, so a click
  never waits on it, and the calls are few (about 15 takes a second at peak). A copy in memory would load every
  account at boot, and need a dirty set, a flush loop and a window that a hard kill loses.
- **`Store.Record` is one transaction under `pg_advisory_xact_lock` on the account, not `FOR UPDATE`**: a first take
  has no row to lock. `TestFactsEachSubscriberCountsAtOnceAreAllKept` fails without it.
- **`StatsChanged` is published, not put in an outbox**: a lost one only delays a title or a level to the account's
  next fact, and a reconciliation grants what was missed.

### The days played

**A day played is a UTC day with at least one take, or one paid action on the world Void**, whether or not the days follow each other. The coins ask it for
their flag time gate ([Flag time for coins](coins.md#flag-time-for-coins)).

- **A forgiven or a frozen day is never counted as played**: the ledger has no take on it, though the streak holds it.
- **The days before the column came from planet's ledger** (`BackfillDaysPlayed`, run once in production; a second
  run changes nothing). For a handful of the oldest accounts it undercounts: the ledger names no account on the takes
  before the stats began (2026-09-17), so the floor is the best streak less the days forgiven and frozen.

### A forgiven day

**The operator can forgive one UTC day an account missed, so its streak runs through it**
(`AdminService/ForgiveMissedDay`), for a player who lost a long streak to one missed day. The operator decides each
one; nothing calls it alone.

- **Only a day that joins the streak**: a day missing inside its run, or the day after its last day (missed yesterday,
  not played today). Refused: today or later, a day played, a day forgiven or frozen already, a day that joins nothing.
- **A forgiven day gives no day played, tiles or XP.** The backfill excludes these days too.
- **It goes through `record_stats_usecase`**, so the titles, the level and the badges follow. It has no table: the
  Warn log line is the record.

## Streak freezes

**An account holds streak freezes, and one is used on its own for each UTC day missed**: the player has no choice.
The count is a column of the stats row, so a take reads and uses it under the stats' lock.

- **A gap the freezes held cover keeps the streak and uses one per day missed; a longer gap breaks the streak and uses
  none**, so the freezes stay for the next streak.
- **The first take after the gap writes the use** (the days in `frozen_days`); a freeze used is not given back. **The
  reads apply it as of today, before that take** (`StreakNow`, `FreezesNow`, `FrozenNow`), so a player back after a
  covered gap sees its streak alive. No event of its own: the take's `StatsChanged` is enough.
- **A frozen day is no take**, and it is never forgiven.
- **A grant gives freezes once by its id, `<source>:<id>`** (`operator:gift-1`, `coins:<purchase>`, `shekels:<spend>`), kept in the
  stats row, so a grant told twice gives nothing and no two sources' ids meet.
- **A grant past the most freezes held is refused whole**, so a sale never pays for a freeze it would not keep. The
  internal call answers 0 kept, and the caller restores the purchase.
- **A paid freeze has a durable answer even when refused.** Shop may retry after a lost response and a freeze may
  have been used by then. Progression records the outcome and the grant in one transaction. The decision itself
  keeps only the opaque grant id and the outcome. An account with no stats stays without stats. A paid grant
  changes only inventory, so it emits no level or title checks. Coins keeps its original grant ids and rules.
- **The cap is `streak.freezesHeld` in progression's rule sets, and progression always plays `default`**: the schedule
  names none of its sets, since a cap held over days is no battle's knob. A lower cap takes no freeze back; it refuses
  grants until the account holds fewer.
- **The public `GetProgress` card reports both `freeze_limit` and `freeze_slots`, including zero.** A grant checks the
  stored count, so a missed day can lower the displayed `freezes_held` before the next take frees a slot. An account
  without a stats row has zero slots. The card reserves nothing, so the grant checks capacity again under the lock.

## Repairing a broken streak

The first UTC date on which a streak reads zero identifies the loss. For a run ending on D with F freezes,
that date is D + F + 2. A run of at least two days can be repaired. The internal `GetStreakRepair` reads
the old run directly until the next take. That take stores its length, last day and loss date before restarting
at one. A later freeze purchase cannot move the stored date. A new loss supersedes the earlier one.
The best streak alone cannot reconstruct a run already overwritten before this feature was installed.

[Shop](wallet.md) checks the deadline and any extension for verified funding. A top-up leaves the choice
to spend with the buyer. `RepairStreak` checks the loss again under the account lock and uses the committed
spend time so a delayed retry keeps its terms. The deadline can extend at most through the following UTC day.
The grant ID and outcome commit together with the stats, including a durable refusal if the run has changed.
Only the first successful delivery triggers `StatsChanged` for the titles.

The repair forgives the gap through the day before delivery or up to the start of the resumed run.
This keeps a spend confirmed just before midnight useful when delivery crosses midnight. The gap can
include the day of loss at most. A later delivery requires a still-active run that resumed by the following
UTC day. Otherwise progression declines the repair so Shop can return the Shekels.

The repair preserves any new takes and every freeze left by the uncovered gap. If a repair just after
midnight reaches progression ahead of yesterday’s final ledger batch, the real take replaces the forgiven
day and earns its day played once.

## Titles

- **A title is an object, not a row of thresholds.** Each title is a type with its id, its name, its feat in words and
  `EarnedBy(career)`, free to hold any rule. A new rank is a type added to its track, a new track a type listed in the
  catalog: no migration, no proto change. So a title id is text, not an enum type.
- **`titles` imports `stats`, never the other way**: the stats know nothing of titles, and the queries join the two.
  **`wearing` imports `titles`, never the other way**: holding a title and wearing one change apart.
- **A guest earns no title**: nobody could see it. Once it signs in, its next take earns them on its whole career.
- **A track's names fit what it counts, in words a player who learned English from games knows.** Conquest's are army
  words, and a rank past `Warmaster` keeps to them (`Grand Warmaster`, `Supreme Warmaster`). The page draws the
  initial for an id it has no art for, so a new title shows before its art.
- **Only the highest rank of each track is shown; a lower rank stays held**, so a stricter rule or a reconciliation
  never has to give one back.
- **Reconciliation preserves keepsakes** including Halloween 2026, season titles and all five Void ranks.
  A fighter keeps each Void rank earned under an earlier threshold. The next rank uses the current threshold
  and the actual lifetime count. The profile describes the unlock requirement because some fighters earned
  the title with fewer direct hits.
- **What is worn is `wearing.WornOf(shown, chosen)`**: the choice when shown, else the rank shown on its track, else a
  fallback. So a player that wears `Settler` wears `Raider` the moment it earns it, and nothing is rewritten when a
  rank is added or a title revoked.
- **A listener grants titles, not the stats' write.** On `StatsChanged` the award reads the stats again rather than
  trust the event, so a dropped event only delays a title to the account's next fact. It only grants.
- **The operator runs `ReconcileTitles` after a deploy that adds a title or changes a rule**; nothing runs it at boot.
  It grants what is earned and revokes what is not (never a keepsake), and a second run changes nothing. It is safe
  beside the listener, never touches the title worn, and announces nothing.

### A title earned reaches the player at once

**`ListenForEvents` streams the caller's titles and level raises as they come**, from two in-process feeds into one
stream.

- **A stream with no account is refused**: all it says is the caller's own.
- **A grant of `Raider` and `Warlord` together says `Warlord`**, what the catalog shows.
- **At most once**: a stream 8 grants behind loses them, and an account with no stream open hears nothing. The titles
  and the level are still kept.

## The badges

**`GetBadges(account_ids)` is each account's streak as of today and the title it wears**, which the page draws beside
every name (see the frontend's [Badges](../../frontend/docs/badges.md)).

- **`no-store`**: the page is the cache, and an answer kept on the way could undo what the page learned of its own
  badges.
- **An account with nothing to show is left out, whatever the reason** (a guest, never named, deleted, asked deleted,
  or no streak and no title), so a caller cannot tell the reasons apart and nothing hidden leaks.
- **The title worn follows the commands' rule**: `TestEachBadgeIsWhatTheRulesShowBesideTheName` runs the same rows
  through both.

## The public card

**`GetProgress(account_id)` is `NotFound` for an account the others do not see** (no nameplate, or leaving), and never
answers the account id: the caller holds it.

## Takes by country

**The countries a player plays for and against are a read projection that progression keeps from planet's facts**: no
rule reads it, so it has no domain package, no store port and no copy in memory. The read before it scanned every event
of the account in planet's ledger at each call: it timed out in the outage of 2026-11-29, and the seasons that end may
leave the ledger.

- **`TilesTaken` adds; `TakesForgotten` (a revert) takes off** (see [A revert erases the takes it
  forgot](revert-erasure.md#told-to-the-other-modules)).
- **Every change is a sum applied once by the identity of its fact, so facts may come twice, late or in any order.** It
  keeps no mark past the last fact, unlike the stats: a fact below a mark would be lost. A take counts once by its
  ledger position and first tile's index; a forgotten event comes off once by its position. A forget heard before its
  takes goes below zero, and the reads show only what is above zero.
- **A take's id is kept for 48 hours of the account's play**, twice the longest the bus tries a fact. A take more than
  48 hours behind the account's newest is not counted. The index on `(account_id, taken_at)` finds the newest take
  and the expired ones without reading the whole window twice per batch. Only a first or earlier position writes
  `heard_from`. Counting, filling and forgetting hold the same account lock.
- **The totals run since the ledger names accounts, never per season** (decided in season 0). Neither list adds up to
  `tiles_taken`, which never takes a reverted take back.

### The backfill of the takes by country

**`AdminService/BackfillTakesByCountry(dry_run)` fills each account's takes from before the first one counted live,
from planet's ledger.** A filled account is left as it is, so a second run changes nothing.

1. Run it with `dry_run` first.
2. Run it off-peak (not 18:00 to 22:00 UTC): each page of 500 accounts scans their ledger rows.
3. Run it again while it answers `skipped`: an account that took a tile while planet read is skipped, and filled at the
   next run.

## An account forgotten

**`PlayerForgotten` deletes everything progression keeps of the account, one group per concept**, each deleting what is
left. A fact still in transit, including a queued Void total, or a token minted before deletion (valid for an hour)
can create a new stats row. A grant read before the forget can leave title rows.

## The tables and their move

**Progression's first migration moved `stats`, `titles`, `worn_titles` and `finale_fights` from schema `player` with
`ALTER TABLE … SET SCHEMA`**: one instant statement per table, indexes and constraints kept, nothing copied and no
second release to drop. So progression's database user must own them. On a fresh database, player's old migrations
still make the four tables, and progression, built after player, moves them.
