# Coins (`internal/coins/`)

**A soft currency an account earns by playing and never buys.** "Coins" is a placeholder name: the module, the proto
package (`coins.v1`) and the page's one line (`coin.count`) are the places to rename. Only missions earn coins for now.
Coins are never reset at a season's end. **Euros never turn into coins**: no call of the shop, of Stripe or of any
module credits them; only missions done and the operator do.

```
internal/coins/internal/
  rates/                          Kind, Rate, Rates (RatesOf, Snapshot), ErrInvalidRates; the Store port; Seeded and
                                  MemoryStore (testing tag)
    postgres_rates_store/         the Store over coins.rates, one document
    usecases/save_rates_usecase/  audit_save_rates/
  wallets/                        AccountID, Wallet (Paid, Granted, Taken; Snapshot), MissionsDone, Entry, EntryID
                                  (MissionsEntryOf), Source, Operator; the Store port and its contract suite
    postgres_wallet_store/        the Store over coins.wallets, paid_goals and ledger, under a lock per account
    inmemory_wallet_store/        the same port in maps, behind the testing tag
    usecases/pay_missions_usecase/  adjust_coins_usecase/ (audit_adjust_coins/)  forget_wallet_usecase/
  coinsv1controller/              CoinService and AdminService (bags), the session interceptor, the caller
    get_balance_handler/balance_query/  get_coins_handler/coins_query/  get_rules_handler/rules_query/
    save_rules_handler/  adjust_coins_handler/ (GrantCoins and TakeCoins)
  subscribers/                    missions_done_subscriber/  player_forgotten_subscriber/  log_subscriber/
  migrations/                     rates (the default rates seeded), wallets (wallets, paid_goals, ledger)
```

## Where it sits

**Downstream of missions and player, and nobody hears or asks it** (`cmd/api/modules_test.go`). It hears
`missions.v1.MissionsDone` (group `coins-missions-done`) and `player.v1.PlayerForgotten` (`coins-forgotten`), and
tells no event. Later slices will command the module that owns each item bought (planet's wallet, progression,
flags), in that module's words, as the shop commands the flags.

**Its rates are one document the operator edits, not rule sets the gamemaster plays.** A battle cannot change what a
mission pays in coins. When the module was written, missions heard the gamemaster's days, and gamemaster → coins →
missions → gamemaster would have been a cycle. Missions hears no gamemaster since 2026-12-02, so the rates could become
rule sets the gamemaster plays.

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
shows them only to a signed-in player, as it does the level. Spending, in a later slice, will need a sign-in.

## The ledger

`coins.ledger(id, account_id, coins, source, at, operator_account, operator_client, reason)`: every credit and
debit, `coins` signed and never 0, `source` an enum (`missions`, `operator`). An entry of the missions has no operator
and an empty reason. `coins.wallets(account_id, balance >= 0)` is the balance, written in the transaction of its entry.

## Reads

- **`CoinService/GetBalance`** → `{balance, mission_rates}`, the caller's own, `Identified` behind the session
  interceptor; one `MissionRate{kind, coins, per}` per `missions.v1.MissionKind` but `UNSPECIFIED`
  (`balance_query.MissionRatesOf`, strict by name), for the page to show goal × coins ÷ per beside each mission. An
  account with no wallet answers 0. Its route is in `deploy/vps/caddy/Caddyfile`.
- **No stream**: the page adds a mission's coins when the missions stream says it was paid, and reads `GetBalance`
  again a moment later (the frontend's [Coins](../../frontend/docs/coins.md)). A page holds enough streams.

## The operator

- **`AdminService/GetCoins(account_id, limit)`** → the balance and the last entries, newest first (50, 500 at most).
- **`GrantCoins` and `TakeCoins(account_id, coins, reason, dry_run)`** → `{before, after}`: one entry with the operator
  the gate let in and its app (`cpctx.GetOperator`), and the reason, required. A take never goes below 0
  (`FailedPrecondition`). `dry_run` says the balance after and writes nothing. `audit_adjust_coins` logs each at Warn
  (`admin coins`, `admin coins refused`). Connector tools `coins_get_coins`, `coins_grant_coins`, `coins_take_coins`.

## Forgotten

`player.v1.PlayerForgotten` deletes the account's wallet, its goals paid and its ledger (`forget_wallet_usecase`).

## After the deploy

1. `missions_retell_missions_done`, dry run first, then for real: every account's totals reach the coins, which pay
   them (see [The first event](#the-first-event-back-pay)).
2. Spot-check a few accounts with `coins_get_coins` against `missions_get_mission_totals`.

## The plan (designed, not built)

The module is a second shop, paid in coins: it keeps the balance, the catalog and the purchases, and commands the
module that owns each item; a refusal refunds the coins.

- **V2, bonuses for coins**: a catalog document of its own; only the kinds progression unlocked; planet's
  `GrantCharges` answering what it granted.
- **V3, the streak shown on arrival**: the page only.
- **V4, a streak freeze**: held in progression, bought with coins.
- **V5, flag time**: credits held in the flags module ([Flag time held](flags.md#flag-time-held), built
  2026-12-02: `flags.v1.InternalService/GrantCredit`, used by the player as a payment `credit:<id>`, with a
  `source`); the coins' catalog item and its days-played gate wait for V2's purchase flow.
- **Later**: a coin mission of the day, euros to held items, a paid currency (never turned into coins).
