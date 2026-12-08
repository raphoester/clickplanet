# Coins

The game's money, from the backend's `coins` module (`coins.v1.CoinService`). Each mission paid pays its coins beside its
XP, and the shop spends them on charges and streak freezes. **The page computes no balance**: it draws what `GetBalance` answers,
adds a mission's coins and takes a purchase's price off for the moment the server takes to say its own number.

Coins are never bought with money: the page has no "get more coins" door, and no line says what a coin is worth, how a
price is set, or anything of euros or days of play.

"Coins" is a name the owner may change. The word is in one line, `coin.count` ("12 coins"), and the picture is one
component, `CoinIcon` (`app/coins/Coins.tsx`), a flat gold disc on the ink outline: a rename changes one line in each
language.

## Where it shows

- **The dock**: `CoinBalance`, a chip with the balance and the coin, at the end of the level's line (the dock's
  `footer`, after `LevelLine`, see [The level](level.md)), on the phone and the desktop alike. The player's own
  status lives there, so it is seen at each take, and the line still holds two things: the level and the coins. It is
  a sibling of `LevelLine`, not inside it: `XpHelp`'s button covers the whole level line.
- **The shop**, which a press on that chip opens (`ShopPanel`, `app/shop/`, a `Modal` titled "Shop"): a tab for each
  kind of thing it sells, the balance beside them (see [The shop page](#the-shop-page)). Buy is off while the balance
  is under the price, and for every offer while one purchase is on its way. "Bought!" stays on the button 2 s
  (`BOUGHT_MS`). A refusal says why in one short line under its offer: "Not enough coins", "Not unlocked yet", "The
  price changed", or "Not bought. Try again" for a call that failed. Its lines are `shop.*`, beside the euro shop's:
  the one shop's catalogue.
- **A kind the level has not unlocked** is drawn as the inventory draws a locked slot: a dim card on a sunk box, and its
  level in the gold-edged level chip with a padlock in place of Buy ("Unlocks at level 13" for a screen reader). It
  reads the ladder alone (`ladderLockedAt`: `GetLevel`'s `unlocks` against the player's level), not the bonus gates,
  because the server's shop refuses what the account has not unlocked, gates on or off (it asks the bonuses module,
which keeps progression's unlocks and the kinds open to everyone). A kind the ladder names no level for is open. A
  streak freeze needs no level.
- **A streak freeze at the cap is not turned off**: the page knows the freezes held (`GetProgress`) but not the most an
  account may hold (`streak.freezesHeld`, in progression's admin rules alone). A freeze bought past it is kept by none,
  and the coins come back a moment later, as charges past a full stack.
- **Each mission's row** in the Missions place, and **the "Mission done" card**: `MissionCoins`, "+16" and the coin
  in the mission's gold, after its "+80 XP" (one `mission-rewards` span: the reward is one thing on the line).
- **Nothing for a guest**, as it sees no XP: the server keeps a guest's coins and carries them at the sign-in, but the
  page reads no balance and no rates for it. Nothing either for a kind whose rate pays 0 coins (it pays XP alone), a
  goal too small to pay one, or rates not read yet.
- The screen reader hears the amount in words, "16 coins" (`CoinAmount`'s `aria-label`); the number is Intl's, signed
  for a reward (`signDisplay: "always"`).

## The numbers

- **`coinsOf(goal, rate)`** (`domain/coins.ts`): the goal times the kind's rate, `coins` for every `per`, floored, the
  server's integer math. Undefined with no rate and when it pays 0. `coinsPaid` sums it over the missions paid.
- **`useCoins`** (`app/coins/coinsStore.ts`) holds the balance and the rates by kind (`rates`). **`useCoinsFeed`**, which
  `PlayScreen` calls, reads `GetBalance` while signed in: at load, on a change of account, and when the page comes back
  in view (`usePageVisible`). It forgets both when the player signs out or the account changes.
- **No stream of its own**: a page already holds many and HTTP/1.1 six. The feed follows the missions store instead:
  when a day it hears pays missions it read unpaid (`newlyPaid`, the signal of the "Mission done" card), their coins
  are added to the balance at once (`earn`), and `GetBalance` is read again `COINS_READ_AGAIN_MS` (3 s) after the last
  for the server's number: missions tell coins a mission is done over Redis, about a second later.
- **A read sent before coins were earned on the page keeps its rates but not its balance**: it would take them back
  off. The count of earnings is bookkeeping in the store's module, not state.

## The shop

**One shop, in time.** The owner wants one shop: this panel and the euro shop for regional flags (the rail's Shop, the
`shop` module, Stripe) are to merge. The panel is built for that: an offer is an item and a price, an item is a union of
kinds (`ShopItem`: charges, streak freezes), each kind its own shelf, and a price names its currency (`Price`, `{coins}`
today; a price in euros is another case of the union). Flag time is a tab of its own, from its own sale
(`GetOffers.flag_time`, `BuyFlagTime`), since the flags module holds it. Only coins are sold here yet.

- **The offers** (`useCoins.offers`) are the same for everyone: `readOffers` reads `GetOffers` the first time the shop
  opens, and never again but after a refusal.
- **`buy`** (`coinsStore.ts`) sends one purchase at a time, with a new request id (a UUID) for each press of Buy; the
  adapter's retries send the same one, so the server spends the coins once. The price comes off the balance at once
  (`spend`), and the server's balance replaces it (`settle`). `GetBalance` is read again `COINS_READ_AGAIN_MS` (3 s)
  later: the item reaches its keeper (planet for charges, progression for freezes) about a second after the purchase,
  and what the keeper does not keep (a full stack, the most freezes held) coins pays back a moment later.
- **A refusal is one code** (`FailedPrecondition`, read as `PurchaseRefusedError`) for three causes the server does not
  tell apart. The price goes back on the balance (`putBack`), then `GetOffers` and `GetBalance` are read again: an offer
  of the same item (`sameItem`) no longer on sale at that price is "The price changed", a balance under the price is "Not
  enough coins", and else the level has not unlocked the kind. Any other error is "Not bought. Try again", with no read.
- **Earnings and spendings are both counted** (`changesSoFar`): a read sent before either keeps its rates but not its
  balance.
- The charges bought come on planet's stream as `charges_granted`, as any grant (see [Charges](charges.md)); the shop
  draws nothing of them. A freeze bought shows in the freezes held the next time the progress is read (You, the streak
  moment).

## The shop page

**One shop, a tab for each kind of thing it sells** (`ShopPanel`, "Shop"; the owner, 2026-12-02: one shop page, where
the money will come from): **Bonuses** and **Flag time**, on a sunk rail of toy tabs (the open one raised on its drop),
the balance beside them. The coin chip opens it on Bonuses, the Shop door on Flag time (`useShopPanel`). **The window keeps one size on every tab** (the owner, 2026-12-03): as tall as the screen lets it, up to 720px,
the tab scrolling inside; a window that followed its tab jumped at each switch.

- **Bonuses** (`OfferShelf`): the items, a card each in the server's order, three across (on a phone too, smaller): the
  bonuses, then the streak freezes on a shelf under their title. A card is the item's box in its color (a kind's own,
  a freeze's light ice with the streak's `FreezeIcon`) with the quantity on a cream tag at its corner, the card tinted
  with that color, the name, and the price as the Buy button itself ("25 ●"). A shelf with no offer is not shown. A
  kind the ladder has not unlocked is a dim card with its level's lock chip. A card bought hops once; a refusal reads
  under it.
- **Flag time** (`FlagTimeTab`): the time held first, as gold stubs ("2 × 1 month of flag time", "Use on a flag",
  which closes the shop and opens Your flags, where a flag's page spends it: [Flag time
  held](flag-submissions.md#flag-time-held)); while `GetBalance.days_played` is under the sale's, the gate: "Unlocks
  after 7 days of play" over a gold bar and "5 / 7"; then a row per length sold in coins (`readFlagTime`,
  `GetOffers.flag_time`) or in euros, in the order week, month, year: a gold flag coin, the length over its price by
  the day (in euros when the euros sell it, else in coins), then its buttons, each showing its own price: red for coins,
  blue for euros, the blue one last, so a length sold in euros alone (production sells only the week for coins) shows
  only its blue button. The euros' price is the euro shop's (`useShop.plans`, the sale's price while one runs; none while
  the shop is off). A red button always means coins and a blue one euros. The
  euro button needs no days played and no coins: it picks the plan and opens the flag the payment goes to (see the
  shop's [Its doors](shop.md#its-doors)). The length the coins sell cheapest by the day, when they sell two or more, wears a "Best value" tag beside its name and a gold ring. Buy sends `BuyFlagTime` with a new request id, takes the server's balance
  (`settle`), and reads the account's flags again 3 s later, when the flags module holds the credit. A refusal reads
  the sale and the balance again: "The price changed", "Not enough coins", else "Not unlocked yet".
- The tab of Flag time counts the time held on a gold badge.
- Under `prefers-reduced-motion`, nothing moves: the panel's slide in, a card's hop and the raised tab go.

## The backend

`backends/coins.ts` is the contract: `CoinsReader.readBalance` (`CoinsRead`: the balance and `missionRates`), and
`CoinsShop`'s `readOffers` (`Offer`: an `item`, `{kind: "charges", charge, quantity}` or `{kind: "streakFreezes",
quantity}`, and a `price`, `{coins}`) and `buy` (a `Purchase`: the offer as shown and its `requestId`; it answers the
balance). `ConnectCoinsBackend` (`coinsBackend.ts`) reads the balance with the token held, as `readLevel` does, and
nothing with none, so it never makes a session; a kind it does not know, or a rate with no `per`, is left out. It reads
the offers with no token, leaving out a kind of charge it does not know and an offer of no item, and buys with the token
held (none held: it throws, and sends nothing) by `Buy`, the offer sent back as it was shown, price included, a charge's
kind as `bonusKindOf` names it on the wire; `FailedPrecondition` is thrown as `PurchaseRefusedError`, any other error as
it came (`PermissionDenied` for a guest, which the page never sends). The mission kinds are read by `orderKindOf`
(`missionKind.ts`), shared with progression's rates. `Backends.coins` is the one reader the page gets.

## The fake

`FakeCoinsBackend` follows the fake missions and credits each mission paid once, at the default rule set's rates
(`FAKE_COIN_RATES`: a take for the flag 1 per 10, from a rival 1 per 5, in a country 0, a rival in a country 3 per 5,
a box 10, a quiz 15, a shield 20, a fortify 1, a bomb 25). `signIn()`, take a tile, then `finishMissions()` and a take
pays them: the coins show on the card and the chip.

It sells the default offers (`FAKE_OFFERS`: a refill 1 for 25, spread clicks 4 for 25, shields 20 for 25, enclose
clicks 3 for 50, a bomb 1 for 50, a virus 1 for 100, mines 2 for 100, traps 2 for 100, a rally 1 for 100, then a streak
freeze 1 for 100), refuses a price no offer has or a balance under it, and answers a request id it saw with no second
spend. The charges go to the fake planet's hand (`FakeBackend.grantCharges`, capped at the hand's size), the freezes to
the fake progression (`FakePresenceBackend.grantFreezes`: all or none, up to 2 held, as the server's), and what they did
not keep is paid back `FAKE_REFUND_MS` (1 s) later, as the server counts it. It refuses no kind for its level.
`giveCoins(200)` in the console adds coins; the page reads them when it comes back in view, or after a purchase or a
mission paid. The fake starts with 1 freeze held, so a second one is kept and a third paid back.

It sells flag time as production does (`FAKE_FLAG_TIME`: 7 days of play, a week alone at 1,344),
the account at 10 days played (`playDays(n)` in the console), and the credit lands in the fake flags' credits
(`FakeFlagSubmissions.grantCredit`) a second later.
