# The antibot's rules (`antibot.rule_sets`)

**Every bound the antibot judges with is a rule, kept in postgres and edited from the backoffice**, each watchdog's
on/off switch too. The YAML `antiBot` block keeps only the machine. When the bounds were in the YAML, a change was a
deploy and a restart, and the operator needs a looser bound for one evening from the page. The meaning of each rule
is in the comments of `proto/antibot/v1/rules.proto`.

## A rule set

- **`default` holds every value; any other set holds only what it changes**, and judges with default's for the rest,
  value by value, as planet's sets do (see [Rules](rules.md#a-rule-set)). The machinery is the shared `cprules`.
- **An unset bound never reads.** The bounds of `shape` and `clock` are pointers, unset in `default`, because 0 is a
  skew. No set can unset a bound `default` holds.
- **Each part is read and validated by the package that judges with it.** `guard.Parts()` is the one list of parts.
  A new watchdog adds its field to `antibot.v1.Rules`, its package, and one line there; `cprules`, the store and the
  handlers do not change.
- **A set is refused whole, with every reason**, when any part refuses it: a zero that once meant "the default", a
  `certain` bound under its `suspect` bound, a sample count over what the watchdog keeps.
- **One row per set, the rules as one `jsonb` document** in the shape of `antibot.v1.Rules`. About 85 values would be
  a column each, and a migration for every rule. The proto message is already the wire's, so the store, the RPC and
  the page read one shape.
- **A rule added later needs a migration that writes its value into `default`** (`jsonb_set`). Without one, `default`
  reads it as zero; where zero cannot judge, no set restores, the rules in force stay, and the next boot is refused.

## The rules in force

- **The set in force is one atomic pointer, read each time a rule judges**, not when a watchdog is built. A set taken
  applies from the next click. A watchdog reads its rules once per call, so one judgement sees one set.
- **A set plays when something changes, never on a timer**: at boot, at each call of the schedule, and after each
  save. A hand edit in SQL takes effect at the next play or boot.
- **The schedule picks the set, in the gamemaster, and calls the antibot in its own words**
  (`antibot.v1.InternalService/PlayRuleSet`). The antibot never follows planet's set, so planet never hears of a
  crowd. A set the antibot keeps none of plays `default` (see
  [A set a module lacks](gamemaster.md#a-set-a-module-lacks)). One that cannot play is refused, and the rules in force
  stay.
- **No operator call picks the set in force.** The schedule alone decides what plays; the owner ruled that an operator
  never overrides it. **A save of the set in force takes over at once**: the save plays the chosen set again, under the
  lock the schedule's plays take.
- **Each set taken tells planet every running ban again** (see [A ban is told](antibot.md#a-ban-is-told)). A failed
  restatement fails the play, which is tried again at the next call or boot.
- **A save of `default` is refused while another set cannot judge over it.** `GetRules` answers every set as kept,
  one that cannot play too, so it can be mended.

## A watchdog turned off

**Every watchdog is built, and `<watchdog>.enabled` only decides whether its reading counts.** Off, the jury reads it
as `clear`. It keeps watching all the same: every try still reaches it, its histogram is fed, and its evidence is
saved. So a set that turns it on again reads at once, on full windows, and memory does not change with the switch.

## The machine, in the YAML

The YAML keeps what bounds memory and what shapes the evidence, which a live change would break:

- `evidence.saveInterval` and `retention` (also how long an unban's pardon lasts);
- every `trackWindow` and `sweepInterval`. Where a rule's window must fit inside a `trackWindow`, the sweep keeps the
  longer one;
- `metronome.stamina.slice` and `rotator.slot`: evidence is counted per slice or slot and saved with its length, and a
  section saved under another length is dropped on load;
- the prefix bits of `cohort` and `churner.relay`: a scope is indexed by its wider prefix when first seen, so a live
  change would split one network across two indexes.

`TestEveryAntibotKeyIsOneTheConfigReads` refuses a rule left in a YAML file: nothing would read it.
