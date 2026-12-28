# The bonuses (`internal/bonuses/`)

**The bonuses module grants what a box caught, a right answer, a level reached or a guest's first sign-in is worth.
Granting is the bonuses module's; holding and spending is planet's wallet** ([Charges](charges.md)). The boxes and the
quizzes are modules of their own ([The boxes](boxes-module.md), [The quizzes](quizzes-module.md)), so that a reward can
depend on the player's level.

- **It is downstream of planet and speaks only planet's, player's, the boxes' and the quizzes' language**, in their
  words: `cmd/api/modules_test.go` pins it, and that planet names no `bonuses`.
- **It knows no level, and never hears progression.** The gamemaster plays its rule sets and progression hears the
  gamemaster, so hearing progression would close a cycle. Progression calls it in its words instead (`KeepUnlocks`,
  `PayLevelUp` on its `InternalService`), from progression's subscribers to its own facts.
- **It has no stream.** `GetGrantRules` is a GET no cache keeps, read by the page at load and when the set in force
  changes: a `rules_changed` alone was not worth a stream a page.

## What it asks of planet, in planet's words

- **It pays through planet's `GrantCharges` (a box, a right answer, the sign-in refill) and `FillCharges` (a level
  reached).** It never asks what a hand holds: the draw ignores the hand, and the wallet keeps what fits. A player who
  kept every other kind full was once drawn the one kind left at every box, and farmed the kind it wanted.
- **A set must weigh 0 a kind its planet set of the same name turns off or makes unlimited**, or a box drawn that kind
  pays nothing. The bonuses module cannot see planet's switches, so the operator keeps the two sets in step.
- **A box's or an answer's grant id is its token's**, so planet pays a catch told twice once, and keeps the id 10
  minutes in memory. A retry never outlives a restart, and no table grows. The sign-in refill's id is kept for good.
- **The pay answers no hand**: the page reads the grant on planet's stream. An error is tried again by the bus.

## A box caught

- **What a box holds is drawn at the catch**, from the boxes' `BoxClaimed`: a kind by weight, whatever the hand holds,
  among the kinds the gates let.
- **A box may pay nothing**: a kind drawn into a full stack, or one planet's rules turn off, is kept none of. It still
  counts as a box caught for the missions and the titles.

## A right answer

**A right answer is paid the same way**, from the quizzes' `QuizAnswered`. A wrong answer pays nothing.

Boxes and correct answers draw spread clicks uniformly in multiples of `spread.step` through
`spread.maxPerBox`. The default outcomes are 2, 4, 6 and 8. The step must divide the maximum evenly.
The chance of drawing spread comes from the kind weights. Planet keeps as many as fit.

## A newcomer's welcome

**A newcomer's early box pays a spread, and its first quiz shields, whatever the gates.** A newcomer is a guest, and
spread and shields are rungs of the ladder: through the gates, its welcomes would pay nothing. Never a refill or a
bomb.

## A level reached

- **A level-up fills every eligible stack to its base limit in one call to `FillCharges`**, so planet tells the page
  one grant. Planet decides the size and leaves [extra storage](charges.md#permanent-storage) untouched.
- **The kinds the level unlocks come with the call.** The fill does not read the unlocks kept, which come in another
  call, in no order with this one.
- **The grant id is progression's, one per account and level**, kept for good by planet, so a call made again on any
  day fills nothing more.
- **`PayLevelUp` answers once planet answered**, and passes planet's error on with its code: a refusal for good stays
  one, and any other error makes progression call again.

## The gates

- **While a set's gates are on, a win is drawn only from the kinds open to everyone (`gates.open.*`) and the ones
  progression unlocked for the account.** Off, from every kind. A battle's set keeps them off: newcomers who come for a
  battle fight with every kind.
- **The gates decide only what is drawn.** A charge held stays usable whatever the level: planet checks no level.
- **A guest has nothing unlocked**, so it draws the open kinds alone.
- **A set with the gates on whose open kinds all weigh 0 is refused**: a guest's box could never be anything.
- **`KeepUnlocks` names the whole list, never one change**, and is kept only when its `decided_at` is after the one
  kept, under an advisory lock per account. So a call made twice, late or out of order changes nothing, and fewer kinds
  than before are fewer. A call with no `decided_at` is `InvalidArgument`.
- **A new kind on the ladder needs two changes**: its value in the `unlocked_kind` enum (a migration) and its switch in
  `gates.open`.
- **The kinds unlocked go with the player** when player forgets the account.

## Its rule sets

- **The bonuses module keeps rule sets of its own, named like planet's** and played by name by the gamemaster after
  planet's and the boxes' ([The gamemaster](gamemaster.md)).
- **Promo cites these values by path (`bonuses.<path>`)** in the cards it keeps ([Promo](promo.md)): renaming a path
  needs a migration of promo's stored cards.
- **The boxes' and the quizzes' old keys are `reserved` in `bonuses.v1.Rules`.** Sets from before still hold them, read
  no more.

## The sign-in refill

**Its subscriber keeps planet's group name, `planet-charges-players`**, so it goes on where planet left the stream, and
keeps planet's grant id, so a refill planet paid before the move is not paid again. See [A guest's first sign-in earns a
refill](sign-in-refill.md).
