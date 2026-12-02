# The antibot's rules (`antibot.rule_sets`)

**Every bound the antibot judges with is a rule, kept in postgres and edited from the backoffice** (Ops → Anti-bot
rules), each watchdog's on/off switch included. The YAML `antiBot` block keeps the machine only. Until 2026-10-26 every
bound was in the YAML, read once when each watchdog was built, so a change was a deploy and a restart. For the Final
Battle the operator needs a looser crowd for one evening, from the page.

## A rule set

**`default` holds every value; every other set holds only the values it changes, and judges with default's for the
rest** (2026-10-31, as planet's: see [Rules](rules.md#a-rule-set)). Every value of `antibot.v1.Rules` is `optional`,
so a set can hold a zero or an `enabled: false` of its own. Its snapshot is the wire's message:
`cprules.Snapshot[*antibotv1.Rules]{Name, Rules}`, which postgres keeps as a document and the operator's calls carry.
`Snapshot.Restore(parts, defaults)` is the one check. The machinery is `cprules`, shared with planet and the offers (see
[Shared](shared.md)); the antibot's `rules` package keeps its fixtures (`rules.Seeded()`) and the tests of its values.

- **What a set judges with is default's values with its own written over them** (`cpproto.Overlay`), value by value.
  `bans.banDurations` is one value, held when it has a step: a set with none plays default's ladder. `default` plays
  alone. `TakeSnapshot()` is what the set holds; `TakePlayedSnapshot()`, what it judges with, is what the log prints.
- **An unset bound** (`shape` and `clock`, below) never reads in `default`; in another set it is default's. No set can
  unset a bound `default` holds.

- **Each part is read by the package that judges with it.** A watchdog, the jury and the ban book each own their
  `Rules`, its `Validate`, its `RulesOf(*antibotv1.XRules)` and a `Part` (`cprules.PartOf[*antibotv1.Rules, Rules]{Key,
  Read}`) that takes it out of the set's message. `cprules` names none of them.
- **`guard.Parts()` is the one list of parts**, beside the code that builds every watchdog. A new watchdog adds its
  field to `antibot.v1.Rules`, its package, and one line there; nothing in `cprules`, the store or the handlers changes.
- **`Restore` reads and validates every part of what the set judges with**, and keeps each part's `Rules`, so a read
  never converts again. It refuses a set any part refuses, with every reason, each named by its path as
  `antibot.v1.Rules` writes it: `cohort.certainMembers is 1, under minMembers (2); rotator.maxShare is 0, and must be
  above 0`. A value neither the set nor `default` holds reads as zero, which its `Validate` refuses. Each `Validate`
  refuses what the watchdog's `withDefaults` used to repair: a zero that meant "the default", a certain bound under its
  suspect bound, a sample count over what the watchdog keeps.
- **A zero that never reads is a rule of its own** where it was one before: `defender.minShare`,
  `retaker.minTiles`, `rotator.minSpans` and `certainSpans`, the churner's bounds, `stamina.minBusy`. The four bounds of `shape` and `clock`
  are unset in `default` rather than zero (a pointer in Go, as every value now): 0 is a skew.
- **The name** is a lowercase letter, then up to 31 of a-z, 0-9, `-` and `_`: the names planet's rule sets take.
- **`default`** is seeded by migration `20261026230000_rule_sets` with production's values of that day:
  `deploy/vps/backend.yaml`, plus what each watchdog's `withDefaults` filled in for the keys it left out (the catcher's
  `foreign.window` 1h, the scraper's `certainOffMap` 2, the clock's 1s, 120, 600 and 30m), and every watchdog on.
  `TestTheMigrationSeedsDefaultWithProductionsRules` compares it with `rules.Seeded()`, the fixture the tests share.

### The rules, by part

- `bans.enforce` — off judges, logs and counts, and tells planet to refuse nobody; the mode to deploy in
- `bans.banDurations` — the ban for each offence (the last step repeats). An offence is a ban that starts while none is
  running; a flag on a running ban only extends it. **Offences are never forgotten**, but for the one an operator lifts
  with `UnbanPlayer`
- `bans.reflagInterval` — how soon a banned caller can be judged again
- `jury.minSuspects` — how many watchdogs at `suspect` make a ban; one at `certain` bans alone; `stamina` and `defence`
  together count as one
- `jury.suspicionWindow` — how long a verdict stands while another watchdog catches up
- `<watchdog>.enabled` — off, the jury reads the watchdog as clear (see [A watchdog turned off](#a-watchdog-turned-off))
- `retaker.reactionWindow`, `minReactions`, `maxSpread`, `maxMedian` — what counts as a reaction, how many are needed,
  and the band that reads `suspect` then `certain`; `minTiles`, `roamMedian`, `certainTiles` — the `roam` rule
- `sequencer.minSteps`, `minShare`, `certainSteps`, `certainShare` — how long a run of constant-stride clicks must be,
  and how much of it must sit at that stride
- `metronome.maxGap`, `maxSpread`, `minClicks`, `certainFor`, `certainClicks` — what ends a run, how tight its gaps
  must be, and how long it must hold; `shape.maxGap`, `clicks`, `maxSkew`, `certainClicks`, `certainSkew` — the longest
  gap sampled, and the skew of the last gaps that reads each level (unset, it only measures); `clock.period`, `clicks`,
  `minCoherence`, `certainClicks`, `certainFor`, `certainCoherence` — the beat and the coherence that reads each level
  (unset, it only measures); `stamina.clicks`, `window`, `minBusy`, `certainBusy` — what makes a slice busy, and the
  busy time inside the window that reads each level (zero never reads)
- `defender.retakeWindow`, `minClicks`, `minShare`, `certainClicks`, `certainShare` — what counts as a retake, and the
  share of takes that reads `suspect` then `certain`; a zero share never reads
- `catcher.minCatches`, `maxMedian`, `certainMedian` — how many boxes in a row must all be caught, and the median
  offer-to-claim delay that reads `suspect` then `certain`; `foreign.window`, `minClaims`, `certainClaims` — the claims
  of boxes offered to another scope (zero never reads)
- `cohort.startWindow`, `minClicks`, `minFlagShare`, `rateRatio`, `lengthRatio`, `quietAfter`, `minMembers` — what makes
  two scopes in step, and how many of them read `suspect`; `certainCohorts`, `certainMembers` (the crowd),
  `chainWindow` — how many groups, or scopes in one group, read `certain`
- `scraper.minMaps`, `certainMaps` — the whole maps read beyond one per stream opened that read `suspect` then
  `certain`; `certainOffMap` — the reads off the map that read `certain` however little was read
- `churner.window`, `v6`, `v4` — the guest accounts born on one scope that read each level; `relay.handoff`, `maxLife`,
  `minClicks`, `minFlagShare`, `minLinks`, `certainLinks` — the takeovers
- `hopper.minAngle`, `minGap`, `maxGap`, `minSteps`, `minShare`, `certainSteps`, `certainShare` — what a hop is, and the
  share of hops that reads each level
- `sharing.enabled`, `window`, `maxAccounts` — not a watchdog: two accounts that play in turns from one scope inside the
  window are each shown a notice, once, unless more accounts than `maxAccounts` tried there; it bans nothing (see
  [Two accounts on one connection](antibot.md#two-accounts-on-one-connection-a-notice-never-a-ban)). Migration
  `20261115120000_notices` writes it into `default`: on, 1 hour, 3 accounts
- `rotator.window`, `span`, `minSeconds`, `maxShare` — how far back slots count, the length chance is counted in
  (whole seconds; a span that does not divide `rotator.slot` ends with the slot), the seconds each account must click
  in for a pair to share a span, and the share of chance a rotating pair stays under; `minByChance` and `minSpans` —
  the shared seconds chance must have given and the shared spans that read `suspect`, which the jury counts for nothing
  but on a ring warned before, which it bans; `certainByChance` and `certainSpans` — the same for `certain`, which
  warns the ring's accounts alone, once. A floor of 0 spans is off. Migration `20261126171730_rotator_spans` wrote
  `default`'s: 1 minute, 3 seconds, chance 15 and 30, 10 spans each, in place of 5-minute slots, 15 seconds, chance 90
  and 300, 24 and 48 slots (`minSlots`, `certainSlots`, gone from every set). See [the rotator](antibot.md) and
  [A ring is warned before its ban](antibot.md#a-ring-is-warned-before-its-ban)

## Where it is kept

**One row per set, the rules as one `jsonb` document**: `antibot.rule_sets(name, rules)`, the values the set holds as
protojson writes an `antibot.v1.Rules`: a value held is written, a zero too; a value left unset is not. About 85 values
in a dozen parts would be a column each, and a migration for every rule added. The proto message is already the
wire's, so the store, the RPC and the page read one shape.

- **The store answers sets, never snapshots** (`cprules.Store`: `Set(ctx, name) (Set, error)`, `Names(ctx)`, `Save(ctx, Set)`).
  `cprules.PostgresStore` is built with `guard.Parts()`: it finds a set and `default` by name and restores the one
  over the other, lists the names kept (`Names`), and upserts a set's snapshot. The snapshot never leaves the store. A
  set kept that cannot play, after a hand edit in SQL or a rule added with no migration, is an error that wraps
  `cprules.ErrInvalidSet` and names the set. `cprules.MemoryStore` is the fake (its `Keep` writes a set that cannot
  play), and `cprules.StoreContractSuite` runs on both, the postgres one on the antibot's migrations with its values
  (`rules/postgres_store_test.go`). A key the proto no longer has is ignored on read.
- **A rule added later needs a migration** that writes its value into `default` (`jsonb_set`); every other set judges
  with it from there. Without one, default reads the value as zero; where zero cannot be judged with, no set restores,
  the antibot keeps the rules in force, and the next boot is refused.
- **Migration `20261031180000_rule_sets_inherit_default`** made every set but `default` hold only what it changes, as
  planet's did: a value equal to default's dropped, one left out or `null` written as the zero it read as. It stops
  with an error if a set left unset a bound (`maxSkew`, `certainSkew`, `minCoherence`, `certainCoherence`) that
  `default` holds, since no set can say "unset" over it. The down migration writes default's values back.

## The rules in force

**The antibot holds the set it plays in one `atomic.Pointer` (`cprules.InForce`).** Each watchdog, the jury and the ban
book are built with `cprules.Reader(inForce, <package>.Part)`, a `func() Rules` that reads their part of the set in force
each time it is called. They call it when they judge, not when they are built: a set taken applies from the next click.
`TestASetTakenJudgesFromTheNextClick` pins it through the guard. A watchdog reads its rules once per call, so one
judgement sees one set.

- **`cprules.PlayUseCase` plays when something changes, never on a timer**: at boot (`Execute`) the set the schedule
  chose last, and `default` until it chose one; then each `antibot.v1.InternalService/PlayRuleSet` the schedule calls
  (`Play`, from `antibotv1controller/play_rule_set_handler`); the same turn called again, with the same `decided_at`, is
  no newer and changes nothing (see [The gamemaster as a reconciler](gamemaster-reconciler.md)). After each save, `Execute` plays the set chosen last again (see [The
  operator](#the-operator)), so a save of the set in force takes over at once. Each time it reads the set to play from the store, which restores it, and enforces it when its
  values changed (`Set.Equal`), one play at a time under a lock. A kept choice whose set is gone plays `default` at boot; a broken set refuses it. A failed read,
  or a kept set that cannot play, keeps the rules in force; the caller gets the error and `cprules.LoggedPlay` logs it.
  Until 2026-10-26 a runner read postgres every second; with the schedule and the operator's saves as the only things
  that change the rules in force, a push is enough, and a hand edit in SQL takes effect at the next play or boot.
- **The choice is kept** in `antibot.rule_set_choice` (`cprules.Choice`, one row, `cprules.PostgresChoices`): a later
  decision overrules it, and an older one or one sent again changes nothing. A set the antibot keeps none of
  plays `default`, the choice kept and the call answered with `played: "default"` (see [A set a module
  lacks](gamemaster.md#a-set-a-module-lacks)); one that cannot play is refused (`FailedPrecondition`): the rules in
  force stay, the choice is not kept, and the schedule calls again each minute.
- **Each set taken tells planet every running ban again** (`bans.Book.Restate`, the play use case's `cprules.Hook`;
  planet and the offers play with none), under the set's `bans.enforce`: a set that stops enforcing admits the banned
  callers at once, and one that enforces refuses them again. The first take is at
  boot, before the antibot hears anything, so the bans running at a deploy reach planet's table as before. A failed
  restatement fails the call, and is tried again at the next play: the schedule's call a minute later, or the next boot.
- **`cprules.LoggedPlay` logs each set taken** at Warn (`antibot rules in force`, `set`, `rules` as protojson), and each
  failure or refusal at Error, and the start line (`antibot enabled`) names the set and the watchdogs on.

## A watchdog turned off

**Every watchdog is built, and `<watchdog>.enabled` decides whether its reading counts.** Off, the jury reads it as
clear: no rise, no suspect, no certain, and `InspectPlayer` shows `clear`. It keeps watching all the same: every try,
take, box and map read still reaches it, its sweep still feeds its histogram, and its evidence is saved. So turning it
on again reads at once, on full windows, and memory is what it was when all ten were on. Until 2026-10-26 a watchdog
off in the YAML was never built. `TestAWatchdogTurnedOffKeepsWatchingAndCountsForNothing` pins it.

## Which set plays

**The schedule picks it**, in the gamemaster module, and calls it in the antibot's words (`antibot.v1.InternalService/PlayRuleSet`, see
[The gamemaster module](gamemaster.md)). The antibot was to follow the name of planet's set; now each module is told
on its own, so planet never hears of a crowd, and the antibot never follows planet.

- **The antibot has no switch of its own for which set plays.** No operator call picks the set in force.
- **`antibot.v1.InternalService/GetRuleSetNames`** answers the names of the sets postgres keeps, so the gamemaster module
  refuses an entry of a set no module keeps.
- **For the Final Battle** (Sat 31 Oct 2026, 21:00–23:00 UTC), an entry plays `rush`. An antibot set `rush` that holds
  `cohort.certainMembers` 50 makes the crowd bound 50 for the evening, and judges with default's for the rest. It must
  be saved before 21:00: an antibot with no `rush` refuses the call and keeps `default`. A save of `rush` while it
  plays takes over at once.
- **A stream needs no entry.** Since 2026-11-12 `default` holds `cohort.enabled` false and `churner.enabled` false,
  and no other set turns them on, so every hour, battles too, keeps a streamer's chat. See
  [A streamer's chat](antibot.md#a-streamers-chat).

## The machine, in the YAML

The config keeps what bounds memory and the keys that shape the evidence, one block per watchdog with no `detector`
level since the switches left:

- `enabled` (the module), `database`, `redis`;
- `evidence.saveInterval` and `retention` (also how long an unban's pardon lasts);
- every `trackWindow` and `sweepInterval`, `jury`'s included. The retaker, the sequencer, the defender, the scraper and
  the hopper also read their `trackWindow` as the window their rule counts over, so it is changed by a deploy. Where a
  rule's window must fit inside it, the sweep keeps the longer: the cohort keeps `chainWindow`, the churner
  `window + relay.handoff`;
- `metronome.stamina.slice` and `rotator.slot`: the evidence is counted per slice or slot and saved with its length,
  and a section saved under another length is dropped;
- `cohort.v4Bits`/`v6Bits` and `churner.relay.v4Bits`/`v6Bits`: read when a scope or an account is first seen, to index
  it by its wider prefix. A live change would split one network across two indexes for a `trackWindow`.

`TestEveryAntibotKeyIsOneTheConfigReads` decodes each YAML file's `antiBot` block with unused keys refused: a rule left
in a file would be read by nothing.

## The operator

`antibot.v1.AdminService` (see [Operator tools](admin.md)):

- **`GetRules`** answers every set postgres keeps, `default` first, as kept (one that cannot play too, so it can be
  mended), and `playing`, the name of the set in force. It is a query (`rule_sets_query`) beside the name `InForce`
  holds: it reads the documents, not the store, which refuses a set that cannot play.
- **`SaveRuleSet{set}`** makes a set or replaces the values it holds, checked over the `default` kept. A set `Restore`
  refuses is `InvalidArgument`, with every reason. A save of `default` is refused while another set cannot judge over
  it, each such set named, in one transaction (see [Rules](rules.md#the-operator)). `cprules.AuditedSave` logs every
  save at Warn (`admin antibot rule set saved` or `refused`, with the rules).
- **No operator call picks the set in force.** What plays is the schedule, with its priorities; an operator never
  overrides it, here or anywhere (the user's rule, 2026-10-26). **A save of the set in force takes over at once**
  (2026-10-28): `SaveRuleSet` keeps the set, then `PlayUseCase.Execute` plays the set chosen last again, under
  the lock the schedule's plays take, and enforces the new values. A play that fails after the save is an error; the
  set stays kept.
