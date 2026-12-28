# Levels

**One level per linked account, from XP computed from its stats row at each read; only the level is kept.** XP is
never stored, so a change of weights is one reconciliation. A guest has no XP and no level. The page draws what the
server answers (see the frontend's [The level](../../frontend/docs/level.md)).

## What gives XP

- **Each source of XP is one type that reads one count of the stats row**, and is named on the wire (`XpSource`). A
  test fails for a source that gives XP with no wire name, and for a wire name no source gives. A new source also needs
  its line on the page.
- **Each direct hit on the [world Void](void.md#binding-the-world-adapter) gives 1 XP.** The same lifetime count
  drives the title track, so previously recorded hits count too. A strike leaves the first-take bonus untouched.
- **Messages give no XP**: XP for messages would fill the chat with spam.
- **Integer math only**: every fraction is floored.

## What a mission pays

- **A mission pays its goal times its kind's rate**, so a bigger goal pays more. Missions tells the goals; progression
  owns the rates. A test loops the enum, so a new kind of mission with no rate fails. The rates were sized so a mission
  pays about the XP of the play it asks for.
- **A rate is exact, `Rate{XP, Per}`, never a float**, so the page's goal × rate is the server's integer math. The
  server floors once per kind, on the goals summed; a page that shows one mission floors that mission. The two agree
  while a `take_from` goal (3 XP for 2) is even, and missions draws its goals in steps of 10.

## Guests

- **A guest's history counts once it links** (the owner, 2026-11-16): a link keeps the account row, so its next fact
  raises it on the whole stats row, as its titles are earned on its whole career. A guest that signs in to another
  account leaves its history behind.

## The record

- **The missions' count is the missions done, not paid, a guest's too**: the stats keep the highest total heard per
  kind from `MissionsDone`, so a total told twice, late or lost changes nothing. The Missions title track counts
  payments.

## Raised live

- **A level never goes down**: a level the players saw stays, though a stricter scale no longer reaches it. `Raise`
  writes only above the level kept, and the reconciliation's `RaiseAll` never lowers a level a live raise wrote.
- **One write per jump**: from 1 to 9 is one raise, one `level_reached` and one level-up bonus.
- **Most facts stop before any call**: when the stats reach no level above the level kept. Only then is player asked
  whether the account is linked.
- **A raise tells the account's open streams in this process, at most once.** What crosses to another module is
  progression's own facts, kept in the raise's transaction: `KindsUnlocked` and `LevelRaised`.
- **The streams hear the XP each fact gave, by source, before the level it brings** (the owner, 2026-11-18: players
  did not see where their XP came from). XP is never stored, so a gain is a difference: the feed keeps, per account
  with a stream open, what it knows the account earned. A stream starts from the stats as it opens, and one that cannot
  read them fails: from no start, the first gain told would be the account's whole XP. A fact told twice tells nothing.
- **A forgotten account loses its level**, but a raise read before the forget can write it again, as a late fact does
  for the stats.

## The public reads

- **The level answered is the one kept, with the XP the stats give now**, so the card, `GetLevel` and the stream never
  disagree.
- **Another module reads a level with the internal `GetLevel`** (the [clashes](clashes.md) gate the organiser): the
  level kept, with no XP, so it reads one row.
- **A linked account with no level kept answers none, not 1**: level 1 would need player's linked flag in each read,
  and would show 1 while the raise to more is on its way.
- **The XP can sit past the bar** between a fact and its raise, **or under it** after a stricter scale: the server
  sends the numbers as they are, and the page clamps the bar.

## The level-up bonus

- **Each raise that writes fills unlocked stacks to their base limits.** [Extra storage](charges.md#permanent-storage)
  remains available for later rewards and any surplus stays in hand. The raise records `LevelRaised` in its
  transaction. Progression's subscriber to it (`progression-level-ups-to-bonuses`) calls the bonuses' `PayLevelUp`
  and acks the fact once the bonuses answer, so a crash before the answer loses no level-up.
- **One per raise; reaching level 1 is no level up; a reconciliation pays none.**
- **The grant is named by the account and the level** (a SHA-1 UUID of both), so a fact told twice, or a level reached
  again after a forget, pays once. Its namespace and bytes never change: a level-up paid under another name would be
  paid again.
- **The kinds the level unlocks travel with it**: `KindsUnlocked` comes on a stream of its own, in no order with this
  one, so the fill does not wait on it.

## The unlocks

- **Progression keeps the ladder (which level unlocks which kind of bonus); the bonuses module knows no level.** It is
  told each account's unlocked kinds, and draws from them while its set's gates are on (see
  [The bonuses](bonuses.md#the-gates)).
- **Progression calls the bonuses with them (`KeepUnlocks`, in the bonuses' words); the bonuses never hear
  progression**: the gamemaster plays the bonuses' rule sets and progression hears the gamemaster, so hearing
  progression would close a cycle. Each raise that writes records `KindsUnlocked` in the level's transaction, and
  progression's subscriber to it (`progression-unlocks-to-bonuses`) makes the call, so a level kept is never lost to
  the bonuses.
- **The list is whole each time**, and the bonuses keep the latest by `decided_at`, so a call made twice, late or out
  of order changes nothing.
- **A refusal for good of either call (`InvalidArgument`, `FailedPrecondition`) is logged and acked**: progression
  keeps nothing of the answer, and the same call would be refused again. Any other error is no answer, tried again.
- **A kind not on the ladder unlocks at no level**: whether anyone may draw it is the bonuses' `gates.open`. A guest
  has no level, so it draws only the open kinds.
- **A rung's kind is planet's word** (`planet.v1.BonusKind`): a test fails for a rung planet does not name.

## The reconciliation

After a deploy that changes the XP weights, the curve or the ladder:

1. Run `progression_reconcile_levels` with `dry_run`, then for real. It raises every linked account to the level its
   stats reach, never lower, and removes guests' rows. It pays no bonus and tells no stream. It records every account's
   whole list of unlocks again (`KindsUnlocked`, none for a guest), which the bonuses are called with, so it is also
   the backfill of the unlocks.
2. A kind that leaves the bonuses' open kinds for a rung: close its `gates.open` switch only after step 1. Before it,
   no account has the kind unlocked, so a player above its level would be drawn none.
