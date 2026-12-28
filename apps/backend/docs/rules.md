# Rules: planet's rule sets

**Every game rule is kept in postgres, in rule sets edited from the backoffice, not in the config.** A game rule is
what a player feels: a bank's refill, a stack's size, a bomb's radius. In the YAML, a change was a deploy and a
restart. The machinery (`cprules`) is shared with the antibot, the boxes, the bonuses, the quizzes and the missions;
each keeps its own sets, and planet's hold planet's words only. Which set plays is the gamemaster's schedule (see [The
gamemaster](gamemaster.md)). What each value does is in the proto and in each knob's doc.

## A rule set

- **`default` holds every value; every other set holds only what it changes, and plays default's for the rest** (the
  user, 2026-10-31). When each set held every value, a change to `default` reached no other set, and each new rule took
  a migration into every set. Every value of `planet.v1.Rules` is `optional`, so a set can hold a zero or a `false` of
  its own; nothing falls back in Go or in SQL.
- **A set plays default's values with its own written over them, value by value** (`cpproto.Overlay`). A list, a
  `Duration` and a message of lists only are one value each: a set that holds `toll` holds every step, and `toll: {}` is
  no toll.
- **What a set plays is checked whole** (`Snapshot.Restore`), with every reason named by its path. A value neither the
  set nor `default` holds reads as zero, which its check refuses.
- **Each part is read by the package that plays it; `cprules` names none of them.** A concept that reads the rules adds
  its field to `planet.v1.Rules`, its part, and one line in `parts.All()`.
- **A part may refuse a value in `default` alone**: `arena.on`, which every battle would play.

## Where it is kept

- **One row per set, the values it holds as one `jsonb` document** that protojson writes from `planet.v1.Rules`: a key
  present is a value the set holds. About forty values and a list would be forty columns and a child table, and the
  proto message is already the wire's, so the store, the RPC and the page read one shape. A key the proto no longer has
  is ignored on read.
- **The store answers sets, never snapshots** (the user's rule, 2026-10-26): a kept set that cannot play is an error
  with every reason.
- **A rule added later needs a migration that writes its value into `default`** (`jsonb_set`). Without one, `default`
  reads it as zero; where zero cannot play, no set restores and the next boot is refused.
- **No rule stays in the YAML**: `TestEveryPlanetKeyIsOneTheConfigReads` refuses a YAML key no config reads, since a
  rule left in a file would be read by nothing. The config keeps the machine: addresses, storage, secrets.

## The rules in force

- **Planet holds the set it plays in one atomic pointer (`cprules.InForce`), and each reader reads its part at each
  use**, not when it is built, so a set taken applies from the next use.
- **A set plays when something changes, never on a timer**: at boot, after each save, and at each `PlayRuleSet` of the
  schedule. The latest decision wins (`decided_at`), so a call made again changes nothing. A failed read, or a kept set
  that cannot play, keeps the rules in force. A hand edit in SQL takes effect at the next play or boot.
- **A set taking over tells every planet stream `rules_changed`**, and the page reads `GetBudget` and `GetChargeRules`
  again, so an open tab shows the new values with no reload. That is why no cache keeps `GetChargeRules`.

## What changes for what is already there

A value read where it is used applies from the next use. A value that carries state has a rule of its own:

- **A bucket's rate and size**: the limiter refills each bucket at the old policy up to the switch, then plays the new
  one. A smaller burst cuts every bank to it; a bigger one is earned, not handed over.
- **Charges held above a smaller stack are kept**: a grant never takes from a stack.
- **Purchased [storage levels](charges.md#permanent-storage) follow the active set.** Changing a base size or a
  level's percentage changes the limit immediately, including for previous buyers. A battle can suspend the effect
  for one kind by overriding all three percentages with zero.
- **Shields on a tile above a smaller `perTile` stay**: a placement is refused, and a fortify adds none, until the tile
  is under it.
- **A box due later than a new, shorter wait** (the boxes' sets) is brought in at the next sweep. A box or a quiz
  banner in flight keeps the expiry it was given.

## A frozen map

- **`frozen` is a rule like any other, and the schedule plays it**, so no operator call freezes the map at once. Over
  the break between two seasons it is a plain entry (see [the procedure](gamemaster.md#a-freeze-over-the-break-between-two-seasons)).
- **A frozen planet refuses every play before it spends a click or a charge** (`FrozenRefusal`), and no virus spreads.
  A mine a take set off before the freeze still goes off. The map still loads and streams; tile cards, the board, a
  pledge and the operator's tools go on.
- **The page learns it from planet, the module that refuses**: `GetBudget.frozen` (only `GetBudget` sets it), read again
  on `rules_changed`.
- **The boxes and the quizzes refuse their own calls** while their own set is frozen, or while planet's `GetFreeze`
  answers frozen. A box offered while planet alone is frozen is refused when taken, and lapses.
- **[Clashes](clashes.md) follow planet's freeze automatically.** A freeze blocks new play and cancels waiting
  and playing clashes. The server releases their bets and finishes any transfer already underway.

## The operator

- **`SaveRuleSet` replaces every value the set holds, and has no dry run.** A set that cannot play is refused with
  every reason.
- **A save of `default` is refused while another set cannot play over it**, each one named with its reasons, so a
  battle's set never fails when the schedule picks it.
- **A save of the set in force takes over at once** (2026-10-28): the save plays the set chosen last again. A save of
  another set plays when the schedule picks it.
