# Coins (`internal/coins/`)

**A soft currency an account earns by playing and never buys, and spends on bonuses.** "Coins" is a placeholder name:
the module, the proto package (`coins.v1`) and the page's lines (`coin.*`) are the places to rename. Only missions earn
coins for now. Coins are never reset at a season's end. **Euros never turn into coins or bonuses**: no call of the
shop, of Stripe or of any module credits them; only missions done, a refund and the operator do. Coins buy bonuses, and
that is not pay-to-win, because coins cannot be bought.

```
internal/coins/internal/
  rates/                          Kind, Rate, Rates (RatesOf, Snapshot), ErrInvalidRates; the Store port; Seeded and
                                  MemoryStore (testing tag)
    postgres_rates_store/         the Store over coins.rules' missions half
  offers/                         Kind (planet's words), Offer, Offers (OffersOf, Snapshot, Sold), ErrInvalidOffers,
                                  ErrNotOnSale, ErrLocked; Shelf (the offers and the Unlocks port); the Store port;
                                  Seeded, MemoryStore and FixedUnlocks (testing tag)
    postgres_offers_store/        the Store over coins.rules' bonuses half
    rpc_bonuses_unlocks/          Unlocks over bonuses.v1.InternalService/GetUnlockedKinds
  rules/save_rules_usecase/       the rates and the offers saved in one transaction; audit_save_rules/
  wallets/                        AccountID, Wallet (Paid, Granted, Taken, Spent, Refunded; Snapshot), MissionsDone,
                                  Entry, EntryID (MissionsEntryOf), Source, Operator; the Store port and its contract
                                  suite
    postgres_wallet_store/        the Store over coins.wallets, paid_goals and ledger, under a lock per account
    inmemory_wallet_store/        the same port in maps, behind the testing tag
    usecases/pay_missions_usecase/  adjust_coins_usecase/ (audit_adjust_coins/)  forget_wallet_usecase/
  flagtime/                       Period (the flags' words), Offer, Sale (SaleOf, Snapshot, Sold), ErrInvalidSale,
                                  ErrNotOnSale, ErrTooNew; Shelf (the sale and the Played port); ID (IDOf), Purchase
                                  (Bought, Again, Held, Refused, Told; Snapshot), Credit and the Credits port,
                                  ErrRefused; Store, SaleStore; MemoryStore, FixedSale, Seeded (testing tag)
    postgres_purchase_store/      the Store over coins.flag_time_purchases
    postgres_sale_store/          the SaleStore over coins.rules' flagTime half
    rpc_flags_credits/            Credits over flags.v1.InternalService/GrantCredit (coins:<purchase id>)
    rpc_progression_days/         Played over progression.v1.InternalService/GetDaysPlayed
    usecases/buy_flag_time_usecase/  deliver_flag_time_usecase/  forget_flag_time_usecase/
  purchases/                      RequestID, ID (IDOf), Purchase (Bought, Again, Delivered, Told; Snapshot), Grant and
                                  the Planet port, ErrRefused; the Store port and its contract suite; MemoryStore
    postgres_purchase_store/      the Store over coins.purchases
    rpc_planet_grants/            Planet over planet.v1.InternalService/GrantCharges, lasting
    usecases/buy_bonus_usecase/  deliver_purchase_usecase/  forget_purchases_usecase/
  coinsv1controller/              CoinService and AdminService (bags), the session interceptor, the caller
    get_balance_handler/balance_query/  get_offers_handler/offers_query/  buy_bonus_handler/
    buy_flag_time_handler/  get_coins_handler/coins_query/  get_rules_handler/rules_query/  save_rules_handler/
    adjust_coins_handler/ (GrantCoins and TakeCoins)
  subscribers/                    missions_done_subscriber/  player_forgotten_subscriber/  bonus_bought_subscriber/
                                  flag_time_bought_subscriber/  log_subscriber/
  migrations/                     rates (the default rates seeded), wallets (wallets, paid_goals, ledger), rules (the
                                  table renamed, the offers seeded), purchases (purchases, the outbox), flag_time
                                  (flag_time_purchases, the sale seeded)
```

## Where it sits

**Downstream of missions, player, planet, the bonuses, progression and the flags, and nobody hears or asks it**
(`cmd/api/modules_test.go`). It hears `missions.v1.MissionsDone` (group `coins-missions-done`),
`player.v1.PlayerForgotten` (`coins-forgotten` for the wallet, `coins-purchases-forgotten` for the purchases,
`coins-flag-time-forgotten` for the flag time bought) and its own `coins.v1.OfferBought` (`coins-offers-bought`) and
`FlagTimeBought` (`coins-flag-time-bought`). It asks the bonuses what a buyer unlocked (`GetUnlockedKinds`) and
progression the days an account played (`progression.v1.InternalService/GetDaysPlayed`), and hands what it sells to the
module that keeps it, in that module's words, as the shop asks the flags: charges to planet's wallet (`GrantCharges`),
streak freezes to progression (`progression.v1.InternalService/GrantFreezes`), flag time to the flags module's credits
(`GrantCredit`). It holds no item. The unlock check could ask progression now; it stays with the bonuses, which
progression already tells.

**Its rates and its offers are one document the operator edits, not rule sets the gamemaster plays** (decided
2026-12-02, V2). The coins speak progression, which hears the gamemaster, so a gamemaster that played the coins' sets
would close gamemaster → coins → progression → gamemaster (`TestTheModulesDependOnEachOtherWithNoCycle`). And no battle
needs other prices: what a battle turns off (a bomb while `charges.bomb.off`) planet's wallet keeps none of, and the
purchase is paid back.

## What a mission pays

**A mission pays its goal times its kind's coin rate**, `Rate{Coins, Per}`: coins for every `Per` units of the goal,
floored, never a float. A rate of 0 coins is a kind that pays XP alone. So a kind pays XP, coins or both, with no new
draw: the XP rates are progression's ([What a mission pays](levels.md#what-a-mission-pays)), the coin rates are
these.

| Kind             | Coins per goal unit | A goal drawn | Coins     |
| ---------------- | ------------------- | ------------ | --------- |
| `take_for`       | 1 per 10            | 120 to 240   | 12 to 24  |
| `take_from`      | 1 per 5             | 80 to 160    | 16 to 32  |
| `take_in`        | 0 (XP alone)        | 300 to 600   | 0         |
| `take_from_in`   | 3 per 5             | 40 to 80     | 24 to 48  |
| `catch_boxes`    | 10                  | 3 to 6       | 30 to 60  |
| `answer_quizzes` | 15                  | 2 to 4       | 30 to 60  |
| `bomb_in`        | 25                  | 1 or 2       | 25 or 50  |
| `shield_tiles`   | 20                  | 1 to 3       | 20 to 60  |
| `fortify_tiles`  | 1                   | 20 to 60     | 20 to 60  |

A full day (three tile missions and one or two feats) pays about 100 coins: about 42 from the tiles, about 40 a feat.
Each `Per` divides 10, and missions draws tile goals in steps of 10, so a goal pays exactly what the page shows.

- **`coins.v1.Rules` is the document** (`missions`: one `CoinRate` per kind, a field named as the kind).
  `rates.RatesOf` reads every field of `MissionCoins` as the kind of its name, and refuses a kind left out or a `per`
  of 0, each named (`missions.bomb_in.per is 0`). `TestEveryKindOfMissionHasOneCoinRate` loops
  `missions.v1.MissionKind`, so a new kind of mission with no field fails the tests, and the wallet store's contract
  saves every field's kind, so a kind missing from the `mission_kind` enum fails too.
- **A change applies to the missions done after it**: see the delta rule below. The operator's `GetRules` and
  `SaveRules` (`coins_get_rules`, `coins_save_rules`), logged at Warn by `audit_save_rates`; the backoffice's Coin rules
  page.

## Paid by the change, never by the totals

**Each `MissionsDone` pays the goals done past the ones already paid, at the rate now** (`Wallet.Paid`). XP is totals
× rates, computed again at each read, so a rate change rewrites every account's XP; a balance must not. So the wallet
keeps, per account and kind, the goals it paid (`paid_goals`), and each event credits (goals told − goals paid) ×
the kind's rate, then keeps the goals told.

- **Told twice or late, it pays nothing**: a kind's goals at or below the ones paid are skipped. **Lost, the next one
  repairs it**: it carries the totals.
- **One transaction per event** (`pay_missions_usecase`): the rates read, the wallet read under a lock per account
  (`pg_advisory_xact_lock`, which holds for an account with no row yet), the wallet and its goals written, and one
  ledger entry. A kind whose rate is 0 still keeps its goals, so a rate raised later pays only what comes after.
- **The entry is named by the account and the missions done in all** (`MissionsEntryOf`, a SHA-1 uuid): an event told
  again names the same entry, and the ledger refuses it (`ErrEntryKept`), which writes nothing and is no error.
- **A kind the rates do not name is refused** (`ErrUnknownKind`), and a kind number this build does not know is refused
  by the subscriber: the event is tried again, then buried.

## The first event: back-pay

**The first `MissionsDone` heard for an account pays every mission done before it**, at the rates when it is heard.
`MissionsDone` carries totals only: with no back-pay, the first event of a new player could not be told apart from a
veteran's history, and each new player would lose its first mission's coins. A new group reads the stream from its
start (`cpredis.Subscribe`, up to `redis.maxLen` events), and `missions_retell_missions_done` tells every account's
totals, so after the deploy every account holds its missions done × today's rates, once.

## Guests

**A guest earns coins as it earns missions done**: missions tells a guest's totals too, and the wallet is the
account's, so a guest that links keeps them, as its XP counts once it links ([Guests](levels.md#guests)). The page
shows them only to a signed-in player, as it does the level. Spending needs a sign-in: a guest's `Buy` is `PermissionDenied`.

## The ledger

`coins.ledger(id, account_id, coins, source, at, operator_account, operator_client, reason)`: every credit and
debit, `coins` signed and never 0, `source` an enum (`missions`, `operator`, `purchase`, `refund`). An entry of the
missions or of a purchase has no operator and an empty reason. A purchase's debit is named by the purchase's id; its
refund by a SHA-1 of it. `coins.wallets(account_id, balance >= 0)` is the balance, written in the transaction of its
entry.

## Flag time for coins

**V5, built 2026-12-02: a week, a month or a year of a sold flag's time, bought with coins and held by the flags
module** as a credit its player uses later on a flag ([Flag time held](flags.md#flag-time-held)). The coins never hold
flag time: they sell it and ask the flags module, in its words, to hold it, as they ask planet for the charges.

- **The sale is the third half of the document** (`coins.v1.Rules.flag_time`, `FlagTimeSale{days_played, offers}`, kept
  under `coins.rules`' key `flagTime`): one `FlagTimeOffer{period, price}` per period, in the page's order.
  `flagtime.SaleOf` refuses a period that does not read, a price of 0 and a period sold twice, each named; `SaveRules`
  saves it with the rates and the bonuses in one transaction.
- **The days-played gate** (`days_played`, a knob of the document, 7 by default): an account buys flag time once
  progression counted that many days played, a UTC day with a take ([The days played](progression.md#the-days-played)).
  **The coins ask progression** at each purchase and each `GetBalance` (`progression.v1.InternalService/GetDaysPlayed`,
  `rpc_progression_days`), and keep no copy: a veteran's whole history counts from the deploy. Progression tells the
  coins nothing, since the coins ask it for the streak freezes too: an arrow back would be a cycle.
- **Why 7** (for the owner's review): on 2026-12-02, of 3,541 accounts in `progression.stats`, 152 had played 7 days or
  more (4 %), 56 had played 14 or more. It keeps an account made for a day, or an alt fed coins by the operator, from
  buying a flag; the prices keep the rest.
- **The prices are 3.5 times the bonuses' formula** (the owner, 2026-12-03: flag time is the game's prestige, "one
  week of playing = 1€"): 7 days of play per euro at 48 coins a day, so the week (€4) 1,344, the month (€10) 3,360, the
  year (€60) 20,160. A player who finishes a mission a day earns a week in about 28 days, one who finishes every
  mission (about 100 a day) in about 13. The 48 is measured at the V1 rates, which the operator put back on 2026-12-03
  after a save of lower rates on 2026-12-02. The migration `…_flag_time` seeds them; `coins_save_rules` changes them.
- **Only the week is sold for coins** (the owner, 2026-12-04; the operator's save that day, the seed keeps the
  three): the euros' cut by the length is a reason to pay up front, which coins are not. At the year's 55 coins a day, a
  player who finishes every mission (about 100 a day) held a flag forever after about 200 days of saving. At the week's
  192 a day, the same player holds one about half the time. The month and the year stay on sale in euros.
- **`CoinService/BuyFlagTime{request_id, period, price}`** → `{balance}` (`Identified`, a guest `PermissionDenied`), the
  bonus purchase's saga with its own item: the debit, the purchase (`coins.flag_time_purchases`) and
  `coins.v1.FlagTimeBought` in one transaction under the wallet's lock (`buy_flag_time_usecase`); the coins' own
  subscriber (`coins-flag-time-bought`, `deliver_flag_time_usecase`) asks the flags module
  `GrantCredit(credit_id: "coins:<purchase id>", source: COINS)`; held, the purchase is delivered; refused for good
  (`InvalidArgument`, `AlreadyExists`, `FailedPrecondition`), its price is paid back in full, once. A request sent
  again buys nothing more; the purchase id is `flagtime.IDOf`, in a space of its own, never a bonus purchase's.
  `FailedPrecondition` for an offer not on sale at that price, too few days played (`ErrTooNew`) or too few coins.
- **Its own table, not the bonuses'**: a flag time purchase has a period and no quantity or kept, so it is its own row
  (no polymorphic rows); the saga, the wallet's debit and refund and the request id are the
  bonuses' own.
- **Reads**: `GetOffers.flag_time`, the sale, the same for everyone; `GetBalance.days_played`; the operator's
  `GetCoins.flag_time_purchases`. `PlayerForgotten` forgets the account's flag time purchases
  (`coins-flag-time-forgotten`).
- **Prestige, not power**: what is bought is flag time, as euros buy it; no charge, no click.

## The shop: bonuses for coins

**A second shop, paid in coins.** The coins module keeps the balance, the offers and the purchases, and asks planet's
wallet for the charges in planet's words. It never holds a charge: the rule of the cut stays "granting is not holding"
([Charges](charges.md)).

### The offers

**`coins.v1.Rules.offers`**, in the same document as the rates: a list of `Offer{oneof item, price}`, in the order the
shop shows them. An item is `charges{kind, quantity}`, the kind in planet's words (`planet.v1.BonusKind`), or
`streak_freezes{quantity}`; V5 adds flag time as a third case. In the domain an offer is `offers.Offer{Item, Quantity,
Price}`, the item a kind of charge or `streak_freeze`. `offers.OffersOf` refuses an offer of no item, a kind planet does
not name, a quantity or a price of 0, and two offers of one item and quantity, each named
(`offers[3] sells 2 mine again`). Until 2026-12-02 the list was `bonuses` (field 2, reserved), charges alone; the
migration `…_offers` moved it to `offers` and added a freeze. An empty list sells nothing. `SaveRules` saves the rates and the offers in one
transaction (`save_rules_usecase`), each half into its own key of `coins.rules` (`jsonb_set`), so a reader of one half
never sees the other's change.

**A streak freeze needs no level.** Progression refuses one past the most freezes an account holds
(`streak.freezesHeld`, 2), and the purchase is paid back.

**Only the kinds of charge the buyer unlocked are sold**: progression keeps the ladder and tells the bonuses each account's
unlocks (`KeepUnlocks`); the bonuses answer `bonuses.v1.InternalService/GetUnlockedKinds(account_id)` with the kinds
the set in force opens to everyone (`gates.open`: the refill) and the ones progression unlocked for the account,
whatever `gates.on` (`Rules.Available`). The coins refuse any other kind (`offers.ErrLocked`) and know no level. A
battle that turns the gates off does not open the shop: the gates decide what a box is drawn as, not what is sold. The
page reads the ladder and the level from progression's `GetLevel` itself, and shows a locked kind as locked.

### The starting prices (for the owner's review)

**Prices come from "days of play per euro", never shown to players.** The formula:

```
price = coins a player earns in a day × days of play per euro × the pack's worth in euros
```

- **Coins a day: 48.** Measured with `missions_get_mission_totals` over 2026-11-25 to 2026-12-01 at the V1 rates: each
  day, the sum over kinds of missions done × the average goal drawn × the kind's rate, divided by the accounts that
  finished a mission that day. 41 to 53 a day, 48 on average; about 1.8 missions done each. A player who does every
  mission (the "full day" above) earns about 100.
- **Days of play per euro: 2** (Claude's proposal), so €1 is about 96 coins. A week of flag time (€4) would cost
  8 days of play when V5 sells it for coins.
- **A pack is what one box holds at most** (the bonuses' `maxPerBox`): a bought pack is a box the player chose.
- **Its worth in three tiers**, by how often a box draws the kind (the bonuses' `default` weights) and how far the
  ladder puts it:

| Tier | Worth | Price | Kinds, pack | Box weight | Unlocked at |
| ---- | ----- | ----- | ----------- | ---------- | ----------- |
| 1 | €0.25, half a day | 25 | refill 1, spread clicks 4, shields 20 | 5, 3, 4 of 17.5 | open, 2, 3 |
| 2 | €0.50, a day | 50 | enclose clicks 3, bomb 1 | 2, 1 | 5, 7 |
| 3 | €1, two days | 100 | virus 1, mine 2, trap 2, rally 1 | 0.5 to 1 | 10 to 17 |

**A streak freeze: 100, €1, two days of play.** It keeps a streak through a missed day, which the streak's XP and its
titles reward for weeks, and an account holds 2 at most; two days of play for one day kept off is the same tier as
the rarest charges. The migration `…_offers` adds it.

The migration `…_rules` seeds these. The owner tunes them on the backoffice's Coin rules page; a change applies to the
purchases after it.

### A purchase

**`CoinService/Buy{request_id, offer}`** → `{balance}`, the caller's, behind the session
interceptor (`Identified`: it writes only the caller's own state). A guest is `PermissionDenied`: spending needs a
sign-in.

1. **The debit and the fact, in one transaction** (`buy_usecase`): the wallet read under its lock per account
   (`pg_advisory_xact_lock`), so two buys at once never spend one coin twice: the balance is checked inside the debit
   (`Wallet.Spent`, `ErrTooFew`). The purchase is kept (`coins.purchases`, `delivered` false) and
   `coins.v1.OfferBought` recorded in the coins' outbox (`cpoutbox`, relayed every second by `coins-outbox`).
2. **The grant, from the coins' own subscriber** (`coins-offers-bought`, `deliver_purchase_usecase`), to the item's
   keeper (`purchases.Keepers`), under the purchase's id: a charge to planet's `GrantCharges` (`lasting`), which keeps
   what fits the stack and answers `kept`, the same when asked again ([Charges](charges.md)); a freeze to progression's
   `InternalService/GrantFreezes` (source `coins`), which keeps all or none, none past the most freezes held, and
   answers a grant it gave as given ([Progression](progression.md)).
3. **What the keeper did not keep is paid back** (`Purchase.Delivered`): `price − floor(price × kept / quantity)`,
   rounded up for the buyer, as a `refund` entry, and the purchase marked delivered with its `kept` and `refunded`, in
   one transaction under the wallet's lock. A full stack, a kind planet's rules turn off, the most freezes held, or a
   refusal for good
   (`InvalidArgument`, `FailedPrecondition`: `purchases.ErrRefused`) keeps none and pays all back.

**Why an outbox and a subscriber, not a call in the request**: it is the repo's rule for a module that makes another
change its state ([Asking another module to change something: a
call](composite-layer.md#asking-another-module-to-change-something-a-call)). The outbox row and the pending fact are
the purchase's to-do list, and the purchase row is the saga's state (paid, then delivered). A crash between the debit
and the call leaves the outbox row or the pending fact, and the call is made again; a crash between the call and the
refund makes the call again, and planet answers the same `kept`; a fact told twice finds the purchase delivered
(`ErrDelivered`) and pays nothing back twice. Any other error is no answer: the fact is tried again.

**Idempotent at every step**:
- **A request sent again buys nothing more**: the purchase is named by the buyer and the page's `request_id`
  (`purchases.IDOf`, a SHA-1), found under the wallet's lock, and answered with the balance. The same id for another
  offer is `FailedPrecondition` (`ErrAnother`). The page makes one `request_id` per tap and sends it again on a retry.
- **The name is the server's**: a page picks the request id, never the purchase id, so it cannot name another account's
  purchase, nor a grant id another module uses at planet.
- **The debit and the refund are named by the purchase**, and the ledger refuses an id twice.

**A refusal takes nothing**: `FailedPrecondition` for an offer not on sale at the price the page showed
(`ErrNotOnSale`: a price changed since the page read it), a locked kind (`ErrLocked`) or too few coins (`ErrTooFew`).

**The charges reach the page on planet's stream** (`charges_granted`), about a second after the answer, and a full
stack is told with 0 kept, as a box's. The refund reaches the balance at the page's next `GetBalance` read.

**Not built yet**: a fact the subscriber fails for about four minutes (`redis.maxDeliveries`) is buried in
`events:dead`, and the purchase stays paid, not delivered (see [How long a fact is
tried](composite-layer.md#how-long-a-fact-is-tried)). Planet runs in the same process, so this needs postgres or the
internal listener down that long. The operator sees it in `GetCoins` (`PURCHASE_STATE_PAID`) and pays it back with
`GrantCoins`.

### The page's reads

- **`CoinService/GetOffers`** → every offer on sale, the same for everyone; no session (the page shows it to the
  signed-in player alone). The page reads it when the shop opens ([the frontend's Coins](../../frontend/docs/coins.md)).

## Reads

- **`CoinService/GetBalance`** → `{balance, mission_rates}`, the caller's own, `Identified` behind the session
  interceptor; one `MissionRate{kind, coins, per}` per `missions.v1.MissionKind` but `UNSPECIFIED`
  (`balance_query.MissionRatesOf`, strict by name), for the page to show goal × coins ÷ per beside each mission. An
  account with no wallet answers 0. Its route is in `deploy/vps/caddy/Caddyfile`.
- **No stream**: the page adds a mission's coins when the missions stream says it was paid, and reads `GetBalance`
  again a moment later (the frontend's [Coins](../../frontend/docs/coins.md)). A page holds enough streams.

## The operator

- **`AdminService/GetCoins(account_id, limit)`** → the balance, the last entries, newest first (50, 500 at most),
  and as many last purchases (`Purchase{id, kind, quantity, price, bought_at, state, kept, refunded}`, the id its
  debit's). The backoffice's player page shows it (the Coins tool), and Claude as `coins_get_coins`.
- **`GrantCoins` and `TakeCoins(account_id, coins, reason, dry_run)`** → `{before, after}`: one entry with the operator
  the gate let in and its app (`cpctx.GetOperator`), and the reason, required. A take never goes below 0
  (`FailedPrecondition`). `dry_run` says the balance after and writes nothing. `audit_adjust_coins` logs each at Warn
  (`admin coins`, `admin coins refused`). Connector tools `coins_get_coins`, `coins_grant_coins`, `coins_take_coins`.

## Forgotten

`player.v1.PlayerForgotten` deletes the account's wallet, its goals paid and its ledger (`forget_wallet_usecase`), and
its purchases (`forget_purchases_usecase`). A purchase told after its account was forgotten is granted by planet and
then dropped (`ErrNoPurchase`).

## After the deploy

V1's (2026-12-01):

1. `missions_retell_missions_done`, dry run first, then for real: every account's totals reach the coins, which pay
   them (see [The first event](#the-first-event-back-pay)).
2. Spot-check a few accounts with `coins_get_coins` against `missions_get_mission_totals`.

V2's (the shop): nothing to run. The migration renames `coins.rates` to `coins.rules` and seeds the offers above;
`coins_get_rules` shows them.

## The plan

The module is a second shop, paid in coins: it keeps the balance, the catalog and the purchases, and commands the
module that owns each item; a refusal refunds the coins.

- **V2, bonuses for coins**: built 2026-12-02, see [The shop](#the-shop-bonuses-for-coins).
- **V3, the streak shown on arrival**: the page only.
- **V4, a streak freeze**: held in progression, bought with coins.
- **V5, flag time**: credits held in the flags module ([Flag time held](flags.md#flag-time-held)), sold for coins
  ([Flag time for coins](#flag-time-for-coins)), built 2026-12-02.
- **Later**: a coin mission of the day, euros to held items, a paid currency (never turned into coins).
