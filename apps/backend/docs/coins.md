# Coins (`internal/coins/`)

**A soft currency earned from missions and spent on bonuses, storage, streak freezes and flag time.** "Coins" is
a placeholder name: a rename touches the module, the proto package (`coins.v1`) and the page's `coin.*` lines.

- **Only missions done, a refund of a coin purchase and the operator credit coins.** Coins are never reset at a
  season's end.
- **Euros never turn into coins or bonuses**: no call of the shop, of Stripe or of any module credits coins. Coins buy
  bonuses, and that is not pay-to-win, because coins cannot be bought.

## Where it sits

- **Downstream of missions, player, planet, the bonuses, progression and the flags; nobody hears or asks the coins.**
  They sell what another module keeps, and ask that module in its words to hold it: charges and storage to planet's wallet
  (`GrantCharges`), freezes to progression (`GrantFreezes`), flag time to the flags module's credits (`GrantCredit`).
  The coins hold no item.
- **The rates, the offers and the flag time sale are one document the operator edits (`coins.v1.Rules`), not rule sets
  the gamemaster plays.** The coins ask progression, which hears the gamemaster, so a gamemaster that played the coins'
  sets would close a cycle. And no battle needs other prices: what a battle turns off, planet's wallet keeps none of,
  and the purchase is paid back.
- **Progression tells the coins nothing; the coins ask it** (the days played, the freezes). An arrow back would be a
  cycle.

## What a mission pays

- **A mission pays its goal times its kind's coin rate, `Rate{Coins, Per}`, floored; a rate of 0 coins pays XP
  alone.** Each `Per` divides 10, and tile goals come in steps of 10, so a goal pays exactly what the page shows.
- **Every kind of mission has a rate.** `TestEveryKindOfMissionHasOneCoinRate` loops `missions.v1.MissionKind`, so a
  new kind with no rate fails the tests.
- **Each `MissionsDone` pays the goals done past the ones already paid, at the rate now** (`Wallet.Paid`,
  `paid_goals`). XP is totals × rates computed at each read, so a rate change rewrites every account's XP; a balance
  must not. A kind at 0 still keeps its goals, so a rate raised later pays only what comes after.
- **Told twice or late, it pays nothing; lost, the next one repairs it.** The ledger entry is named by the account and
  its missions done in all, so an event told again names the same entry, which the ledger refuses.
- **The first `MissionsDone` of an account pays every mission done before it** (back-pay), at the rates then. The event
  carries totals only, so without back-pay a new player's first mission could not be told from a veteran's history.
- **A guest earns coins as it finishes missions; spending needs a sign-in.** The wallet is the account's, so a guest
  that links keeps them.

## Flag time for coins

**A week of a sold flag's time, bought with coins and held by the flags module as a credit** ([Flag time
held](flags.md#flag-time-held)). Prestige, not power: what is bought is flag time, as euros buy it, never a charge or a
click.

- **A days-played gate (`days_played`, 7 by default)**: an account buys flag time only once progression counted that
  many days played. It keeps an account made for a day, or an alt the operator fed coins, from buying a flag. On
  2026-12-02, 4% of the accounts had played 7 days or more. The coins ask progression at each purchase and each
  `GetBalance`, and keep no copy.
- **Its prices are 3.5 times the bonuses' formula, 7 days of play per euro**: flag time is the game's prestige ("one
  week of playing = 1€", the owner).
- **Production sells only the week for coins; the month and the year only in euros.** The euros' cut by the length is
  a reason to pay up front, which coins are not. At the year's price by the day, a player who finishes every mission
  would hold a flag forever after about 200 days of saving.
- **A table of its own, not the bonus purchases'**: a flag time purchase has a period and no quantity (no polymorphic
  rows). It uses the same saga, debit, refund and request id as a bonus purchase.

## The shop: bonuses for coins

### The offers

- **Only the kinds of charge the buyer unlocked are sold.** The coins ask the bonuses `GetUnlockedKinds` (the kinds
  open to all and the ones progression unlocked for the account), whatever `gates.on`, and know no level. A battle
  that turns the gates off does not open the shop: the gates decide what a box holds, not what is sold. A streak
  freeze needs no level.
- **Prices come from days of play per euro, never shown to players**:
  `price = coins a player earns in a day × days of play per euro × the pack's worth in euros`. A player earns about 48
  coins a day (measured at the default rates, about 1.8 missions done each), and 2 days of play buy a euro. The pack's
  worth depends on how often a box draws the kind and how high the ladder puts it. The shop sets quantities separately
  from random rewards. For example, 25 coins buy four spread clicks even after box and quiz drops double. A freeze
  costs two days of play for one day kept, which the streak's XP and titles reward for weeks.
- **The operator tunes the prices; a change applies to the purchases after it.**

### Permanent storage

The shop supports three [storage levels](charges.md#permanent-storage) per unlocked kind except Rally.
Each price below buys one level. A dash means the initial shop has no offer for that level.

| Bonus | Level 1 (coins) | Level 2 | Level 3 |
|---|---:|---:|---:|
| Shields | 150 | 300 | 600 |
| Spread clicks | 300 | 600 | — |
| Enclose clicks, trap, mine | 300 | — | — |
| Bomb, virus | 1,200 | — | — |
| Refill | 1,500 | — | — |

The operator may add, reprice or withdraw offers. The account keeps its purchased levels. Planet's active rules
determine the extra space each level provides, including during battles. Buying a level grants no charges and
leaves the reward for gaining a player level unchanged.

The wallet lock covers checking the highest delivered level for this account and kind and taking the price.
Only the next level can be bought. A pending purchase blocks another upgrade of that kind across tabs until
delivery or refund. Each kind progresses independently.

For storage, the purchase's `quantity` and the grant's `amount` name the target level. Planet records that level
as `kept` on success or zero on refusal and repeats that answer for the same purchase ID. This makes the price
independent of how many extra slots a rule set grants. A refusal refunds the full price and allows a new attempt.

### A purchase

**`Buy{request_id, offer}` is a saga: debit, then grant, then pay back what was not kept.**

1. **The debit and the fact in one transaction**, under the wallet's advisory lock, so two buys never spend one coin
   twice. The purchase row is kept and `OfferBought` recorded in the outbox.
2. **The coins' own subscriber asks the item's keeper**, under the purchase's id: planet keeps what fits the stack,
   progression keeps all the freezes or none. Both answer the same when asked again.
3. **What the keeper did not keep is paid back**, `price − floor(price × kept / quantity)`, rounded up for the buyer,
   in one transaction under the wallet's lock. A refusal for good keeps none and pays all back.

- **Why an outbox and a subscriber, not a call in the request**: it is the repo's rule for a module that makes another
  change its state ([a call](composite-layer.md#asking-another-module-to-change-something-a-call)). The outbox row and
  the pending fact are the to-do list, and the purchase row is the saga's state. A crash at any step makes the call
  again, and the keeper answers the same; a fact told twice finds the purchase delivered and pays nothing back twice.
- **The purchase id is the server's**, a hash of the buyer and the page's `request_id`: a page cannot name another
  account's purchase, nor a grant id another module uses. A request sent again buys nothing more; the same request id
  for another offer is refused. The debit and the refund are named by the purchase, and the ledger refuses an id twice.
- **A refused buy takes nothing**: `FailedPrecondition` for a price changed since the page read it, a locked kind,
  a storage level out of sequence or pending, or too few coins.
- **Not built yet: a delivery the bus buries.** A fact the subscriber fails for about four minutes goes to
  `events:dead`, and the purchase stays paid, not delivered. The operator sees `PURCHASE_STATE_PAID` in `GetCoins` and
  pays it back with `GrantCoins`.

## Reads and the operator

- **No stream**: the page adds a mission's coins when the missions stream says it was paid, and reads `GetBalance`
  again a moment later. A page holds enough streams.
- **`GrantCoins` and `TakeCoins` need a reason, and are kept with the operator in the ledger**; a take never goes
  below 0.

## Not built yet

- A coin mission of the day.
- Euros to held items (a freeze sold in euros is a grant of source `euros`).
- A paid currency, never turned into coins.
